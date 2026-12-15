package main

import (
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
)

func newSnapshotsFixture(t *testing.T) (*vaulticSnapshotsController, *int) {
	t.Helper()
	test.NewTempApp(t)
	w := test.NewWindow(nil)
	t.Cleanup(w.Close)
	updates := 0
	c := newVaulticSnapshotsController(vaulticSnapshotsHooks{
		Window: w, App: test.NewApp(), ActiveRepository: func() string { return "local:/repo" },
		UpdateActions: func() { updates++ },
	})
	return c, &updates
}

func sampleSnapshots() []vaulticSnapshot {
	base := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	return []vaulticSnapshot{
		{ID: "bbbb2222bbbb2222", ShortID: "bbbb2222", Hostname: "pc", Time: base.Add(24 * time.Hour), Paths: []string{"/docs"}},
		{ID: "aaaa1111aaaa1111", ShortID: "aaaa1111", Hostname: "pc", Time: base, Paths: []string{"/docs", "/photos"}},
	}
}

func TestVaulticSnapshotsControllerLoadsSelectsAndClears(t *testing.T) {
	c, updates := newSnapshotsFixture(t)
	c.UpdateState(false)
	if !c.Empty.Visible() || c.Explorer.Disabled() == false {
		t.Fatal("nothing selectable before loading")
	}
	c.setList(sampleSnapshots())
	if c.Count() != 2 || c.CountValue.Text != "2" || !strings.HasPrefix(c.RecentValue.Text, "Dernier instantané") {
		t.Fatalf("after load: %d %q %q", c.Count(), c.CountValue.Text, c.RecentValue.Text)
	}
	c.list.Select(1)
	sn, ok := c.Selected()
	if !ok || sn.ID != "aaaa1111aaaa1111" || *updates == 0 {
		t.Fatalf("selection: %+v %v", sn, ok)
	}
	if !strings.Contains(c.details.Text, "aaaa1111aaaa1111") || !strings.Contains(c.details.Text, "/photos") {
		t.Fatalf("details text: %q", c.details.Text)
	}
	c.UpdateState(false)
	if c.Explorer.Disabled() || c.Restore.Disabled() || c.Compare.Disabled() || c.Empty.Visible() {
		t.Fatal("controls must be enabled with a selection")
	}
	c.UpdateState(true)
	if !c.Restore.Disabled() {
		t.Fatal("controls must be disabled while an operation runs")
	}
	c.Clear()
	if _, ok := c.Selected(); ok || c.Count() != 0 || c.CountValue.Text != "—" || c.details.Text != vaulticNoSnapshotSelected {
		t.Fatal("Clear must forget list, selection and details")
	}
}

func TestVaulticSnapshotFilterIsAvailableOnlyForLoadedSnapshots(t *testing.T) {
	c, _ := newSnapshotsFixture(t)
	c.hooks.ActiveRepository = func() string { return "" }
	c.UpdateState(false)
	if c.Results.Visible() || c.FindFile.Visible() || c.Search.Visible() || !c.FindFile.Disabled() || !strings.Contains(c.emptyLabel.Text, "dépôt existant") {
		t.Fatal("missing repository must lead to connection, not a filter")
	}
	c.hooks.ActiveRepository = func() string { return "local:/repo" }
	c.setList(nil)
	c.UpdateState(false)
	if c.Results.Visible() || !c.FindFile.Visible() || c.Search.Visible() || c.SearchCount.Visible() || c.FindFile.Disabled() {
		t.Fatal("direct search should remain available independently of timeline results")
	}
	c.setList(sampleSnapshots())
	c.UpdateState(false)
	c.Search.SetText("no-such-file")
	c.UpdateState(false)
	if c.Results.Visible() || !c.Search.Visible() || c.Search.Disabled() || !c.SearchCount.Visible() || !c.Empty.Visible() {
		t.Fatal("no-match results must leave the filter editable")
	}
	c.Search.SetText("")
	c.UpdateState(false)
	if !c.Results.Visible() || c.Empty.Visible() {
		t.Fatal("clearing the filter must restore the timeline and its controls")
	}
	c.Clear()
	c.UpdateState(false)
	if c.Search.Visible() || c.SearchCount.Visible() || c.Search.Text != "" {
		t.Fatal("filter leaked across repository switch")
	}
}

