package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/restic/restic/internal/global"
)

// Rebuilt by vaulticLocalizeTables.
var vaulticNoSnapshotSelected = vaulticL("Sélectionnez un instantané pour le parcourir ou le restaurer.")

// vaulticSnapshotsHooks connects the snapshot page to the application shell.
type vaulticSnapshotsHooks struct {
	Window           fyne.Window
	App              fyne.App
	ActiveRepository func() string
	DepotID          func(string) string
	ResticID         func(string) string
	History          *vaulticHistoryStore
	UpdateActions    func()
	// Run runs an engine operation through the single gate.
	Run func(title string, fn func(context.Context, global.Options) error)
	// RunWithDepot runs fn through the gate and then done on the UI thread.
	RunWithDepot      func(title string, fn func(context.Context, global.Options) error, done func() error)
	RunVersionPage    func(fyne.Window, func(context.Context, global.Options) error, func() error, func())
	RunVersionRestore func(fyne.Window, func(context.Context, global.Options) error, func() error, func())
	CancelVersionPage func()
}

// vaulticSnapshotsController owns the snapshot list of the active repository,
// the selection, the per-snapshot size cache and the controls of the page.
type vaulticSnapshotsController struct {
	hooks     vaulticSnapshotsHooks
	snapshots []vaulticSnapshot // complete loaded list
	visible   []vaulticSnapshot // filtered list shown to the user
	metrics   map[string]vaulticSnapshotMetrics
	selected  int
	loaded    bool

	list       *widget.List
	emptyLabel *widget.Label
	details    *widget.Label

	Empty                  fyne.CanvasObject
	Results                *fyne.Container
	DetailsScroll          *container.Scroll
	CountValue             *canvas.Text
	RecentValue            *widget.Label
	Search                 *widget.Entry
	SearchCount            *widget.Label
	FindFile               *widget.Button
	RecoveryStudio         *fyne.Container
	SnapshotBrowser        *fyne.Container
	RestorePage            *container.Scroll
	closeStudio            func()
	refreshStudio          func(bool)
	Refresh, Explorer      *widget.Button
	DetailsButton, Compare *widget.Button
	Restore                *widget.Button
}

func newVaulticSnapshotsController(hooks vaulticSnapshotsHooks) *vaulticSnapshotsController {
	c := &vaulticSnapshotsController{hooks: hooks, metrics: map[string]vaulticSnapshotMetrics{}, selected: -1}
	c.CountValue = vaulticHeading("—", 24)
	c.RecentValue = widget.NewLabel(vaulticT("Aucun instantané consulté"))
	c.RecentValue.Wrapping = fyne.TextWrapWord
	c.list = widget.NewList(
		func() int { return len(c.visible) },
		vaulticTimelineTemplate,
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if id < 0 || id >= len(c.visible) {
				return
			}
			var previous *vaulticSnapshot
			if id > 0 {
				previous = &c.visible[id-1]
			}
			var metrics *vaulticSnapshotMetrics
			if saved, ok := c.metrics[c.visible[id].ID]; ok {
				metrics = &saved
			}
			vaulticUpdateTimelineRow(obj, c.visible[id], previous, metrics)
		},
	)
	c.emptyLabel = vaulticWrappedLabel(vaulticT("Recherchez directement un fichier ou affichez la liste des sauvegardes."))
	c.Empty = vaulticSurface(c.emptyLabel)
	c.details = vaulticWrappedLabel(vaulticNoSnapshotSelected)
	c.DetailsScroll = container.NewVScroll(c.details)
	c.DetailsScroll.SetMinSize(fyne.NewSize(0, 64))
	c.list.OnSelected = func(id widget.ListItemID) {
		if id >= 0 && id < len(c.visible) {
			c.selected = id
			c.showDetails(c.visible[id])
		}
		hooks.UpdateActions()
	}
	c.list.OnUnselected = func(id widget.ListItemID) {
		if c.selected == id {
			c.selected = -1
			c.details.SetText(vaulticNoSnapshotSelected)
			hooks.UpdateActions()
		}
	}
	c.Search = widget.NewEntry()
	c.Search.Hide()
	c.Search.SetPlaceHolder(vaulticT("Rechercher par date, machine, source ou identifiant"))
	c.SearchCount = vaulticWrappedLabel("")
	c.SearchCount.Hide()
	c.Search.OnChanged = func(string) { c.applySearch() }
	c.FindFile = widget.NewButtonWithIcon(vaulticT("Retrouver un fichier"), theme.SearchIcon(), c.findFileVersions)
	c.FindFile.Importance = widget.HighImportance
	c.FindFile.Disable()
	c.RecoveryStudio = container.NewVBox()
	c.RecoveryStudio.Hide()
	c.Refresh = widget.NewButton(vaulticT("Actualiser les instantanés"), c.reload)
	c.Explorer = widget.NewButton(vaulticT("Parcourir les fichiers…"), c.browse)
	c.DetailsButton = widget.NewButtonWithIcon(vaulticT("Taille et fichiers…"), theme.InfoIcon(), c.measure)
	c.Compare = widget.NewButtonWithIcon(vaulticT("Comparer…"), theme.SearchIcon(), c.compare)
	c.Restore = widget.NewButton(vaulticT("Restaurer le tout…"), c.restore)
	c.Explorer.Importance = widget.HighImportance
	actions := container.NewVBox(container.NewGridWithColumns(2, c.Explorer, c.Restore),
		widget.NewAccordion(widget.NewAccordionItem(vaulticT("Détails et comparaison"), container.NewVBox(
			c.DetailsScroll, container.NewGridWithColumns(2, c.DetailsButton, c.Compare),
		))))
	c.Results = container.NewBorder(nil, container.NewPadded(vaulticSurface(actions)), nil, nil,
		container.NewPadded(vaulticSurface(vaulticListViewport(c.list))))
	c.Results.Hide()
	return c
}

