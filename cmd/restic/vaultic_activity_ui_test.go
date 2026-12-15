package main

import (
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
)

func TestVaulticActivityFiltersAcrossProfilesAndOutcomes(t *testing.T) {
	records := []vaulticRunRecord{
		{Profile: "Photos", Repository: "local:/photos", Status: vaulticStatusFailure, Summary: "disk offline"},
		{Profile: "Documents", Repository: "local:/docs", Status: vaulticStatusSuccess, SnapshotID: "abcdef"},
		{Profile: "Photos", Repository: "local:/photos", Status: vaulticStatusInterrupted},
	}
	if got := vaulticFilterActivity(records, vaulticStatusFailure, "PHOTOS offline"); len(got) != 1 || got[0].Profile != "Photos" {
		t.Fatalf("unexpected filtered results: %+v", got)
	}
	if got := vaulticFilterActivity(records, "", "abcdef"); len(got) != 1 || got[0].Profile != "Documents" {
		t.Fatalf("snapshot search: %+v", got)
	}
	if got := vaulticFilterActivity(records, vaulticStatusSuccess, "Photos"); len(got) != 0 {
		t.Fatalf("combined filters must both match: %+v", got)
	}
}

func TestVaulticActivityRefreshKeepsFilterAndSelectionWhenUnchanged(t *testing.T) {
	test.NewTempApp(t)
	h := newVaulticHistoryStore(filepath.Join(t.TempDir(), "history.json"))
	r := vaulticRunRecord{ID: "activity-a", Profile: "Documents", Repository: "local:/repo", Status: vaulticStatusSuccess, Trigger: vaulticTriggerManual, SnapshotID: "abcdef", Started: time.Now(), Ended: time.Now()}
	if err := h.Append(r); err != nil {
		t.Fatal(err)
	}
	c := newVaulticActivityController(h)
	c.search.SetText("documents")
	c.list.Select(0)
	if len(c.detail.Objects) != 3 {
		t.Fatal("details were not shown")
	}
	c.Refresh()
	if len(c.detail.Objects) != 3 || c.search.Text != "documents" {
		t.Fatal("unchanged refresh discarded the user's selection")
	}
	c.search.SetText("missing")
	if len(c.visible) != 0 || len(c.detail.Objects) != 1 {
		t.Fatal("empty results must not retain stale details")
	}
}

func TestVaulticActivityAdviceDoesNotInventFailureCause(t *testing.T) {
	if advice := vaulticActivityAdvice(vaulticRunRecord{Status: vaulticStatusInterrupted}); advice == "" {
		t.Fatal("interrupted operation must explain uncertainty")
	}
	if advice := vaulticActivityAdvice(vaulticRunRecord{Status: vaulticStatusSuccess}); advice != "" {
		t.Fatal("success must not show failure advice")
	}
}


// A new operation must not replace the record the user is inspecting.
func TestVaulticActivityRefreshPreservesSelectedRecordByID(t *testing.T) {
	test.NewTempApp(t)
	h := newVaulticHistoryStore(filepath.Join(t.TempDir(), "history.json"))
	old := vaulticRunRecord{ID: "older", Profile: "Documents", Trigger: vaulticTriggerManual, Status: vaulticStatusFailure, Started: time.Now().Add(-time.Hour)}
	if err := h.Append(old); err != nil {
		t.Fatal(err)
	}
	c := newVaulticActivityController(h)
	c.search.SetText("documents")
	c.list.Select(0)
	if c.selectedID != old.ID {
		t.Fatal("initial selection missing")
	}
	newer := old
	newer.ID, newer.Started = "newer", time.Now()
	if err := h.Append(newer); err != nil {
		t.Fatal(err)
	}
	c.Refresh()
	if c.selectedID != old.ID || c.visible[0].ID != newer.ID || len(c.detail.Objects) <= 1 {
		t.Fatal("insertion displaced the selected record")
	}
	c.search.SetText("missing")
	if c.selectedID != "" || len(c.visible) != 0 {
		t.Fatal("filter kept stale selection")
	}
}
