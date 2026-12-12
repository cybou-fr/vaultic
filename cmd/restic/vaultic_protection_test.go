package main

import "testing"

func TestVaulticProtectionStateNeverHidesUncertainty(t *testing.T) {
	ready := vaulticProtectionFacts{HasSources: true, HasRepository: true, HasRecordedBackup: true}
	cases := []struct {
		name string
		edit func(*vaulticProtectionFacts)
		want vaulticProtectionState
	}{
		{"recorded", func(*vaulticProtectionFacts) {}, vaulticProtectionRecorded},
		{"unconfigured", func(f *vaulticProtectionFacts) { f.HasSources = false }, vaulticProtectionUnconfigured},
		{"running", func(f *vaulticProtectionFacts) { f.Running = true }, vaulticProtectionRunning},
		{"persistence failure overrides running", func(f *vaulticProtectionFacts) { f.Running, f.PersistenceProblem = true, true }, vaulticProtectionUncertain},
		{"waiting", func(f *vaulticProtectionFacts) { f.Waiting = true }, vaulticProtectionWaiting},
		{"interrupted after previous success", func(f *vaulticProtectionFacts) { f.Latest = vaulticStatusInterrupted }, vaulticProtectionUncertain},
		{"failed after previous success", func(f *vaulticProtectionFacts) { f.Latest = vaulticStatusFailure }, vaulticProtectionFailed},
		{"skipped", func(f *vaulticProtectionFacts) { f.Latest = vaulticStatusSkipped }, vaulticProtectionFailed},
		{"cancelled", func(f *vaulticProtectionFacts) { f.Latest = vaulticStatusCancelled }, vaulticProtectionCancelled},
		{"stale", func(f *vaulticProtectionFacts) { f.Stale = true }, vaulticProtectionStale},
		{"no evidence", func(f *vaulticProtectionFacts) { f.HasRecordedBackup = false }, vaulticProtectionNoEvidence},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := ready
			tc.edit(&f)
			if got := vaulticProtectionFor(f); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestVaulticLatestBackupStatusIgnoresMaintenance(t *testing.T) {
	records := []vaulticRunRecord{
		{Trigger: vaulticTriggerRetention, Status: vaulticStatusSuccess},
		{Trigger: vaulticTriggerManual, Status: vaulticStatusFailure},
	}
	if got := vaulticLatestBackupStatus(records); got != vaulticStatusFailure {
		t.Fatalf("maintenance hid failed backup: %s", got)
	}
	if got := vaulticLatestBackupStatus([]vaulticRunRecord{{Status: vaulticStatusSuccess}}); got != vaulticStatusInterrupted {
		t.Fatal("success without a snapshot must be uncertain")
	}
}