// vaulticSnapshotDetailText is the text shown for the selected snapshot.
func vaulticSnapshotDetailText(sn vaulticSnapshot, metrics *vaulticSnapshotMetrics) string {
	text := fmt.Sprintf(vaulticT("Instantané : %s\nDate : %s\nMachine : %s\nSources :\n%s"), sn.ID, sn.Time.Local().Format(vaulticT("02/01/2006 à 15:04")), sn.Hostname, strings.Join(sn.Paths, "\n"))
	if metrics != nil {
		text += "\n\n" + vaulticFormatSnapshotMetrics(*metrics)
	}
	return text
}

// vaulticLatestSnapshotTime returns the most recent snapshot time of a list.
func vaulticLatestSnapshotTime(list []vaulticSnapshot) (time.Time, bool) {
	if len(list) == 0 {
		return time.Time{}, false
	}
	latest := list[0].Time
	for _, candidate := range list[1:] {
		if candidate.Time.After(latest) {
			latest = candidate.Time
		}
	}
	return latest, true
}

func (c *vaulticSnapshotsController) showDetails(sn vaulticSnapshot) {
	var metrics *vaulticSnapshotMetrics
	if saved, ok := c.metrics[sn.ID]; ok {
		metrics = &saved
	}
	c.details.SetText(vaulticSnapshotDetailText(sn, metrics))
}

// Count returns the number of loaded snapshots.
func (c *vaulticSnapshotsController) Count() int { return len(c.snapshots) }

// Selected returns the selected snapshot.
func (c *vaulticSnapshotsController) Selected() (vaulticSnapshot, bool) {
	if c.selected < 0 || c.selected >= len(c.visible) {
		return vaulticSnapshot{}, false
	}
	return c.visible[c.selected], true
}

func (c *vaulticSnapshotsController) resetSelection() {
	c.selected = -1
	c.list.UnselectAll()
	c.details.SetText(vaulticNoSnapshotSelected)
	c.hooks.UpdateActions()
}

// Clear forgets the loaded snapshots, for example after switching repository.
func (c *vaulticSnapshotsController) Clear() {
	if c.closeStudio != nil {
		c.closeStudio()
	}
	c.snapshots, c.visible = nil, nil
	c.loaded = false
	c.Search.SetText("")
	c.SearchCount.SetText("")
	c.SearchCount.Hide()
	c.resetSelection()
	c.list.Refresh()
	c.CountValue.Text = "—"
	c.CountValue.Refresh()
	c.RecentValue.SetText(vaulticT("Aucun instantané consulté"))
	c.metrics = map[string]vaulticSnapshotMetrics{}
}

