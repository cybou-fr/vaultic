package main

import (
	"context"
	"errors"
	"fmt"
	"path"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/restic/restic/internal/global"
)

func (c *vaulticSnapshotsController) findFileVersions() {
	repository := c.hooks.ActiveRepository()
	binding := c.sampleBinding(repository)
	if !binding.valid() || c.SnapshotBrowser == nil || c.closeStudio != nil {
		return
	}
	c.showFileVersions(repository, vaulticVersionSearchResult{}, binding, nil, "")
}

func (c *vaulticSnapshotsController) versionRepositoryMatches(repository string, binding vaulticSampleBinding) bool {
	return binding.valid() && vaulticRepositoryContextMatches(repository, c.hooks.ActiveRepository()) &&
		c.sampleBinding(repository) == binding
}

func vaulticBindVersionRead(g *global.Options, repository string, binding vaulticSampleBinding) error {
	if !vaulticRepositoryContextMatches(repository, g.Repo) {
		return errors.New(vaulticT("Dépôt modifié"))
	}
	previous := g.ValidateRepositoryID
	g.ValidateRepositoryID = func(actual string) error {
		if previous != nil {
			if err := previous(actual); err != nil {
				return err
			}
		}
		return vaulticRequireResticID(binding.ResticID, actual)
	}
	return nil
}

func vaulticReadVersionPage(ctx context.Context, g global.Options, ordered []vaulticSnapshot, start int, term string) (vaulticVersionSearchResult, error) {
	return vaulticFindFileVersions(ctx, ordered, start, term, func(ctx context.Context, id, term string, limit int) ([]vaulticSnapshotNode, bool, error) {
		if !vaulticFullSnapshotID.MatchString(id) {
			return nil, false, errors.New(vaulticT("Identifiant d'instantané invalide"))
		}
		return vaulticSearchSnapshot(ctx, g, id, term, limit)
	})
}

func vaulticVersionText(v vaulticFileVersion) (title, subtitle, info string) {
	when := vaulticFormatMoment(v.Snapshot.Time, time.Local)
	host := v.Snapshot.Hostname
	if host == "" {
		host = vaulticT("Machine non renseignée")
	}
	title = path.Base(v.Node.Path) + " · " + when
	subtitle = shortID(v.Snapshot.ID) + " · " + host + " · " + v.Node.Path
	info = v.Node.Path + "\n" + when + " · " + host
	if v.Node.Size != nil {
		info += " · " + vaulticBytes(*v.Node.Size)
	}
	return title, subtitle, info + "\n" + vaulticT("Instantané") + " : " + v.Snapshot.ID
}

// A direct restore targets exactly one regular file, never a directory or
// a snapshot prefix. The engine independently validates the selected path.
func vaulticCanRestoreVersion(v vaulticFileVersion) bool {
	return vaulticFullSnapshotID.MatchString(v.Snapshot.ID) && v.Node.Type == "file" &&
		v.Node.Path != "/" && vaulticValidateSnapshotPath(v.Node.Path) == nil
}

