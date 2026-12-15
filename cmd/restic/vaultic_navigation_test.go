package main

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestVaulticNavigationRevealsAdvancedDestinationAndKeepsPages(t *testing.T) {
	test.NewTempApp(t)
	pages := make([]fyne.CanvasObject, len(vaulticNavLabels))
	for i := range pages {
		pages[i] = widget.NewEntry()
	}
	n := vaulticNewNavigation(pages)
	if n.current != vaulticPageOverview || n.advanced.Items[0].Open {
		t.Fatal("initial everyday navigation must be selected and advanced tools collapsed")
	}
	original := pages[vaulticPageBackup].(*widget.Entry)
	original.SetText("unfinished configuration")
	n.Navigate(vaulticPageBackup)
	n.Navigate(vaulticPageStorage)
	if n.current != vaulticPageStorage || !n.advanced.Items[0].Open ||
		!n.advancedCurrent.Visible() || !strings.Contains(n.advancedCurrent.Text, vaulticNavLabels[vaulticPageStorage]) {
		t.Fatal("contextual navigation did not reveal the advanced destination")
	}
	n.advanced.Close(0)
	if !n.advancedCurrent.Visible() || !strings.Contains(n.advancedCurrent.Text, vaulticNavLabels[vaulticPageStorage]) {
		t.Fatal("collapsed group lost the active page indication")
	}
	n.Navigate(vaulticPageStorage)
	if !n.advanced.Items[0].Open {
		t.Fatal("navigating again did not reveal collapsed advanced destination")
	}
	n.Navigate(vaulticPageSettings)
	if n.advancedCurrent.Visible() {
		t.Fatal("advanced selection marker remained on Settings")
	}
	n.Navigate(vaulticPageBackup)
	if n.Pages.Objects[0] != original || original.Text != "unfinished configuration" ||
		n.buttons[vaulticPageBackup].Importance != widget.HighImportance ||
		n.buttons[vaulticPageStorage].Importance != widget.LowImportance {
		t.Fatal("navigation replaced page state or retained stale highlighting")
	}
	n.Navigate(-1)
	n.Navigate(len(pages))
	if n.current != vaulticPageBackup {
		t.Fatal("invalid destination changed the selected page")
	}
}