// UpdateState enables the controls for the current application state.
func (c *vaulticSnapshotsController) UpdateState(busy bool) {
	if len(c.visible) == 0 {
		c.Results.Hide()
		c.Empty.Show()
	} else {
		c.Empty.Hide()
		c.Results.Show()
	}
	hasRepo := c.hooks.ActiveRepository() != ""
	if !hasRepo {
		c.emptyLabel.SetText(vaulticT("Connectez un dépôt existant pour retrouver vos fichiers. Vous pouvez restaurer sans créer de sauvegarde."))
	} else if c.loaded && len(c.snapshots) > 0 && len(c.visible) == 0 {
		c.emptyLabel.SetText(vaulticT("Aucun instantané ne correspond à la recherche."))
	} else if c.loaded {
		c.emptyLabel.SetText(vaulticT("Ce dépôt ne contient aucun instantané."))
	} else {
		c.emptyLabel.SetText(vaulticT("Recherchez directement un fichier ou affichez la liste des sauvegardes."))
	}
	if hasRepo && c.loaded && len(c.snapshots) > 0 {
		c.Search.Show()
		if busy {
			c.Search.Disable()
		} else {
			c.Search.Enable()
		}
	} else {
		c.Search.Disable()
		c.Search.Hide()
	}
	if hasRepo {
		c.FindFile.Show()
	} else {
		c.FindFile.Hide()
	}
	vaulticSetButtonEnabled(c.FindFile, !busy && hasRepo)
	canUse := hasRepo && !busy && c.selected >= 0 && c.selected < len(c.visible)
	vaulticSetButtonEnabled(c.Explorer, canUse)
	vaulticSetButtonEnabled(c.Restore, canUse)
	vaulticSetButtonEnabled(c.DetailsButton, canUse)
	vaulticSetButtonEnabled(c.Compare, canUse && len(c.snapshots) > 1)
	if c.refreshStudio != nil {
		c.refreshStudio(busy)
	}
}

// Search only the loaded snapshot metadata; this never reads the repository.
func vaulticFilterSnapshots(list []vaulticSnapshot, query string) []vaulticSnapshot {
	terms := strings.Fields(strings.ToLower(query))
	if len(terms) == 0 {
		return list
	}
	out := make([]vaulticSnapshot, 0)
	for _, sn := range list {
		fields := []string{sn.ID, sn.ShortID, sn.Hostname, sn.Time.Local().Format("2006-01-02 02/01/2006 15:04")}
		fields = append(fields, sn.Paths...)
		haystack := strings.ToLower(strings.Join(fields, " "))
		match := true
		for _, term := range terms {
			if !strings.Contains(haystack, term) {
				match = false
				break
			}
		}
		if match {
			out = append(out, sn)
		}
	}
	return out
}

func (c *vaulticSnapshotsController) applySearch() {
	c.visible = vaulticFilterSnapshots(c.snapshots, c.Search.Text)
	if c.loaded && len(c.snapshots) > 0 {
		c.SearchCount.Show()
		c.SearchCount.SetText(fmt.Sprintf(vaulticT("%d sur %d instantané(s)"), len(c.visible), len(c.snapshots)))
	} else {
		c.SearchCount.SetText("")
		c.SearchCount.Hide()
	}
	// A filtered index must never retain the identity of a previous row.
	c.resetSelection()
	c.list.Refresh()
}

func (c *vaulticSnapshotsController) setList(list []vaulticSnapshot) {
	c.snapshots = list
	c.loaded = true
	c.applySearch()
	c.CountValue.Text = fmt.Sprintf("%d", len(list))
	c.CountValue.Refresh()
	if latest, ok := vaulticLatestSnapshotTime(list); ok {
		c.RecentValue.SetText(vaulticT("Dernier instantané : ") + latest.Local().Format(vaulticT("02/01/2006 à 15:04")))
	} else {
		c.RecentValue.SetText(vaulticT("Aucun instantané dans ce dépôt"))
	}
}

func (c *vaulticSnapshotsController) reload() {
	c.hooks.Run(vaulticT("Lecture des instantanés"), func(ctx context.Context, g global.Options) error {
		var out bytes.Buffer
		term := g.Term.(*vaulticTerminal)
		term.output = &out
		if err := runSnapshots(ctx, SnapshotOptions{}, g, nil, term); err != nil {
			return err
		}
		var list []vaulticSnapshot
		if err := json.Unmarshal(out.Bytes(), &list); err != nil {
			return fmt.Errorf(vaulticT("Décodage des instantanés : %w"), err)
		}
		sort.SliceStable(list, func(i, j int) bool { return list[i].Time.After(list[j].Time) })
		fyne.Do(func() { c.setList(list) })
		return nil
	})
}