func (c *vaulticSnapshotsController) showFileVersions(repository string, result vaulticVersionSearchResult, binding vaulticSampleBinding, ordered []vaulticSnapshot, term string) {
	w := c.hooks.Window
	scope := vaulticWrappedLabel("")
	query := widget.NewEntry()
	query.SetPlaceHolder(vaulticT("Nom ou chemin du fichier"))
	search := widget.NewButton(vaulticT("Rechercher"), nil)
	search.Importance = widget.HighImportance
	back := widget.NewButton(vaulticT("Voir les instantanés"), nil)
	externalBusy := false
	searched := term != ""
	searchIncomplete := false
	previous := widget.NewButton(vaulticT("Plus récents"), nil)
	next := widget.NewButton(vaulticT("Plus anciens"), nil)
	var earlierPages []int
	pending := false
	restoring := false
	closed := false
	cancel := widget.NewButton(vaulticT("Annuler"), func() {
		if pending && !closed && c.hooks.CancelVersionPage != nil {
			c.hooks.CancelVersionPage()
		}
	})
	cancel.Hide()

	selected := -1
	grouped := vaulticGroupFileVersions(result.Versions)
	var versionIndices []int
	groupDetails := vaulticWrappedLabel("")
	groupDetails.Wrapping = fyne.TextWrapBreak
	groupDetails.Selectable = true
	versionHint := vaulticMutedLabel(vaulticT("Choisissez une version à restaurer."))
	fileHint := vaulticMutedLabel(vaulticT("Sélectionnez un fichier pour afficher ses versions."))
	var filesPanel, versionsPanel, actionsPanel fyne.CanvasObject
	details := vaulticWrappedLabel("")
	details.Wrapping = fyne.TextWrapBreak
	details.Selectable = true
	selection := container.NewVScroll(details)
	selection.SetMinSize(fyne.NewSize(0, 120))
	selection.Hide()
	restore := widget.NewButton(vaulticT("Restaurer cette version…"), nil)
	restore.Importance = widget.HighImportance
	restore.Disable()
	open := widget.NewButton(vaulticT("Ouvrir cette version"), nil)
	open.Disable()
	verify := widget.NewButton(vaulticT("Tester la restauration de ce fichier…"), nil)
	verify.Disable()
	list := widget.NewList(func() int { return len(versionIndices) }, vaulticTimelineTemplate, func(id widget.ListItemID, obj fyne.CanvasObject) {
		if id < 0 || id >= len(versionIndices) {
			return
		}
		v := result.Versions[versionIndices[id]]
		title := vaulticFormatMoment(v.Snapshot.Time, time.Local)
		subtitle := shortID(v.Snapshot.ID)
		if v.Node.Size != nil {
			subtitle += " · " + vaulticBytes(*v.Node.Size)
		}
		vaulticSetTimelineLabels(obj, title, subtitle)
	})
	groupHost := func(group vaulticFileVersionGroup) string {
		if group.Host != "" {
			return group.Host
		}
		// Unknown machines are grouped per snapshot, so distinguish them
		// even before the user opens a particular version.
		return vaulticT("Machine non renseignée") + " · " + shortID(result.Versions[group.Indices[0]].Snapshot.ID)
	}
	files := widget.NewList(func() int { return len(grouped) }, vaulticTimelineTemplate, func(id widget.ListItemID, obj fyne.CanvasObject) {
		if id < 0 || id >= len(grouped) {
			return
		}
		group := grouped[id]
		vaulticSetTimelineLabels(obj, path.Base(group.Path), groupHost(group)+" · "+group.Path+" · "+fmt.Sprintf(vaulticT("%d version(s)"), len(group.Indices)))
	})
	var refresh func()
	clearVersion := func() {
		list.UnselectAll()
		selected = -1
		details.SetText("")
		selection.Hide()
		restore.Disable()
		open.Disable()
		verify.Disable()
	}
	clearGroup := func() {
		clearVersion()
		versionIndices = nil
		groupDetails.SetText("")
		list.Refresh()
	}
	files.OnSelected = func(id widget.ListItemID) {
		clearVersion()
		if id >= 0 && id < len(grouped) {
			group := grouped[id]
			versionIndices = group.Indices
			groupDetails.SetText(group.Path + "\n" + groupHost(group))
		} else {
			versionIndices = nil
			groupDetails.SetText("")
		}
		list.Refresh()
		list.ScrollToTop()
		if refresh != nil {
			refresh()
		}
	}
	files.OnUnselected = func(widget.ListItemID) {
		clearGroup()
		if refresh != nil {
			refresh()
		}
	}
	list.OnSelected = func(id widget.ListItemID) {
		if id < 0 || id >= len(versionIndices) {
			return
		}
		selected = versionIndices[id]
		v := result.Versions[selected]
		_, _, info := vaulticVersionText(v)
		details.SetText(info)
		selection.Show()
		selection.ScrollToTop()
		if refresh != nil {
			refresh()
		}
	}
	list.OnUnselected = func(widget.ListItemID) {
		selected = -1
		details.SetText("")
		selection.Hide()
		restore.Disable()
		open.Disable()
		verify.Disable()
		if refresh != nil {
			refresh()
		}
	}
	open.OnTapped = func() {
		if closed || selected < 0 || selected >= len(result.Versions) {
			return
		}
		if pending || externalBusy || strings.TrimSpace(query.Text) != term || !c.versionRepositoryMatches(repository, binding) {
			dialog.ShowInformation(vaulticT("Dépôt modifié"), vaulticT("Actualisez la liste des instantanés."), w)
			return
		}
		v := result.Versions[selected]
		vaulticOpenExplorerAtPath(c.hooks.App, v.Snapshot, func(title string, operation func(context.Context, global.Options) error) {
			if !c.versionRepositoryMatches(repository, binding) {
				dialog.ShowInformation(vaulticT("Dépôt modifié"), vaulticT("Actualisez la liste des instantanés."), w)
				return
			}
			c.hooks.Run(title, func(ctx context.Context, g global.Options) error {
				if err := vaulticBindVersionRead(&g, repository, binding); err != nil {
					return err
				}
				return operation(ctx, g)
			})
		}, v.Node.Path)
	}
	verify.OnTapped = func() {
		if !closed && !pending && !externalBusy && strings.TrimSpace(query.Text) == term && selected >= 0 && selected < len(result.Versions) {
			c.confirmSampleRestore(w, repository, binding, result.Versions[selected])
		}
	}
	refresh = func() {
		if closed {
			return
		}
		from := 0
		if result.Scanned > 0 {
			from = result.Start + 1
		}
		end := result.Start + result.Scanned
		message := fmt.Sprintf(vaulticT("Instantanés %d–%d sur %d · Résultats : %d"), from, end, result.Total, len(result.Versions))
		if !searched {
			message = vaulticT("Saisissez un nom ou un chemin pour retrouver un fichier sauvegardé.") + "\n" +
				fmt.Sprintf(vaulticT("Recherche par lots de %d instantanés, du plus récent au plus ancien. Jusqu’à %d résultats par lot."), vaulticVersionSnapshotLimit, vaulticVersionResultLimit)
		} else if result.Truncated {
			message += "\n" + vaulticT("Certains résultats de ce lot sont masqués. Précisez le nom ou le chemin.")
		} else if len(result.Versions) == 0 {
			message += "\n" + vaulticT("Aucun fichier trouvé dans les instantanés parcourus.")
		}
		if searched {
			message = fmt.Sprintf(vaulticT("Recherche : %s"), term) + "\n" + message + "\n" +
				fmt.Sprintf(vaulticT("%d fichier(s) · %d version(s) dans ce lot"), len(grouped), len(result.Versions))
		}
		if searched && strings.TrimSpace(query.Text) != term {
			message += "\n" + vaulticT("La recherche a changé. Lancez une nouvelle recherche pour utiliser les résultats.")
		}
		if searchIncomplete {
			if searched {
				message += "\n" + vaulticT("La recherche n'a pas abouti. Les résultats précédents sont conservés.")
			} else {
				message += "\n" + vaulticT("La recherche n'a pas abouti. Réessayez.")
			}
		}
		if restoring {
			message = vaulticT("Restauration en cours…")
		} else if pending {
			message = vaulticT("Recherche des versions") + "…"
		}
		if scope.Text != message {
			scope.SetText(message)
		}
		idle := !pending && !externalBusy
		current := searched && strings.TrimSpace(query.Text) == term && c.versionRepositoryMatches(repository, binding)
		vaulticSetButtonEnabled(search, idle && strings.TrimSpace(query.Text) != "" && c.hooks.RunVersionPage != nil)
		vaulticSetButtonEnabled(back, idle)
		if idle && query.Disabled() {
			query.Enable()
		} else if !idle && !query.Disabled() {
			query.Disable()
		}
		canPage := searched && (result.Start > 0 || end < result.Total)
		if previous.Visible() != canPage {
			if canPage {
				previous.Show()
				next.Show()
			} else {
				previous.Hide()
				next.Hide()
			}
		}
		vaulticSetButtonEnabled(next, idle && current && end < result.Total)
		vaulticSetButtonEnabled(previous, idle && current && len(earlierPages) != 0)
		if pending {
			cancel.Show()
		} else {
			cancel.Hide()
		}
		hasSelection := idle && current && selected >= 0 && selected < len(result.Versions)
		vaulticSetButtonEnabled(restore, hasSelection && c.hooks.RunVersionRestore != nil && vaulticCanRestoreVersion(result.Versions[selected]))
		vaulticSetButtonEnabled(open, hasSelection)
		vaulticSetButtonEnabled(verify, hasSelection && c.hooks.History != nil &&
			vaulticCanRestoreVersion(result.Versions[selected]) &&
			result.Versions[selected].Node.Size != nil && *result.Versions[selected].Node.Size <= vaulticSampleMaxBytes)
		// Avoid empty lists and dead actions before the user has searched or
		// chosen a file. Show the complete selected path above the versions.
		if filesPanel != nil && versionsPanel != nil && actionsPanel != nil {
			layoutChanged := false
			setVisible := func(obj fyne.CanvasObject, visible bool) {
				if obj.Visible() == visible {
					return
				}
				if visible {
					obj.Show()
				} else {
					obj.Hide()
				}
				layoutChanged = true
			}
			setVisible(filesPanel, searched && len(grouped) > 0)
			setVisible(versionsPanel, len(versionIndices) > 0)
			setVisible(actionsPanel, len(versionIndices) > 0)
			setVisible(fileHint, len(versionIndices) == 0)
			setVisible(versionHint, selected < 0)
			c.RecoveryStudio.Refresh()
			if layoutChanged && c.RestorePage != nil {
				c.RestorePage.Refresh()
			}
		}
	}
	restore.OnTapped = func() {
		if closed || pending || externalBusy || strings.TrimSpace(query.Text) != term || selected < 0 || selected >= len(result.Versions) || c.hooks.RunVersionRestore == nil {
			return
		}
		version := result.Versions[selected]
		ready := func() bool {
			return !closed && !pending && !externalBusy && strings.TrimSpace(query.Text) == term && selected >= 0 && selected < len(result.Versions) &&
				result.Versions[selected].Snapshot.ID == version.Snapshot.ID &&
				result.Versions[selected].Node.Path == version.Node.Path &&
				c.versionRepositoryMatches(repository, binding)
		}
		if !vaulticCanRestoreVersion(version) || !ready() {
			dialog.ShowInformation(vaulticT("Dépôt modifié"), vaulticT("Actualisez la liste des instantanés."), w)
			return
		}
		dialog.NewFolderOpen(func(uri fyne.ListableURI, err error) {
			if closed {
				return
			}
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			if uri == nil {
				return
			}
			if !ready() {
				dialog.ShowInformation(vaulticT("Configuration modifiée"), vaulticT("Actualisez la liste des instantanés."), w)
				return
			}
			destination, err := vaulticRestoreTarget(uri.Path())
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			_, _, info := vaulticVersionText(version)
			summary := fmt.Sprintf(vaulticT("%d élément(s) vers :\n%s\n\nLe dossier doit être vide. Les fichiers existants ne seront pas écrasés.\n\n%s"),
				1, destination, vaulticSafeLocation(repository)+"\n"+info)
			body := container.NewVScroll(vaulticWrappedLabel(summary))
			body.SetMinSize(fyne.NewSize(320, 155))
			dialog.NewCustomConfirm(vaulticT("Confirmer la restauration"), vaulticT("Restaurer"), vaulticT("Annuler"), body, func(ok bool) {
				if !ok || closed {
					return
				}
				if !ready() {
					dialog.ShowInformation(vaulticT("Configuration modifiée"), vaulticT("Actualisez la liste des instantanés."), w)
					return
				}
				pending, restoring = true, true
				refresh()
				c.hooks.RunVersionRestore(w, func(ctx context.Context, g global.Options) error {
					if err := vaulticBindVersionRead(&g, repository, binding); err != nil {
						return err
					}
					return vaulticRestoreSelected(ctx, g, version.Snapshot.ID, []vaulticSnapshotNode{version.Node}, destination)
				}, func() error {
					if closed {
						return nil
					}
					content := vaulticWrappedLabel(vaulticT("La restauration est terminée. Vérifiez les fichiers dans le dossier suivant :") + "\n" + destination)
					dialog.NewCustomConfirm(vaulticT("Restauration terminée"), vaulticT("Ouvrir le dossier restauré"), vaulticT("Fermer"), content, func(open bool) {
						if open {
							if err := c.hooks.App.OpenURL(vaulticFileURL(destination)); err != nil && !closed {
								dialog.ShowError(err, w)
							}
						}
					}, w).Show()
					return nil
				}, func() {
					pending, restoring = false, false
					if !closed {
						refresh()
					}
				})
			}, w).Show()
		}, w).Show()
	}
	resetResults := func(loaded vaulticVersionSearchResult) {
		files.UnselectAll()
		clearGroup()
		result = loaded
		grouped = vaulticGroupFileVersions(result.Versions)
		files.Refresh()
		files.ScrollToTop()
		list.Refresh()
		list.ScrollToTop()
		if len(grouped) == 1 {
			files.Select(0) // select the file group, never a version automatically
		}
	}
	search.OnTapped = func() {
		newTerm := strings.TrimSpace(query.Text)
		if closed || pending || externalBusy || newTerm == "" || c.hooks.RunVersionPage == nil {
			return
		}
		if !c.versionRepositoryMatches(repository, binding) {
			dialog.ShowInformation(vaulticT("Dépôt modifié"), vaulticT("Actualisez la liste des instantanés."), w)
			return
		}
		pending, searchIncomplete = true, false
		completed := false
		refresh()
		var loaded vaulticVersionSearchResult
		var newOrder []vaulticSnapshot
		c.hooks.RunVersionPage(w, func(ctx context.Context, g global.Options) error {
			if err := vaulticBindVersionRead(&g, repository, binding); err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
			defer cancel()
			snapshots, err := vaulticListSnapshots(ctx, g)
			if err != nil {
				return err
			}
			newOrder = vaulticOrderVersionSnapshots(snapshots)
			loaded, err = vaulticReadVersionPage(ctx, g, newOrder, 0, newTerm)
			return err
		}, func() error {
			if closed {
				return nil
			}
			if !c.versionRepositoryMatches(repository, binding) {
				return errors.New(vaulticT("Dépôt modifié"))
			}
			term, ordered, earlierPages, searched = newTerm, newOrder, nil, true
			resetResults(loaded)
			completed = true
			return nil
		}, func() {
			pending = false
			searchIncomplete = !completed
			if !closed {
				refresh()
			}
		})
	}
	query.OnChanged = func(string) { refresh() }
	query.OnSubmitted = func(string) { search.OnTapped() }
	load := func(older bool) {
		if closed || pending || externalBusy || strings.TrimSpace(query.Text) != term || !searched || c.hooks.RunVersionPage == nil {
			return
		}
		if !c.versionRepositoryMatches(repository, binding) {
			dialog.ShowInformation(vaulticT("Dépôt modifié"), vaulticT("Actualisez la liste des instantanés."), w)
			return
		}
		start := result.Start + result.Scanned
		if !older {
			if len(earlierPages) == 0 {
				return
			}
			start = earlierPages[len(earlierPages)-1]
		} else if start >= result.Total {
			return
		}
		pending, searchIncomplete = true, false
		completed := false
		refresh()
		var loaded vaulticVersionSearchResult
		c.hooks.RunVersionPage(w, func(ctx context.Context, g global.Options) error {
			if err := vaulticBindVersionRead(&g, repository, binding); err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
			defer cancel()
			var err error
			loaded, err = vaulticReadVersionPage(ctx, g, ordered, start, term)
			return err
		}, func() error {
			if closed {
				return nil
			}
			if !c.versionRepositoryMatches(repository, binding) {
				return errors.New(vaulticT("Dépôt modifié"))
			}
			list.UnselectAll()
			if older {
				earlierPages = append(earlierPages, result.Start)
			} else {
				earlierPages = earlierPages[:len(earlierPages)-1]
			}
			resetResults(loaded)
			completed = true
			return nil
		}, func() {
			pending = false
			searchIncomplete = !completed
			if !closed {
				refresh()
			}
		})
	}
	previous.OnTapped = func() { load(false) }
	next.OnTapped = func() { load(true) }
	leave := func() {
		closed = true
		c.closeStudio, c.refreshStudio = nil, nil
		c.RecoveryStudio.Hide()
		c.RecoveryStudio.Objects = nil
		c.RecoveryStudio.Refresh()
		c.SnapshotBrowser.Show()
		if c.RestorePage != nil {
			c.RestorePage.ScrollToTop()
			c.RestorePage.Refresh()
		}
	}
	c.closeStudio = leave
	c.refreshStudio = func(busy bool) {
		externalBusy = busy
		if !c.versionRepositoryMatches(repository, binding) {
			leave()
			return
		}
		refresh()
	}
	back.OnTapped = func() {
		if !pending && !externalBusy {
			leave()
		}
	}
	header := container.NewVBox(vaulticHeading(vaulticT("Retrouver un fichier"), 19),
		container.NewBorder(nil, nil, nil, search, query),
		scope, vaulticActions(previous, next, cancel, back))
	// Keep the same list widgets at every width, including selected rows
	// and scroll positions. The action area is always below both lists.
	filesPanel = vaulticSurface(container.NewBorder(
		container.NewVBox(vaulticHeading(vaulticT("Fichiers trouvés"), 16), fileHint), nil, nil, nil, vaulticListViewport(files)))
	versionsPanel = vaulticSurface(container.NewBorder(
		container.NewVBox(vaulticHeading(vaulticT("Versions de fichiers"), 16), groupDetails), nil, nil, nil, vaulticListViewport(list)))
	actionsPanel = vaulticSurface(container.NewVBox(versionHint, selection, vaulticActions(restore, open, verify)))
	panes := container.New(vaulticRecoveryPaneLayout{}, filesPanel, versionsPanel)
	c.RecoveryStudio.Objects = []fyne.CanvasObject{vaulticSurface(header), panes, actionsPanel}
	query.SetText(term)
	if len(grouped) == 1 {
		files.Select(0)
	}
	c.SnapshotBrowser.Hide()
	c.RecoveryStudio.Show()
	refresh()
	if c.RestorePage != nil {
		c.RestorePage.ScrollToTop()
		c.RestorePage.Refresh()
	}
	w.Canvas().Focus(query)
}
