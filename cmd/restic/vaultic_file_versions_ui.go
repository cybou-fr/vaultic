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
	w := c.hooks.Window
	repository := c.hooks.ActiveRepository()
	if repository == "" {
		return
	}
	binding := c.sampleBinding(repository)
	query := widget.NewEntry()
	query.SetPlaceHolder(vaulticT("Nom ou chemin du fichier"))
	scope := vaulticWrappedLabel(fmt.Sprintf(vaulticT("Recherche par lots de %d instantanés, du plus récent au plus ancien. Jusqu’à %d résultats par lot."), vaulticVersionSnapshotLimit, vaulticVersionResultLimit))
	content := container.NewVBox(vaulticWrappedLabel(vaulticSafeLocation(repository)), scope, query)
	dialog.NewCustomConfirm(vaulticT("Retrouver un fichier"), vaulticT("Rechercher"), vaulticT("Annuler"), content, func(ok bool) {
		if !ok || strings.TrimSpace(query.Text) == "" {
			return
		}
		if !vaulticRepositoryContextMatches(repository, c.hooks.ActiveRepository()) {
			dialog.ShowInformation(vaulticT("Dépôt modifié"), vaulticT("Actualisez la liste des instantanés."), w)
			return
		}
		term := strings.TrimSpace(query.Text)
		var result vaulticVersionSearchResult
		var ordered []vaulticSnapshot
		c.hooks.RunWithDepot(vaulticT("Recherche des versions"), func(ctx context.Context, g global.Options) error {
			if err := vaulticBindVersionRead(&g, repository, binding); err != nil {
				return err
			}
			ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
			defer cancel()
			snapshots, err := vaulticListSnapshots(ctx, g)
			if err != nil {
				return err
			}
			ordered = vaulticOrderVersionSnapshots(snapshots)
			result, err = vaulticReadVersionPage(ctx, g, ordered, 0, term)
			return err
		}, func() error {
			if !c.versionRepositoryMatches(repository, binding) {
				return errors.New(vaulticT("Dépôt modifié"))
			}
			c.showFileVersions(repository, result, binding, ordered, term)
			return nil
		})
	}, w).Show()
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

func (c *vaulticSnapshotsController) showFileVersions(repository string, result vaulticVersionSearchResult, binding vaulticSampleBinding, ordered []vaulticSnapshot, term string) {
	w := c.hooks.App.NewWindow(vaulticT("Versions de fichiers"))
	scope := vaulticWrappedLabel("")
	previous := widget.NewButton(vaulticT("Plus récents"), nil)
	next := widget.NewButton(vaulticT("Plus anciens"), nil)
	cancel := widget.NewButton(vaulticT("Annuler"), c.hooks.CancelVersionPage)
	cancel.Hide()
	var earlierPages []int
	pending := false
	closed := false

	selected := -1
	details := vaulticWrappedLabel("")
	details.Selectable = true
	selection := container.NewVScroll(details)
	selection.SetMinSize(fyne.NewSize(0, 120))
	selection.Hide()
	open := widget.NewButton(vaulticT("Ouvrir cette version"), nil)
	open.Importance = widget.HighImportance
	open.Disable()
	verify := widget.NewButton(vaulticT("Tester la restauration de ce fichier…"), nil)
	verify.Disable()
	list := widget.NewList(func() int { return len(result.Versions) }, vaulticTimelineTemplate, func(id widget.ListItemID, obj fyne.CanvasObject) {
		if id < 0 || id >= len(result.Versions) {
			return
		}
		title, subtitle, _ := vaulticVersionText(result.Versions[id])
		vaulticSetTimelineLabels(obj, title, subtitle)
	})
	list.OnSelected = func(id widget.ListItemID) {
		if id < 0 || id >= len(result.Versions) {
			return
		}
		selected = id
		v := result.Versions[id]
		_, _, info := vaulticVersionText(v)
		details.SetText(info)
		selection.Show()
		selection.ScrollToTop()
		vaulticSetButtonEnabled(open, !pending)
		vaulticSetButtonEnabled(verify, !pending && binding.valid() && c.hooks.History != nil && v.Node.Size != nil && *v.Node.Size <= vaulticSampleMaxBytes)
	}
	list.OnUnselected = func(widget.ListItemID) {
		selected = -1
		details.SetText("")
		selection.Hide()
		open.Disable()
		verify.Disable()
	}
	open.OnTapped = func() {
		if selected < 0 || selected >= len(result.Versions) {
			return
		}
		if pending || !c.versionRepositoryMatches(repository, binding) {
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
		if !pending && selected >= 0 && selected < len(result.Versions) {
			c.confirmSampleRestore(w, repository, binding, result.Versions[selected])
		}
	}
	refresh := func() {
		from := 0
		if result.Scanned > 0 {
			from = result.Start + 1
		}
		end := result.Start + result.Scanned
		message := fmt.Sprintf(vaulticT("Instantanés %d–%d sur %d · Résultats : %d"), from, end, result.Total, len(result.Versions))
		if result.Truncated {
			message += "\n" + vaulticT("Certains résultats de ce lot sont masqués. Précisez le nom ou le chemin.")
		} else if len(result.Versions) == 0 {
			message += "\n" + vaulticT("Aucun fichier trouvé dans les instantanés parcourus.")
		}
		if pending {
			message = vaulticT("Recherche des versions") + "…"
		}
		scope.SetText(message)
		vaulticSetButtonEnabled(next, !pending && end < result.Total)
		vaulticSetButtonEnabled(previous, !pending && len(earlierPages) != 0)
		if pending {
			cancel.Show()
		} else {
			cancel.Hide()
		}
		vaulticSetButtonEnabled(open, !pending && selected >= 0)
		vaulticSetButtonEnabled(verify, !pending && selected >= 0 && c.hooks.History != nil &&
			result.Versions[selected].Node.Size != nil && *result.Versions[selected].Node.Size <= vaulticSampleMaxBytes)
	}
	load := func(older bool) {
		if pending || c.hooks.RunVersionPage == nil {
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
		pending = true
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
			result = loaded
			list.Refresh()
			list.ScrollToTop()
			return nil
		}, func() {
			pending = false
			if !closed {
				refresh()
			}
		})
	}
	previous.OnTapped = func() { load(false) }
	next.OnTapped = func() { load(true) }
	w.SetOnClosed(func() {
		closed = true
		if pending && c.hooks.CancelVersionPage != nil {
			c.hooks.CancelVersionPage()
		}
	})
	refresh()
	header := container.NewVBox(vaulticWrappedLabel(vaulticSafeLocation(repository)), scope,
		vaulticActions(previous, next, cancel))
	w.SetContent(container.NewBorder(header, container.NewVBox(selection, vaulticActions(open, verify)), nil, nil, list))
	vaulticShowWindow(w, fyne.NewSize(850, 600), fyne.NewSize(520, 400))
}
