package main

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

type vaulticFirstBackupGuide struct {
	Content *fyne.Container
	title   *widget.Label
	rows    [4]*widget.Label
}

func newVaulticFirstBackupGuide() *vaulticFirstBackupGuide {
	g := &vaulticFirstBackupGuide{title: vaulticWrappedLabel("")}
	g.title.TextStyle = fyne.TextStyle{Bold: true}
	g.Content = container.NewVBox(g.title)
	for i := range g.rows {
		g.rows[i] = vaulticWrappedLabel("")
		g.Content.Add(g.rows[i])
	}
	g.Content.Hide()
	return g
}

func (g *vaulticFirstBackupGuide) Refresh(f vaulticFirstBackupFacts) {
	step := vaulticFirstBackupNext(f)
	if step == vaulticFirstComplete {
		g.Content.Hide()
		return
	}
	g.title.SetText(fmt.Sprintf(vaulticT("Première sauvegarde · étape %d sur 4"), int(step)+1))
	titles := []string{
		vaulticT("Choisir les fichiers et dossiers"),
		vaulticT("Choisir le lieu de sauvegarde"),
		vaulticT("Confirmer le dépôt et son mot de passe"),
		vaulticT("Vérifier et lancer la première sauvegarde"),
	}
	done := []bool{f.HasSources, f.HasRepository, f.HasPassword && f.HasBinding, false}
	for i, row := range g.rows {
		state := vaulticT("À faire")
		if done[i] {
			state = vaulticT("Prêt")
		} else if i == int(step) {
			state = vaulticT("Étape actuelle")
		}
		row.TextStyle = fyne.TextStyle{Bold: i == int(step)}
		row.Importance = widget.MediumImportance
		if done[i] {
			row.Importance = widget.LowImportance
		}
		row.SetText(fmt.Sprintf("%d. %s — %s", i+1, titles[i], state))
	}
	g.Content.Show()
}

func vaulticConfirmFirstBackup(w fyne.Window, reviewed vaulticFirstBackupReview, current func() vaulticFirstBackupReview, ready func() bool, launch func()) {
	sources := vaulticWrappedLabel(strings.Join(reviewed.Sources, "\n"))
	excludes := vaulticWrappedLabel(vaulticT("Aucune exclusion"))
	if len(reviewed.Excludes) != 0 {
		excludes.SetText(strings.Join(reviewed.Excludes, "\n"))
	}
	destination := reviewed.Repository
	if vaulticLocalRepository(destination) {
		destination = vaulticResolvedRepository(destination)
	}
	warning := vaulticWrappedLabel(vaulticT("Conservez le mot de passe de chiffrement en lieu sûr. Sans une clé utilisable, Vaultic ne peut pas récupérer vos données."))
	warning.Importance = widget.WarningImportance
	body := container.NewVBox(
		vaulticWrappedLabel(vaulticT("Profil")+" : "+reviewed.ProfileName),
		vaulticWrappedLabel(vaulticT("Destination de la sauvegarde manuelle")+" : "+vaulticSafeLocation(destination)),
		warning,
		vaulticWrappedLabel(vaulticT("Sources")),
		sources,
		vaulticWrappedLabel(vaulticT("Exclusions")),
		excludes,
		vaulticWrappedLabel(vaulticT("Cette action lance une seule sauvegarde. La planification peut être configurée séparément.")),
	)
	scroll := container.NewVScroll(body)
	size := w.Canvas().Size()
	scroll.SetMinSize(fyne.NewSize(min(620, size.Width-80), min(420, size.Height-150)))
	dialog.NewCustomConfirm(vaulticT("Vérifier la première sauvegarde"), vaulticT("Sauvegarder maintenant"), vaulticT("Annuler"), scroll, func(ok bool) {
		if !ok {
			return
		}
		if !ready() || !reviewed.matches(current()) {
			dialog.ShowInformation(vaulticT("Configuration modifiée"), vaulticT("Vérifiez à nouveau les sources et la destination avant de lancer la sauvegarde."), w)
			return
		}
		launch()
	}, w).Show()
}
