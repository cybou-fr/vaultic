package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/restic/restic/internal/global"
)

// Page builders. Each one only lays out widgets that vaulticMain created: they
// own no state and call no engine code, so they can be built and tested apart
// from the application shell.

// Indexes of the pages in the navigation, shared by the page list and the
// shortcuts of the overview.
const (
	vaulticPageOverview = iota
	vaulticPageBackup
	vaulticPageSnapshots
	vaulticPageStorage
	vaulticPageIntegrity
	vaulticPageActivity
	vaulticPageRepositories
	vaulticPageSettings
)

type vaulticOverviewParts struct {
	SourceCount, SnapshotCount fyne.CanvasObject
	Repository                 fyne.CanvasObject
	RecentRun                  fyne.CanvasObject
	RecentSnapshot             fyne.CanvasObject
	NextStep                   fyne.CanvasObject
	FirstGuide                 *vaulticFirstBackupGuide
	Protection                 fyne.CanvasObject
	ProtectionWarning          fyne.CanvasObject
	ProtectionSummary          fyne.CanvasObject
	StartBackup, Setup         *widget.Button
	ViewSnapshots, ViewStorage *widget.Button
}

func vaulticOverviewPage(p vaulticOverviewParts) *container.Scroll {
	snapshotOverview := vaulticSurface(container.NewVBox(
		vaulticHeading(vaulticT("Dernière activité"), 19),
		vaulticCaption(vaulticT("Instantanés")),
		p.RecentSnapshot,
	))
	statGrid := container.NewVBox(
		container.NewGridWithColumns(2,
			vaulticStatCard(vaulticT("SOURCES CONFIGURÉES"), p.SourceCount),
			vaulticStatCard(vaulticT("INSTANTANÉS CONSULTÉS"), p.SnapshotCount),
		),
		container.NewGridWithColumns(2,
			vaulticStatCard(vaulticT("DÉPÔT ACTIF"), p.Repository),
			vaulticStatCard(vaulticT("DERNIÈRE SAUVEGARDE RÉUSSIE"), p.RecentRun),
		),
	)
	nextBody := container.NewVBox(p.FirstGuide.title, p.NextStep, vaulticActions(p.StartBackup, p.ViewSnapshots, p.Setup), p.FirstGuide.Content)
	nextStep := vaulticSurface(nextBody)
	content := container.NewVBox(
		vaulticHeading(vaulticT("Vue d’ensemble"), 26),
	)
	if p.ProtectionWarning != nil {
		content.Add(p.ProtectionWarning)
	}
	content.Add(nextStep)
	if p.Protection != nil {
		scope := vaulticWrappedLabel(vaulticT("Les résultats concernent les identifiants actuels. Un test de restauration ne vérifie qu'un fichier, à une date donnée, et ne garantit ni la présence actuelle de l'instantané ni une restauration complète."))
		scope.Importance = widget.LowImportance
		protection := container.NewVBox(vaulticHeading(vaulticT("Protection par profil"), 19))
		if p.ProtectionSummary != nil {
			protection.Add(p.ProtectionSummary)
		}
		protection.Add(p.Protection)
		protection.Add(scope)
		content.Add(protection)
	}
	// Technical counts describe loaded metadata, not protection. Keep them
	// available without pushing the actionable profile cards below the fold.
	content.Add(widget.NewAccordion(widget.NewAccordionItem(vaulticT("Détails techniques"), container.NewVBox(
		snapshotOverview, statGrid, p.ViewStorage,
	))))
	return container.NewVScroll(container.NewPadded(content))
}

type vaulticRepositoriesParts struct {
	SavedList                   fyne.CanvasObject
	ActiveRepository            fyne.CanvasObject
	Password                    fyne.CanvasObject
	Remember                    fyne.CanvasObject
	Verify, EditAuth, ClearAuth fyne.CanvasObject
	Setup                       fyne.CanvasObject
	FirstReturn                 fyne.CanvasObject
	ActiveSectionReady          func(func(bool))
}

