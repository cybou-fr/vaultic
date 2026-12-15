package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type vaulticRepositoryHooks struct {
	Connect, Edit, Test, Forget func(vaulticDepot)
}

// vaulticRepositoryRow shows one saved repository: friendly name, provider,
// safe location (never credentials), last verification and the four actions.
// Forgetting only edits Vaultic's list; remote backups are never touched.
func vaulticRepositoryRow(depot vaulticDepot, active bool, h vaulticRepositoryHooks) (fyne.CanvasObject, []*widget.Button) {
	scheme := "local"
	if info, ok := vaulticBackendForAddress(depot.Location); ok {
		scheme = info.Scheme
	}
	icon := widget.NewIcon(vaulticBackendIcon(scheme, active))
	name := vaulticWrappedLabel(depot.Name)
	name.TextStyle = fyne.TextStyle{Bold: true}
	provider := vaulticMutedLabel(vaulticProviderName(depot.Location))
	var badge fyne.CanvasObject
	if active {
		mark := canvas.NewText(vaulticT("ACTIF"), vaulticAccent)
		mark.TextSize, mark.TextStyle = 11, fyne.TextStyle{Bold: true}
		badge = mark
	}
	head := container.NewBorder(nil, nil, container.NewGridWrap(fyne.NewSize(28, 28), icon), badge, name)
	location := vaulticMutedLabel(vaulticSafeLocation(depot.Location))
	location.Wrapping = fyne.TextWrapBreak
	location.Selectable = true
	verification := vaulticT("Dernière vérification : ") + vaulticVerificationSummary(depot)
	if !vaulticValidResticID(depot.ResticID) {
		verification = vaulticT("Identité du dépôt à confirmer avec son mot de passe.")
	}
	verified := vaulticMutedLabel(verification)
	if !vaulticValidResticID(depot.ResticID) {
		verified.Importance = widget.WarningImportance
	}

	connect := widget.NewButtonWithIcon(vaulticT("Se connecter"), theme.LoginIcon(), func() { h.Connect(depot) })
	if !active {
		connect.Importance = widget.MediumImportance
	} else {
		connect.Importance = widget.HighImportance
	}
	edit := widget.NewButtonWithIcon(vaulticT("Modifier"), theme.DocumentCreateIcon(), func() { h.Edit(depot) })
	test := widget.NewButtonWithIcon(vaulticT("Tester"), theme.ViewRefreshIcon(), func() { h.Test(depot) })
	forget := widget.NewButtonWithIcon(vaulticT("Oublier"), theme.DeleteIcon(), func() { h.Forget(depot) })
	forget.Importance = widget.LowImportance

	options := widget.NewAccordion(widget.NewAccordionItem(vaulticT("Options avancées"), vaulticActions(edit, forget)))
	body := container.NewVBox(head, provider, location, verified, vaulticActions(connect, test), options)
	return vaulticSurfaceRaised(body), []*widget.Button{connect, edit, test, forget}
}
