package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

type vaulticAppearanceHooks struct {
	Window   fyne.Window
	Settings *vaulticSettings
	Persist  func() error
}

type vaulticAppearanceController struct {
	hooks   vaulticAppearanceHooks
	Select  *widget.Select
	Content fyne.CanvasObject
	syncing bool
}

func vaulticAppearanceChoice(mode string) string {
	switch vaulticNormalizeAppearance(mode) {
	case "light":
		return vaulticT("Clair")
	case "system":
		return vaulticT("Comme le système")
	default:
		return vaulticT("Sombre")
	}
}

func newVaulticAppearanceController(hooks vaulticAppearanceHooks) *vaulticAppearanceController {
	c := &vaulticAppearanceController{hooks: hooks}
	c.Select = widget.NewSelect([]string{vaulticAppearanceChoice("dark"), vaulticAppearanceChoice("light"), vaulticAppearanceChoice("system")}, c.changed)
	c.sync()
	c.Content = container.NewVBox(c.Select, vaulticMutedLabel(vaulticT("L’apparence s’applique au prochain démarrage. Le mode système reprend le thème du système au démarrage.")))
	return c
}

func (c *vaulticAppearanceController) sync() {
	c.syncing = true
	c.Select.SetSelected(vaulticAppearanceChoice(c.hooks.Settings.Appearance))
	c.syncing = false
}

func (c *vaulticAppearanceController) changed(choice string) {
	if c.syncing {
		return
	}
	var next string
	for _, mode := range []string{"dark", "light", "system"} {
		if choice == vaulticAppearanceChoice(mode) {
			next = mode
			break
		}
	}
	previous := c.hooks.Settings.Appearance
	if next == "" || next == vaulticNormalizeAppearance(previous) {
		c.sync()
		return
	}
	c.hooks.Settings.Appearance = next
	if err := c.hooks.Persist(); err != nil {
		c.hooks.Settings.Appearance = previous
		c.sync()
		dialog.ShowError(err, c.hooks.Window)
		return
	}
	dialog.ShowInformation(vaulticT("Apparence"), vaulticT("Redémarrez Vaultic pour appliquer la nouvelle apparence."), c.hooks.Window)
}