func (c *vaulticSnapshotsController) browse() {
	w := c.hooks.Window
	sn, ok := c.Selected()
	if !ok {
		dialog.ShowInformation(vaulticT("Sélection requise"), vaulticT("Sélectionnez un instantané."), w)
		return
	}
	repository := vaulticResolvedRepository(c.hooks.ActiveRepository())
	vaulticOpenExplorer(c.hooks.App, sn, func(title string, operation func(context.Context, global.Options) error) {
		if repository != vaulticResolvedRepository(c.hooks.ActiveRepository()) {
			dialog.ShowInformation(vaulticT("Dépôt modifié"), vaulticT("Actualisez les instantanés du dépôt actif avant de les parcourir."), w)
			return
		}
		c.hooks.Run(title, operation)
	})
}

func (c *vaulticSnapshotsController) measure() {
	w := c.hooks.Window
	sn, ok := c.Selected()
	if !ok {
		return
	}
	if cached, ok := c.metrics[sn.ID]; ok {
		dialog.ShowInformation(vaulticT("Détails de l'instantané"), vaulticFormatSnapshotMetrics(cached), w)
		return
	}
	var metrics vaulticSnapshotMetrics
	c.hooks.RunWithDepot(vaulticT("Analyse de l'instantané"),
		func(ctx context.Context, g global.Options) error {
			var err error
			metrics, err = vaulticMeasureSnapshot(ctx, g, sn.ID)
			return err
		}, func() error {
			c.metrics[sn.ID] = metrics
			c.list.Refresh()
			if current, ok := c.Selected(); ok && current.ID == sn.ID {
				c.details.SetText(vaulticSnapshotDetailText(sn, &metrics))
			}
			dialog.ShowInformation(vaulticT("Détails de l'instantané"), vaulticFormatSnapshotMetrics(metrics), w)
			return nil
		})
}

func (c *vaulticSnapshotsController) compare() {
	w := c.hooks.Window
	target, ok := c.Selected()
	if !ok || len(c.snapshots) < 2 {
		return
	}
	originalRepo := c.hooks.ActiveRepository()
	options, ids, initial := vaulticComparisonChoices(c.snapshots, target)
	compareSelect := widget.NewSelect(options, nil)
	compareSelect.SetSelected(initial)
	helper := vaulticWrappedLabel(vaulticT("Sélectionnez l'instantané de référence (avant). Les différences seront calculées vers l'instantané actuellement sélectionné (après)."))
	content := container.NewVBox(
		helper,
		widget.NewLabel(vaulticT("Instantané sélectionné : ")+target.Time.Local().Format("02/01/2006 15:04")+"  ·  "+target.ShortID),
		widget.NewLabel(vaulticT("Instantané de référence :")),
		compareSelect,
	)
	dialog.NewCustomConfirm(vaulticT("Comparer deux instantanés"), vaulticT("Comparer"), vaulticT("Annuler"), content, func(ok bool) {
		if !ok {
			return
		}
		sourceID := ids[compareSelect.Selected]
		if sourceID == "" || sourceID == target.ID {
			return
		}
		if !vaulticRepositoryContextMatches(originalRepo, c.hooks.ActiveRepository()) {
			dialog.ShowInformation(vaulticT("Dépôt modifié"), vaulticT("Actualisez la liste des instantanés."), w)
			return
		}
		var comparison vaulticSnapshotComparison
		knownSnapshots := append([]vaulticSnapshot(nil), c.snapshots...)
		c.hooks.RunWithDepot(vaulticT("Comparaison des instantanés"),
			func(ctx context.Context, g global.Options) error {
				if !vaulticRepositoryContextMatches(originalRepo, g.Repo) {
					return errors.New(vaulticT("Dépôt modifié"))
				}
				var err error
				comparison, err = vaulticCompareSnapshots(ctx, g, sourceID, target.ID)
				return err
			}, func() error {
				vaulticShowVisualComparison(c.hooks.App, comparison, func(snapshotID, selectedPath string) {
					if !vaulticRepositoryContextMatches(originalRepo, c.hooks.ActiveRepository()) {
						dialog.ShowInformation(vaulticT("Dépôt modifié"), vaulticT("Revenez au dépôt d'origine avant de restaurer cet élément."), w)
						return
					}
					var sourceSnapshot vaulticSnapshot
					found := false
					for _, sn := range knownSnapshots {
						if sn.ID == snapshotID {
							sourceSnapshot, found = sn, true
							break
						}
					}
					if !found {
						dialog.ShowInformation(vaulticT("Instantané introuvable"), vaulticT("Actualisez la liste des instantanés."), w)
						return
					}
					vaulticOpenExplorerAtPath(c.hooks.App, sourceSnapshot, func(title string, operation func(context.Context, global.Options) error) {
						if !vaulticRepositoryContextMatches(originalRepo, c.hooks.ActiveRepository()) {
							dialog.ShowInformation(vaulticT("Dépôt modifié"), vaulticT("Le dépôt a changé. Fermez cet explorateur puis rechargez l'historique."), w)
							return
						}
						c.hooks.Run(title, operation)
					}, selectedPath)
				})
				return nil
			})
	}, w).Show()
}

