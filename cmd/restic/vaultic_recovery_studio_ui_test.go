package main

import (
	"context"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/restic/restic/internal/global"
)

func TestVaulticRecoveryStudioKeepsSearchAndVersionSelectionInMainPage(t *testing.T) {
	useEnglish(t)
	c, _ := newSnapshotsFixture(t)
	repo := "local:/repo"
	nativeID := strings.Repeat("a", 64)
	c.hooks.ActiveRepository = func() string { return repo }
	c.hooks.DepotID = func(string) string { return strings.Repeat("b", 32) }
	c.hooks.ResticID = func(string) string { return nativeID }
	runs := 0
	run := func(_ fyne.Window, _ func(context.Context, global.Options) error, _ func() error, after func()) {
		runs++
		after()
	}
	c.hooks.RunVersionPage, c.hooks.RunVersionRestore = run, run
	c.hooks.Window.SetContent(vaulticSnapshotPage(c, vaulticWrappedLabel(repo)))
	c.findFileVersions()
	if !c.RecoveryStudio.Visible() || c.SnapshotBrowser.Visible() || runs != 0 {
		t.Fatal("opening the workspace must not start a search or open another window")
	}
	c.closeStudio()
	a := vaulticSnapshot{ID: strings.Repeat("c", 64), Hostname: "pc"}
	b := vaulticSnapshot{ID: strings.Repeat("d", 64), Hostname: "pc"}
	versions := []vaulticFileVersion{
		{Snapshot: a, Node: vaulticSnapshotNode{Type: "file", Path: "/docs/report.pdf"}},
		{Snapshot: b, Node: vaulticSnapshotNode{Type: "file", Path: "/docs/report.pdf"}},
		{Snapshot: b, Node: vaulticSnapshotNode{Type: "file", Path: "/old/report.pdf"}},
	}
	c.showFileVersions(repo, vaulticVersionSearchResult{Versions: versions, Scanned: 2, Total: 2}, c.sampleBinding(repo), []vaulticSnapshot{a, b}, "report")
	var query *widget.Entry
	var restore *widget.Button
	var lists []*widget.List
	var visit func(fyne.CanvasObject)
	visit = func(obj fyne.CanvasObject) {
		switch x := obj.(type) {
		case *widget.Entry:
			query = x
		case *widget.Button:
			if x.Text == vaulticT("Restaurer cette version…") {
				restore = x
			}
		case *widget.List:
			lists = append(lists, x)
		case *fyne.Container:
			for _, child := range x.Objects {
				visit(child)
			}
		case *container.Scroll:
			visit(x.Content)
		}
	}
	visit(c.RecoveryStudio)
	if query == nil || restore == nil || len(lists) != 2 || !restore.Disabled() {
		t.Fatal("workspace must have query, file groups and versions; no version selected")
	}
	lists[0].Select(0)
	if lists[1].Length() != 2 || !restore.Disabled() {
		t.Fatal("group selection must expose versions without implicitly choosing one")
	}
	lists[1].Select(1)
	if restore.Disabled() {
		t.Fatal("explicit valid version should allow restoration")
	}
	// The same selected widgets are laid out in both modes. Reflow must
	// not launch work or clear the explicitly selected historical version.
	panes, ok := c.RecoveryStudio.Objects[1].(*fyne.Container)
	if !ok {
		t.Fatal("missing adaptive result panes")
	}
	for _, width := range []float32{1100, 420, 1100} {
		panes.Resize(fyne.NewSize(width, panes.MinSize().Height))
		if restore.Disabled() || runs != 0 || lists[1].Length() != 2 {
			t.Fatal("resizing invalidated selection or launched an operation")
		}
	}
	c.UpdateState(true)
	if !restore.Disabled() || !query.Disabled() {
		t.Fatal("workspace bypassed the global busy gate")
	}
	c.UpdateState(false)
	query.SetText("another file")
	if !restore.Disabled() || runs != 0 {
		t.Fatal("editing the query must not silently search or restore stale results")
	}
	// The fake runner ends without invoking the success callback. Retain
	// previous results, but clearly identify the incomplete search.
	query.OnSubmitted(query.Text)
	if runs != 1 || !restore.Disabled() {
		t.Fatal("incomplete search incorrectly enabled stale results")
	}
	var texts []string
	textsOf(c.RecoveryStudio, &texts)
	if !strings.Contains(strings.Join(texts, "\n"), "The search did not complete. Previous results are retained.") {
		t.Fatal("missing inline incomplete-search feedback")
	}
	assertNoFrench(t, "Recovery Studio", texts)
	nativeID = strings.Repeat("e", 64)
	c.UpdateState(false)
	if c.RecoveryStudio.Visible() || !c.SnapshotBrowser.Visible() || c.closeStudio != nil {
		t.Fatal("same-address identity replacement retained old results")
	}
}