func TestVaulticSnapshotsControllerEmptyRepositoryMessage(t *testing.T) {
	c, _ := newSnapshotsFixture(t)
	c.setList(nil)
	c.UpdateState(false)
	if c.emptyLabel.Text != "Ce dépôt ne contient aucun instantané." || !c.Empty.Visible() || c.RecentValue.Text != "Aucun instantané dans ce dépôt" {
		t.Fatalf("empty repository: %q %q", c.emptyLabel.Text, c.RecentValue.Text)
	}
}

func TestVaulticSnapshotHelpers(t *testing.T) {
	snaps := sampleSnapshots()
	if latest, ok := vaulticLatestSnapshotTime(snaps); !ok || !latest.Equal(snaps[0].Time) {
		t.Fatalf("latest: %v %v", latest, ok)
	}
	if _, ok := vaulticLatestSnapshotTime(nil); ok {
		t.Fatal("empty list has no latest snapshot")
	}
	if text := vaulticSnapshotDetailText(snaps[0], nil); strings.Contains(text, "\n\n") {
		t.Fatalf("details without metrics must not add a metrics block: %q", text)
	}
}

func TestVaulticRestoreConfirmationStaysBoundToRepository(t *testing.T) {
	a := "s3:https://storage.example.invalid/a"
	b := "s3:https://storage.example.invalid/b"
	if !vaulticRepositoryContextMatches(a, a) {
		t.Fatal("same repository must be accepted")
	}
	if vaulticRepositoryContextMatches(a, b) || vaulticRepositoryContextMatches(a, "") || vaulticRepositoryContextMatches("", "") || vaulticRepositoryContextMatches(" ", " ") {
		t.Fatal("changed or missing repository must be rejected")
	}
}

func TestVaulticSnapshotSearchUsesMetadataAndClearsSelection(t *testing.T) {
	c, _ := newSnapshotsFixture(t)
	c.setList(sampleSnapshots())
	c.list.Select(0)
	c.Search.SetText("photos PC")
	if len(c.visible) != 1 || c.visible[0].ID != "aaaa1111aaaa1111" || c.Count() != 2 {
		t.Fatalf("wrong filtered list: %+v", c.visible)
	}
	if _, ok := c.Selected(); ok {
		t.Fatal("filter must invalidate previous selection")
	}
	c.list.Select(0)
	if sn, ok := c.Selected(); !ok || sn.ID != "aaaa1111aaaa1111" {
		t.Fatalf("filtered index selected the wrong snapshot: %+v", sn)
	}
	c.Search.SetText("not-found")
	c.UpdateState(false)
	if !c.Empty.Visible() || !c.Restore.Disabled() || c.emptyLabel.Text != vaulticT("Aucun instantané ne correspond à la recherche.") {
		t.Fatal("no-result state is misleading")
	}
	c.Search.SetText("BBBB2222")
	if len(c.visible) != 1 || c.visible[0].ShortID != "bbbb2222" {
		t.Fatal("case-insensitive ID search failed")
	}
	c.Clear()
	if c.Search.Text != "" || len(c.visible) != 0 {
		t.Fatal("search must not carry over to another repository")
	}
}

// File-first recovery should not require browsing snapshot metadata first.
func TestVaulticFindFileAvailableBeforeSnapshotListing(t *testing.T) {
	c, _ := newSnapshotsFixture(t)
	c.UpdateState(false)
	if c.FindFile.Disabled() || c.loaded {
		t.Fatal("configured repository must allow direct file search")
	}
	c.UpdateState(true)
	if !c.FindFile.Disabled() {
		t.Fatal("file search must respect the engine gate")
	}
	c.hooks.ActiveRepository = func() string { return "" }
	c.UpdateState(false)
	if !c.FindFile.Disabled() {
		t.Fatal("search must require an explicit repository")
	}
}