// Bind a confirmed operation to its original configured repository address.
// This is an address check, not proof of the native restic repository ID.
func vaulticRepositoryContextMatches(expected, actual string) bool {
	expected = vaulticResolvedRepository(expected)
	return expected != "" && expected == vaulticResolvedRepository(actual)
}

func (c *vaulticSnapshotsController) restore() {
	w := c.hooks.Window
	sn, ok := c.Selected()
	if !ok {
		dialog.ShowInformation(vaulticT("Sélection requise"), vaulticT("Sélectionnez d'abord un instantané."), w)
		return
	}
	id := sn.ID
	repository := c.hooks.ActiveRepository()
	if !vaulticSnapshotID.MatchString(id) {
		dialog.ShowError(errors.New(vaulticT("Identifiant d'instantané non valide")), w)
		return
	}
	dialog.NewFolderOpen(func(uri fyne.ListableURI, err error) {
		if err != nil {
			dialog.ShowError(err, w)
			return
		}
		if uri == nil {
			return
		}
		if !vaulticRepositoryContextMatches(repository, c.hooks.ActiveRepository()) {
			dialog.ShowInformation(vaulticT("Dépôt modifié"), vaulticT("Le dépôt a changé. Actualisez les instantanés avant de restaurer."), w)
			return
		}
		dest, err := vaulticRestoreTarget(uri.Path())
		if err != nil {
			dialog.ShowError(err, w)
			return
		}
		dialog.ShowConfirm(vaulticT("Confirmer la restauration"),
			vaulticT("Restaurer l'instantané ")+id[:min(len(id), 12)]+"\n"+vaulticT("Dépôt actif")+" : "+vaulticSafeLocation(repository)+vaulticT(" dans :\n")+dest+vaulticT("\n\nLe dossier doit être vide. Aucun fichier existant ne sera écrasé."),
			func(ok bool) {
				if !ok {
					return
				}
				// Recheck immediately before starting the restoration.
				if !vaulticRepositoryContextMatches(repository, c.hooks.ActiveRepository()) {
					dialog.ShowInformation(vaulticT("Dépôt modifié"), vaulticT("Le dépôt a changé. Actualisez les instantanés avant de restaurer."), w)
					return
				}
				c.hooks.RunWithDepot(vaulticT("Restauration"), func(ctx context.Context, g global.Options) error {
					if !vaulticRepositoryContextMatches(repository, g.Repo) {
						return errors.New(vaulticT("Le dépôt a changé. Actualisez les instantanés avant de restaurer."))
					}
					return vaulticRestoreSnapshot(ctx, g, id, nil, dest)
				}, func() error {
					content := vaulticWrappedLabel(vaulticT("La restauration est terminée. Vérifiez les fichiers dans le dossier suivant :") + "\n" + dest)
					dialog.NewCustomConfirm(vaulticT("Restauration terminée"), vaulticT("Ouvrir le dossier restauré"), vaulticT("Fermer"), content, func(open bool) {
						if open {
							if err := c.hooks.App.OpenURL(vaulticFileURL(dest)); err != nil {
								dialog.ShowError(err, w)
							}
						}
					}, w).Show()
					return nil
				})
			}, w)
	}, w).Show()
}