func vaulticRepositoriesPage(p vaulticRepositoriesParts) *container.Scroll {
	savedRepositories := vaulticSurface(container.NewVBox(
		vaulticHeading(vaulticT("Dépôts enregistrés"), 20),
		p.SavedList,
		vaulticWrappedLabel(vaulticT("« Oublier » retire seulement le dépôt de Vaultic : aucune sauvegarde n'est supprimée, localement ou à distance.")),
	))
	activeConfiguration := vaulticSurface(container.NewVBox(
		vaulticHeading(vaulticT("Dépôt actif"), 20),
		p.ActiveRepository,
		vaulticWrappedLabel(vaulticT("Saisissez le mot de passe restic du dépôt sélectionné, puis vérifiez la connexion. Sans mot de passe, seul l'accès au dépôt est testé.")),
		p.Password,
		p.Remember,
		p.Verify,
		p.EditAuth,
		p.ClearAuth,
	))
	content := container.NewVBox(vaulticHeading(vaulticT("Dépôts"), 26))
	if p.FirstReturn != nil {
		content.Add(p.FirstReturn)
	}
	content.Add(savedRepositories)
	content.Add(activeConfiguration)
	content.Add(p.Setup)
	if p.ActiveSectionReady != nil {
		p.ActiveSectionReady(func(active bool) {
			if active {
				activeConfiguration.Show()
			} else {
				activeConfiguration.Hide()
			}
		})
	}
	return container.NewVScroll(container.NewPadded(content))
}

type vaulticBackupParts struct {
	Profile                         fyne.CanvasObject // profile drop-down
	NewProfile, RenameProfile       fyne.CanvasObject
	DuplicateProfile, DeleteProfile fyne.CanvasObject
	Exclusions, PreviewExclusions   fyne.CanvasObject
	ExclusionSummary                fyne.CanvasObject
	Sources                         fyne.CanvasObject // already framed source section
	ManualDestination               fyne.CanvasObject
	FirstReturn                     fyne.CanvasObject
	BackupNow, LastReport           fyne.CanvasObject
	Retention                       fyne.CanvasObject
	TabsReady                       func(*container.AppTabs)
}

// vaulticBackupPage returns the page and the scroll container of the
// Automatisation tab, which needs focus-following.
func vaulticBackupPage(p vaulticBackupParts, automationContent fyne.CanvasObject) (page fyne.CanvasObject, scrolls []*container.Scroll) {
	automationScroll := container.NewScroll(container.NewPadded(automationContent))
	retentionScroll := container.NewScroll(container.NewPadded(p.Retention))
	launchActions := container.NewVBox()
	if p.ManualDestination != nil {
		launchActions.Add(p.ManualDestination)
	}
	launchActions.Add(vaulticWrappedLabel(vaulticT("Le dépôt doit se trouver en dehors des dossiers sauvegardés.")))
	if p.FirstReturn != nil {
		launchActions.Add(p.FirstReturn)
	}
	launchActions.Add(p.BackupNow)
	launchActions.Add(p.LastReport)
	profileOptions := widget.NewAccordion(widget.NewAccordionItem(vaulticT("Options avancées"), container.NewVBox(
		vaulticActions(p.DuplicateProfile, p.DeleteProfile),
		vaulticActions(p.Exclusions, p.PreviewExclusions),
	)))
	launchScroll := container.NewVScroll(container.NewPadded(container.NewBorder(
		nil, container.NewVBox(p.ExclusionSummary, profileOptions, vaulticSurface(launchActions)),
		nil, nil, vaulticSurface(p.Sources),
	)))
	tabs := container.NewAppTabs(
		container.NewTabItemWithIcon(vaulticT("Lancement"), theme.MediaPlayIcon(), launchScroll),
		container.NewTabItemWithIcon(vaulticT("Automatisation"), theme.HistoryIcon(), automationScroll),
		container.NewTabItemWithIcon(vaulticT("Conservation"), theme.DeleteIcon(), retentionScroll),
	)
	if p.TabsReady != nil {
		p.TabsReady(tabs)
	}
	page = container.NewBorder(
		container.NewPadded(container.NewVBox(
			vaulticHeading(vaulticT("Sauvegarde"), 26),
			widget.NewForm(widget.NewFormItem(vaulticT("Profil"), container.NewBorder(nil, nil, nil,
				container.NewHBox(p.NewProfile, p.RenameProfile), p.Profile))),
		)),
		nil, nil, nil,
		tabs,
	)
	return page, []*container.Scroll{launchScroll, automationScroll, retentionScroll}
}

func vaulticSnapshotPage(c *vaulticSnapshotsController, repositoryContext fyne.CanvasObject) *container.Scroll {
	top := container.NewVBox(c.Empty, vaulticActions(c.FindFile, c.Refresh), c.Search, c.SearchCount)
	c.SnapshotBrowser = container.NewBorder(top, nil, nil, nil, c.Results)
	c.RestorePage = container.NewVScroll(container.NewPadded(container.NewVBox(
		vaulticHeading(vaulticT("Restauration"), 26), repositoryContext,
		c.SnapshotBrowser, c.RecoveryStudio,
	)))
	return c.RestorePage
}

type vaulticStorageParts struct {
	Analyze                  fyne.CanvasObject
	Updated                  fyne.CanvasObject
	Volume, Blobs, Snapshots fyne.CanvasObject
}

