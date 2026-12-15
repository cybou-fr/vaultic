package main

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
)

func TestVaulticProtectionCardsPreserveDisclosureAndIdentity(t *testing.T) {
	test.NewTempApp(t)
	var opened string
	c := newVaulticProtectionCards(container.NewVBox(), func(name string) { opened = name })
	a := vaulticProtectionCardData{key: "id:a", name: "Documents", state: vaulticProtectionRecorded, target: "SSD", last: "Yesterday", next: "Tomorrow", sample: "No test", details: "Technical evidence"}
	b := vaulticProtectionCardData{key: "id:b", name: "Photos", state: vaulticProtectionWaiting, warning: "Reconnect"}
	c.Refresh([]vaulticProtectionCardData{a, b}, false)
	first := c.cards[a.key]
	first.disclosure.Open(0)
	if !first.disclosure.Items[0].Open || !c.cards[b.key].warning.Visible() {
		t.Fatal("details and warnings must be independently visible")
	}
	a.name, a.state, a.warning = "Renamed", vaulticProtectionFailed, "Check the latest attempt"
	c.Refresh([]vaulticProtectionCardData{a, b}, true)
	if c.cards[a.key] != first || !first.disclosure.Items[0].Open || !first.open.Disabled() {
		t.Fatal("refresh replaced the card, discarded details, or left actions active")
	}
	if !first.warning.Visible() || first.status.Text != a.state.label() || !strings.Contains(first.summary.Text, a.sample) {
		t.Fatal("updated state or verification scope was hidden")
	}
	c.Refresh([]vaulticProtectionCardData{a, b}, false)
	first.open.OnTapped()
	if opened != "Renamed" {
		t.Fatal("action used the stale profile name")
	}
	c.Refresh([]vaulticProtectionCardData{b}, false)
	if _, exists := c.cards[a.key]; exists || len(c.content.Objects) != 1 {
		t.Fatal("deleted card remains")
	}
	a.key = "id:replacement"
	c.Refresh([]vaulticProtectionCardData{a, b}, false)
	if c.cards[a.key] == first || c.cards[a.key].disclosure.Items[0].Open {
		t.Fatal("replacement inherited another profile's disclosure")
	}
}
