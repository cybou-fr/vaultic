package main

import (
	"bufio"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

// Exercise the on-disk checkpoint across a real process boundary. The child
// waits on stdin so it cannot finish the operation before the parent kills it.
func TestVaulticCheckpointSurvivesProcessKill(t *testing.T) {
	const child = "VAULTIC_TEST_CHECKPOINT_CHILD"
	if os.Getenv(child) == "1" {
		store := newVaulticHistoryStore("history.json")
		if err := store.checkpoint(vaulticRunRecord{
			ID: "pending", Trigger: vaulticTriggerVerification,
			Status: vaulticStatusRunning, Started: time.Now(),
		}); err != nil {
			t.Fatal(err)
		}
		_, _ = os.Stdout.WriteString("checkpoint-ready\n")
		_, _ = os.Stdin.Read(make([]byte, 1))
		return
	}

	dir := t.TempDir()
	file := filepath.Join(dir, "history.json")
	if err := newVaulticHistoryStore(file).Append(vaulticRunRecord{
		ID: "prior", Status: vaulticStatusSuccess, Trigger: vaulticTriggerManual,
		SnapshotID: "0123456789abcdef", Ended: time.Now(),
	}); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestVaulticCheckpointSurvivesProcessKill$")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), child+"=1")
	cmd.Stderr = os.Stderr
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	line, readErr := bufio.NewReader(out).ReadString('\n')
	killErr := cmd.Process.Kill()
	waitErr := cmd.Wait()
	if readErr != nil || line != "checkpoint-ready\n" || killErr != nil || waitErr == nil {
		t.Fatalf("child checkpoint %q, read %v, kill %v, wait %v", line, readErr, killErr, waitErr)
	}
	restarted := newVaulticHistoryStore(file)
	if err := restarted.Load(); err != nil {
		t.Fatal(err)
	}
	rows := restarted.Recent("", 3)
	if len(rows) != 2 || rows[0].ID != "pending" || rows[0].Status != vaulticStatusInterrupted ||
		rows[0].Trigger != vaulticTriggerVerification || rows[1].ID != "prior" || !vaulticConfirmedBackup(rows[1]) {
		t.Fatalf("unexpected recovery after kill: %+v", rows)
	}
}

func TestVaulticCoordinatorRecoversInterruptedSlotWithoutReplay(t *testing.T) {
	now := time.Date(2026, 6, 10, 10, 0, 0, 0, time.UTC)
	slot := now.Add(-time.Hour)
	job := vaulticJob{Profile: "A", Repository: "local:/repo-a", Trigger: vaulticTriggerScheduled, Slot: slot}
	file := filepath.Join(t.TempDir(), "history.json")
	store := newVaulticHistoryStore(file)
	if err := store.checkpoint(vaulticRunRecord{
		ID: "stable-id", Profile: job.Profile, Repository: job.Repository, Trigger: job.Trigger,
		Slot: &slot, Status: vaulticStatusRunning, Started: slot,
	}); err != nil {
		t.Fatal(err)
	}
	restarted := newVaulticHistoryStore(file)
	var handled time.Time
	c := newVaulticCoordinator(&atomic.Bool{}, vaulticCoordinatorEnv{
		Now: func() time.Time { return now }, Location: func() *time.Location { return time.UTC },
		Paused: func() bool { return false }, HasCredentials: func(string) bool { return true },
		Profiles: func() []vaulticBackupProfile {
			return []vaulticBackupProfile{{
				Name: job.Profile, Sources: []string{"test-source"},
				Schedule: &vaulticSchedule{Kind: vaulticScheduleDaily, Enabled: true, Time: "09:00", Repository: job.Repository, LastSlot: slot.Add(-24 * time.Hour).Format(time.RFC3339)},
			}}
		},
		SaveSlot: func(_ string, at time.Time) error { handled = at; return nil },
		Start:    func(vaulticJob) bool { t.Fatal("interrupted slot was silently replayed"); return false },
	}, restarted, newVaulticNotifier(vaulticDefaultNotifyPrefs, func(string, string) {}, time.Now))
	c.Tick()
	records := restarted.Recent("", 5)
	if len(records) != 1 || records[0].ID != "stable-id" || records[0].Status != vaulticStatusInterrupted || !handled.Equal(slot) {
		t.Fatalf("recovered %+v, slot %v", records, handled)
	}
}

func TestVaulticCoordinatorPersistsHistoryBeforeSchedule(t *testing.T) {
	now := time.Now()
	path := filepath.Join(t.TempDir(), "history.json")
	h := newVaulticHistoryStore(path)
	checked := false
	c := newVaulticCoordinator(&atomic.Bool{}, vaulticCoordinatorEnv{
		Now: func() time.Time { return now },
		SaveSlot: func(string, time.Time) error {
			records := newVaulticHistoryStore(path).Recent("", 2)
			if len(records) != 1 || records[0].Status != vaulticStatusSuccess || records[0].Slot == nil {
				t.Fatalf("slot save ran without durable history: %+v", records)
			}
			checked = true
			return errors.New("injected settings write failure")
		},
	}, h, newVaulticNotifier(vaulticDefaultNotifyPrefs, func(string, string) {}, time.Now))
	rec, accepted := c.Execute(vaulticJob{Profile: "A", Repository: "local:/repo-a", Trigger: vaulticTriggerScheduled, Slot: now},
		func(_ context.Context, report *vaulticBackupReport) error {
			running := h.Recent("", 1)
			if len(running) != 1 || running[0].Status != vaulticStatusRunning {
				t.Fatalf("missing running checkpoint: %+v", running)
			}
			report.record(vaulticEngineEvent{MessageType: "summary", SnapshotID: "abcdef0123456789"})
			return nil
		})
	if !accepted || !checked || rec.Status != vaulticStatusSuccess || c.PersistenceProblem() == "" {
		t.Fatalf("unexpected result %+v, accepted=%v", rec, accepted)
	}
}

func TestVaulticCoordinatorDoesNotRunWithoutWritableHistory(t *testing.T) {
	target := filepath.Join(t.TempDir(), "history.json")
	if err := os.Mkdir(target, 0700); err != nil {
		t.Fatal(err)
	}
	c := newVaulticCoordinator(&atomic.Bool{}, vaulticCoordinatorEnv{Now: time.Now}, newVaulticHistoryStore(target),
		newVaulticNotifier(vaulticDefaultNotifyPrefs, func(string, string) {}, time.Now))
	record, accepted := c.Execute(vaulticJob{Profile: "A", Trigger: vaulticTriggerManual},
		func(context.Context, *vaulticBackupReport) error {
			t.Fatal("engine started without a durable checkpoint")
			return nil
		})
	if !accepted || record.Status != vaulticStatusFailure || c.busy.Load() || c.PersistenceProblem() == "" {
		t.Fatalf("invalid result with unavailable history: %+v", record)
	}
}

func TestVaulticCoordinatorFailedFinalWriteLeavesInterruptedCheckpoint(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "history.json")
	blocked := filepath.Join(dir, "blocked")
	if err := os.Mkdir(blocked, 0700); err != nil {
		t.Fatal(err)
	}
	h := newVaulticHistoryStore(path)
	c := newVaulticCoordinator(&atomic.Bool{}, vaulticCoordinatorEnv{
		Now:      time.Now,
		SaveSlot: func(string, time.Time) error { t.Fatal("advanced slot without final history"); return nil },
	}, h, newVaulticNotifier(vaulticDefaultNotifyPrefs, func(string, string) {}, time.Now))
	rec, _ := c.Execute(vaulticJob{Profile: "A", Trigger: vaulticTriggerScheduled, Slot: time.Now()},
		func(_ context.Context, report *vaulticBackupReport) error {
			// A directory at the destination makes atomic replacement fail.
			h.path = blocked
			report.record(vaulticEngineEvent{MessageType: "summary", SnapshotID: "abcdef0123456789"})
			return nil
		})
	recovered := newVaulticHistoryStore(path).Recent("", 2)
	if rec.Status != vaulticStatusInterrupted || len(recovered) != 1 || recovered[0].ID != rec.ID ||
		recovered[0].Status != vaulticStatusInterrupted || recovered[0].SnapshotID != "" {
		t.Fatalf("unverified result %+v, recovered %+v", rec, recovered)
	}
}

func TestVaulticHistoryPreservesUnsupportedVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "history.json")
	raw := []byte(`{"version":999,"records":[]}`)
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	h := newVaulticHistoryStore(path)
	if err := h.Load(); err == nil {
		t.Fatal("unsupported version accepted")
	}
	if err := h.checkpoint(vaulticRunRecord{ID: "test"}); err == nil {
		t.Fatal("unsupported history overwritten")
	}
	actual, err := os.ReadFile(path)
	if err != nil || string(actual) != string(raw) {
		t.Fatalf("history changed: %q, %v", actual, err)
	}
}

func TestVaulticTerminalSkipReconcilesSlotAfterRestart(t *testing.T) {
	h := newHarness(t, hourly(1))
	h.profile[0].Sources = nil
	before := h.lastSlot()
	h.clock.Advance(time.Hour)
	h.coord.env.SaveSlot = func(string, time.Time) error { return errors.New("injected settings failure") }
	h.coord.Tick()
	records := h.records()
	if len(records) != 1 || records[0].Status != vaulticStatusSkipped || records[0].Slot == nil || h.lastSlot() != before {
		t.Fatalf("missing durable skipped slot: %+v", records)
	}
	slot := *records[0].Slot
	h.history = newVaulticHistoryStore(h.history.path)
	h.newCoordinator()
	h.coord.Tick()
	if len(h.records()) != 1 || h.lastSlot() != slot.Format(time.RFC3339) || h.execs.Load() != 0 {
		t.Fatalf("skip replayed or not reconciled: %+v", h.records())
	}
}

func TestVaulticTerminalSkipDoesNotAdvanceOnHistoryFailure(t *testing.T) {
	h := newHarness(t, hourly(1))
	h.profile[0].Sources = nil
	before := h.lastSlot()
	h.clock.Advance(time.Hour)
	blocked := filepath.Join(t.TempDir(), "blocked")
	if err := os.Mkdir(blocked, 0700); err != nil {
		t.Fatal(err)
	}
	h.history.path = blocked
	h.coord.Tick()
	if h.lastSlot() != before || len(h.records()) != 0 || h.coord.PersistenceProblem() == "" {
		t.Fatal("an undurable skip must not consume the scheduled slot")
	}
}