func vaulticStoragePage(p vaulticStorageParts) *container.Scroll {
	return container.NewVScroll(container.NewPadded(container.NewVBox(
		vaulticPageHeading(vaulticT("Stockage"), vaulticT("Mesurez les données réellement référencées par les instantanés.")),
		vaulticSurface(container.NewVBox(
			vaulticWrappedLabel(vaulticT("Cette analyse lit les métadonnées du dépôt. Elle peut prendre du temps sur les dépôts volumineux et peut être annulée.")),
			p.Analyze,
			p.Updated,
		)),
		container.NewGridWithColumns(2,
			vaulticStatCard(vaulticT("VOLUME DES BLOBS"), p.Volume),
			vaulticStatCard(vaulticT("BLOBS RÉFÉRENCÉS"), p.Blobs),
		),
		vaulticStatCard(vaulticT("INSTANTANÉS ANALYSÉS"), p.Snapshots),
		vaulticSurface(vaulticWrappedLabel(vaulticT("Mesure restic raw-data : taille des blocs référencés, hors métadonnées du dépôt, fichiers non référencés et espace disque libre. Ce n'est pas la taille physique complète du dépôt."))),
	)))
}

func vaulticIntegrityPage(check fyne.CanvasObject) *container.Scroll {
	description := widget.NewLabel(vaulticT("La vérification contrôle la structure du dépôt. Elle ne supprime pas vos sauvegardes."))
	description.Wrapping = fyne.TextWrapWord
	return container.NewVScroll(container.NewPadded(container.NewVBox(
		vaulticHeading(vaulticT("Intégrité"), 26),
		vaulticSurface(container.NewVBox(
			vaulticHeading(vaulticT("Contrôle du dépôt"), 20),
			description,
			check,
		)),
	)))
}

func vaulticActivityPage(logs fyne.CanvasObject, clear func(), history ...fyne.CanvasObject) fyne.CanvasObject {
	session := vaulticSurface(container.NewBorder(
		container.NewHBox(widget.NewLabel(vaulticT("Événements de cette session")), layout.NewSpacer(), widget.NewButtonWithIcon(vaulticT("Effacer"), theme.ContentClearIcon(), clear)),
		nil, nil, nil, container.NewVScroll(logs),
	))
	var body fyne.CanvasObject = session
	if len(history) > 0 && history[0] != nil {
		body = container.NewAppTabs(
			container.NewTabItem(vaulticT("Historique des opérations"), history[0]),
			container.NewTabItem(vaulticT("Journal technique"), session),
		)
	}
	return container.NewBorder(
		container.NewPadded(vaulticHeading(vaulticT("Activité"), 26)),
		nil, nil, nil, container.NewPadded(body),
	)
}

func vaulticSettingsPage(background, language, update, diagnostics fyne.CanvasObject, appearance ...fyne.CanvasObject) *container.Scroll {
	content := container.NewVBox(vaulticHeading(vaulticT("Paramètres"), 26))
	if len(appearance) > 0 && appearance[0] != nil {
		content.Add(vaulticSurface(container.NewVBox(vaulticHeading(vaulticT("Apparence"), 19), appearance[0])))
	}
	content.Add(vaulticSurface(container.NewVBox(
		vaulticHeading(vaulticT("Langue")+" / Language", 19),
		language,
	)))
	content.Add(vaulticSurface(container.NewVBox(
		vaulticHeading(vaulticT("Arrière-plan"), 19),
		background,
	)))
	content.Add(vaulticSurface(container.NewVBox(
		vaulticHeading(vaulticT("Diagnostic"), 19),
		diagnostics,
	)))
	content.Add(vaulticSurface(container.NewVBox(
		vaulticHeading(vaulticT("À propos de Vaultic"), 19),
		vaulticWrappedLabel(vaulticT("Les dépôts Vaultic utilisent le format restic.")),
		vaulticWrappedLabel(vaulticT("Licence Apache-2.0 (Vaultic), BSD-2-Clause (restic).")),
		widget.NewLabel("Vaultic "+vaulticVersionLine()),
		widget.NewLabel(vaulticT("Auteur : ")+vaulticAuthor),
		widget.NewLabel(vaulticT("Moteur intégré — ")+global.Version),
		update,
	)))
	return container.NewVScroll(container.NewPadded(content))
}

// vaulticNavigation owns the sidebar, the page stack and the navigation state.
type vaulticNavigation struct {
	Sidebar fyne.CanvasObject
	menu    *container.Scroll
	Pages   *fyne.Container // stack showing the current page
	pages   []fyne.CanvasObject
	buttons  []*widget.Button
	advanced        *widget.Accordion
	advancedCurrent *widget.Label
	current         int
}

