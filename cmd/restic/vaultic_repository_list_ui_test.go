package main

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestVaulticRepositoryRowKeepsSecondaryActionsAndFullSafeLocation(t *testing.T) {
	test.NewTempApp(t)
	depot := vaulticDepot{Name: "Long repository " + strings.Repeat("x", 80), Location: "local:/backup/" + strings.Repeat("x", 160)}
	var edited, forgotten string
	row, buttons := vaulticRepositoryRow(depot, true, vaulticRepositoryHooks{
		Connect: func(vaulticDepot) {}, Test: func(vaulticDepot) {},
		Edit: func(d vaulticDepot) { edited = d.Name },
		Forget: func(d vaulticDepot) { forgotten = d.Name },
	})
	if len(buttons) != 4 {
		t.Fatal("repository actions no longer participate in the existing busy gate")
	}
	var location *widget.Label
	var disclosure *widget.Accordion
	var visit func(fyne.CanvasObject)
	visit = func(obj fyne.CanvasObject) {
		switch v := obj.(type) {
		case *widget.Label:
			if v.Text == vaulticSafeLocation(depot.Location) {
				location = v
			}
		case *widget.Accordion:
			disclosure = v
		case *fyne.Container:
			for _, child := range v.Objects {
				visit(child)
			}
		}
	}
	visit(row)
	if location == nil || !location.Selectable || location.Wrapping != fyne.TextWrapBreak {
		t.Fatal("full sanitized location must be readable and selectable")
	}
	if disclosure == nil || disclosure.Items[0].Open {
		t.Fatal("secondary actions should start collapsed")
	}
	disclosure.Open(0)
	buttons[1].OnTapped()
	buttons[3].OnTapped()
	if edited != depot.Name || forgotten != depot.Name {
		t.Fatal("secondary actions lost their original callbacks")
	}
}
