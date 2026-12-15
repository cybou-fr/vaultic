package main

import (
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// The overview is a summary, not a second backup editor. Keep the same
// widgets for the same profile to preserve expanded details and keyboard focus.
type vaulticProtectionCardData struct {
	key, name, target, last, next, sample, details, warning string
	state                                                   vaulticProtectionState
}

func vaulticProtectionCardKey(id, name string) string {
	if vaulticValidIdentity(id) {
		return "id:" + id
	}
	return "legacy:" + name
}

type vaulticProtectionCard struct {
	content                                 fyne.CanvasObject
	data                                    vaulticProtectionCardData
	title, status, summary, warning, detail *widget.Label
	disclosure                              *widget.Accordion
	open                                    *widget.Button
}

func newVaulticProtectionCard(open func(string)) *vaulticProtectionCard {
	c := &vaulticProtectionCard{
		title: vaulticWrappedLabel(""), status: vaulticWrappedLabel(""),
		summary: vaulticWrappedLabel(""), warning: vaulticWrappedLabel(""), detail: vaulticWrappedLabel(""),
	}
	c.title.TextStyle = fyne.TextStyle{Bold: true}
	c.status.TextStyle = fyne.TextStyle{Bold: true}
	c.warning.Importance = widget.WarningImportance
	c.warning.Hide()
	c.detail.Selectable = true
	c.open = widget.NewButton(vaulticT("Ouvrir le profil"), func() { open(c.data.name) })
	c.open.Importance = widget.LowImportance
	c.disclosure = widget.NewAccordion(widget.NewAccordionItem(vaulticT("Détails techniques"), c.detail))
	c.content = vaulticSurfaceRaised(container.NewVBox(
		container.NewBorder(nil, nil, nil, c.open, c.title),
		c.status, c.summary, c.warning, c.disclosure,
	))
	return c
}

func (c *vaulticProtectionCard) Refresh(d vaulticProtectionCardData, busy bool) bool {
	changed := c.data != d
	if changed {
		c.data = d
		c.title.SetText(d.name)
		vaulticApplyProtectionStatus(c.status, d.state)
		c.summary.SetText(d.target + "\n" + d.last + "\n" + d.next + "\n" + d.sample)
		c.detail.SetText(d.details)
		c.warning.SetText(d.warning)
		if d.warning == "" {
			c.warning.Hide()
		} else {
			c.warning.Show()
		}
	}
	if c.open.Disabled() != busy {
		vaulticSetButtonEnabled(c.open, !busy)
		changed = true
	}
	return changed
}

type vaulticProtectionCards struct {
	content *fyne.Container
	open    func(string)
	cards   map[string]*vaulticProtectionCard
	order   []string
}

func newVaulticProtectionCards(content *fyne.Container, open func(string)) *vaulticProtectionCards {
	return &vaulticProtectionCards{content: content, open: open, cards: make(map[string]*vaulticProtectionCard)}
}

func (c *vaulticProtectionCards) Refresh(rows []vaulticProtectionCardData, busy bool) {
	next := make(map[string]*vaulticProtectionCard, len(rows))
	order := make([]string, 0, len(rows))
	objects := make([]fyne.CanvasObject, 0, len(rows))
	changed := false
	for _, data := range rows {
		card := c.cards[data.key]
		if card == nil {
			card = newVaulticProtectionCard(c.open)
		}
		changed = card.Refresh(data, busy) || changed
		next[data.key] = card
		order = append(order, data.key)
		objects = append(objects, card.content)
	}
	if !slices.Equal(c.order, order) {
		c.content.Objects = objects
		changed = true
	}
	if changed {
		c.content.Refresh()
	}
	c.cards, c.order = next, order
}