// Rebuilt by vaulticLocalizeTables.
var vaulticNavLabels = []string{vaulticL("Vue d'ensemble"), vaulticL("Sauvegarde"), vaulticL("Restaurer"), vaulticL("Stockage"), vaulticL("Intégrité"), vaulticL("Activité"), vaulticL("Dépôts"), vaulticL("Paramètres")}

func vaulticNewNavigation(pages []fyne.CanvasObject) *vaulticNavigation {
	n := &vaulticNavigation{pages: pages, Pages: container.NewStack(pages[0]), current: -1}
	icons := []fyne.Resource{theme.HomeIcon(), theme.MediaPlayIcon(), theme.HistoryIcon(), theme.StorageIcon(), theme.ConfirmIcon(), theme.ListIcon(), theme.StorageIcon(), theme.SettingsIcon()}
	n.buttons = make([]*widget.Button, len(vaulticNavLabels))
	for i := range vaulticNavLabels {
		index := i
		button := widget.NewButtonWithIcon(vaulticNavLabels[i], icons[i], func() { n.Navigate(index) })
		button.Alignment = widget.ButtonAlignLeading
		button.Importance = widget.LowImportance
		n.buttons[i] = button
	}
	// Keep everyday destinations visible. Advanced tools remain available
	// without competing with backup and restore, and Settings is independent.
	tools := container.New(layout.NewCustomPaddedVBoxLayout(4),
		n.buttons[vaulticPageIntegrity], n.buttons[vaulticPageStorage])
	n.advanced = widget.NewAccordion(widget.NewAccordionItem(vaulticT("Outils avancés"), tools))
	// A wrapped label avoids changing sidebar width when the active
	// advanced page changes. It remains visible if the group is closed.
	n.advancedCurrent = vaulticMutedLabel("")
	n.advancedCurrent.Hide()
	items := []fyne.CanvasObject{
		n.buttons[vaulticPageOverview], n.buttons[vaulticPageBackup],
		n.buttons[vaulticPageSnapshots], n.buttons[vaulticPageRepositories],
		n.buttons[vaulticPageActivity], widget.NewSeparator(), n.advanced, n.advancedCurrent,
		widget.NewSeparator(), n.buttons[vaulticPageSettings],
	}
	brand := container.NewHBox(container.NewGridWrap(fyne.NewSize(36, 36), widget.NewIcon(vaulticAppIcon())), container.NewCenter(vaulticHeading(vaulticT("Vaultic"), 24)))
	n.menu = container.NewVScroll(container.New(layout.NewCustomPaddedVBoxLayout(4), items...))
	n.Sidebar = container.NewStack(canvas.NewRectangle(vaulticSidebar), container.NewPadded(container.NewBorder(
		container.NewVBox(brand, widget.NewSeparator()), nil, nil, nil, n.menu,
	)))
	n.Navigate(vaulticPageOverview)
	return n
}

// Navigate preserves existing page objects, scroll offsets and edited values.
// Reveal an advanced destination when opened by a contextual action.
func (n *vaulticNavigation) Navigate(index int) {
	if index < 0 || index >= len(n.pages) || index >= len(n.buttons) {
		return
	}
	if index == vaulticPageIntegrity || index == vaulticPageStorage {
		n.advancedCurrent.SetText(vaulticT("Section actuelle : ") + vaulticNavLabels[index])
		n.advancedCurrent.Show()
		if !n.advanced.Items[0].Open {
			n.advanced.Open(0)
		}
	} else {
		n.advancedCurrent.Hide()
	}
	if n.current != index {
		n.Pages.Objects = []fyne.CanvasObject{n.pages[index]}
		n.Pages.Refresh()
		for i, b := range n.buttons {
			importance := widget.LowImportance
			if i == index {
				importance = widget.HighImportance
			}
			if b.Importance != importance {
				b.Importance = importance
				b.Refresh()
			}
		}
		n.current = index
	}
	if n.menu.Size().Height > 0 && fyne.CurrentApp().Driver().CanvasForObject(n.menu) != nil {
		vaulticScrollIntoView(n.menu, n.buttons[index])
	}
}

// vaulticStatusBar is the strip under every page: progress and status text.
func vaulticStatusBar(progress, status, cancel fyne.CanvasObject) fyne.CanvasObject {
	title := widget.NewLabelWithStyle(vaulticT("ÉTAT"), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	return container.NewVBox(
		widget.NewSeparator(),
		progress,
		container.NewBorder(nil, nil, title, cancel, status),
	)
}
