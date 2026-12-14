package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestVaulticActionRowReflowsAfterWideLayout(t *testing.T) {
	test.NewTempApp(t)
	a, b := widget.NewButton("Backup", nil), widget.NewButton("Restore", nil)
	row := vaulticActions(a, b)
	width := max(a.MinSize().Width, b.MinSize().Width)
	row.Resize(fyne.NewSize(800, 100))
	if b.Position().Y != 0 || row.MinSize().Width > width {
		t.Fatal("wide layout must not lock in its width")
	}
	row.Resize(fyne.NewSize(width, 100))
	if b.Position().Y < a.Size().Height || row.MinSize().Height < b.Position().Y+b.Size().Height {
		t.Fatal("second action overlaps or is outside the measured height")
	}
	row.Resize(fyne.NewSize(800, 100))
	if b.Position().Y != 0 {
		t.Fatal("buttons stayed stacked after the window grew")
	}
}

func TestVaulticGuideReflectsOutOfOrderSetup(t *testing.T) {
	test.NewTempApp(t)
	g := newVaulticFirstBackupGuide()
	f := vaulticFirstBackupFacts{HasRepository: true, HasBinding: true, HasPassword: true}
	g.Refresh(f)
	if !g.Content.Visible() || !g.rows[0].TextStyle.Bold || g.states[1].Importance != widget.SuccessImportance ||
		g.states[2].Importance != widget.SuccessImportance || g.marks[3].FillColor != vaulticStroke {
		t.Fatal("destination-first configuration was not reflected in the checklist")
	}
	f.HasSources = true
	g.Refresh(f)
	if !g.rows[3].TextStyle.Bold || g.rows[0].TextStyle.Bold {
		t.Fatal("current step did not advance to review")
	}
	f.HasEvidence = true
	g.Refresh(f)
	if g.Content.Visible() {
		t.Fatal("guide remained visible after confirmed backup")
	}
}

func TestVaulticActivityPaneHandlesFirstRecordAndNoMatch(t *testing.T) {
	test.NewTempApp(t)
	h := newVaulticHistoryStore(filepath.Join(t.TempDir(), "history.json"))
	c := newVaulticActivityController(h)
	if c.filters.Visible() || c.resultPane.Visible() || !c.description.Visible() {
		t.Fatal("empty history must not prompt for a selection")
	}
	r := vaulticRunRecord{ID: "one", Trigger: vaulticTriggerVerification, Status: vaulticStatusSuccess, Repository: "local:/review", SnapshotID: strings.Repeat("a", 64), Started: time.Now()}
	r.Summary = vaulticActivityAdvice(r)
	if err := h.Append(r); err != nil {
		t.Fatal(err)
	}
	c.Refresh()
	c.list.Select(0)
	_, subtitle := vaulticActivityLines(r)
	if !c.filters.Visible() || !c.resultPane.Visible() || c.description.Visible() || !strings.HasSuffix(subtitle, r.Repository) || len(c.detail.Objects) != 3 {
		t.Fatal("verification should show one outcome, repository and snapshot")
	}
	c.search.SetText("absent")
	if !c.filters.Visible() || c.resultPane.Visible() {
		t.Fatal("no-match filter cannot be cleared")
	}
	c.search.SetText("")
	if !c.resultPane.Visible() || len(c.detail.Objects) != 1 {
		t.Fatal("result selection was not cleared")
	}
}

func TestVaulticVersionDetailsPreserveIdentity(t *testing.T) {
	v := vaulticFileVersion{Snapshot: vaulticSnapshot{ID: strings.Repeat("a", 64), Time: time.Now()}, Node: vaulticSnapshotNode{Path: "/" + strings.Repeat("long/", 80) + "résumé.txt"}}
	title, subtitle, info := vaulticVersionText(v)
	if !strings.HasPrefix(title, "résumé.txt") || strings.Contains(subtitle, " ·  · ") ||
		!strings.Contains(info, v.Node.Path) || !strings.Contains(info, v.Snapshot.ID) || !strings.Contains(info, vaulticFormatMoment(v.Snapshot.Time, time.Local)) {
		t.Fatal("version details lost the original path, date or full ID")
	}
}
