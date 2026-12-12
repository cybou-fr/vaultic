package main

import (
	"context"
	"errors"
	"fmt"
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
	scope := vaulticWrappedLabel(fmt.Sprintf(vaulticT("Recherche dans les %d instantanés les plus récents du dépôt. Maximum %d résultats. La recherche peut être annulée."), vaulticVersionSnapshotLimit, vaulticVersionResultLimit))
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
		c.hooks.RunWithDepot(vaulticT("Recherche des versions"), func(ctx context.Context, g global.Options) error {
			if !vaulticRepositoryContextMatches(repository, g.Repo) {
				return errors.New(vaulticT("Dépôt modifié"))
			}
			ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
			defer cancel()
			snapshots, err := vaulticListSnapshots(ctx, g)
			if err != nil {
				return err
			}
			result, err = vaulticFindFileVersions(ctx, snapshots, term, func(ctx context.Context, id, term string, limit int) ([]vaulticSnapshotNode, bool, error) {
				if !vaulticFullSnapshotID.MatchString(id) {
					return nil, false, errors.New(vaulticT("Identifiant d'instantané invalide"))
				}
				return vaulticSearchSnapshot(ctx, g, id, term, limit)
			})
			return err
		}, func() error {
			c.showFileVersions(repository, result, binding)
			return nil
		})
	}, w).Show()
}

func (c *vaulticSnapshotsController) showFileVersions(repository string, result vaulticVersionSearchResult, binding vaulticSampleBinding) {
	w := c.hooks.App.NewWindow(vaulticT("Versions de fichiers"))
	scope := fmt.Sprintf(vaulticT("%d instantané(s) parcouru(s) sur %d · %d résultat(s)"), result.Scanned, result.Total, len(result.Versions))
	if result.Limited {
		scope += "\n" + vaulticT("Recherche partielle : certaines versions peuvent manquer.")
	}
	if len(result.Versions) == 0 {
		scope += "\n" + vaulticT("Aucun fichier trouvé dans les instantanés parcourus.")
	}
	selected := -1
	details := vaulticWrappedLabel("")
	open := widget.NewButton(vaulticT("Ouvrir cette version"), nil)
	open.Importance = widget.HighImportance
	open.Disable()
	verify := widget.NewButton(vaulticT("Tester la restauration de ce fichier…"), nil)
	verify.Disable()
	list := widget.NewList(func() int { return len(result.Versions) }, vaulticListLabel, func(id widget.ListItemID, obj fyne.CanvasObject) {
		if id < 0 || id >= len(result.Versions) {
			return
		}
		v := result.Versions[id]
		obj.(*widget.Label).SetText(vaulticFormatMoment(v.Snapshot.Time, time.Local) + " · " + v.Node.Path)
	})
	list.OnSelected = func(id widget.ListItemID) {
		if id < 0 || id >= len(result.Versions) {
			return
		}
		selected = id
		v := result.Versions[id]
		info := v.Node.Path + "\n" + v.Snapshot.Hostname + " · " + v.Snapshot.ID
		if v.Node.Size != nil {
			info += " · " + vaulticBytes(*v.Node.Size)
		}
		details.SetText(info)
		open.Enable()
		vaulticSetButtonEnabled(verify, binding.valid() && c.hooks.History != nil && v.Node.Size != nil && *v.Node.Size <= vaulticSampleMaxBytes)
	}
	list.OnUnselected = func(widget.ListItemID) {
		selected = -1
		details.SetText("")
		open.Disable()
		verify.Disable()
	}
	open.OnTapped = func() {
		if selected < 0 || selected >= len(result.Versions) {
			return
		}
		if !vaulticRepositoryContextMatches(repository, c.hooks.ActiveRepository()) {
			dialog.ShowInformation(vaulticT("Dépôt modifié"), vaulticT("Actualisez la liste des instantanés."), w)
			return
		}
		if binding.valid() && c.sampleBinding(repository) != binding {
			dialog.ShowInformation(vaulticT("Dépôt modifié"), vaulticT("Actualisez la liste des instantanés."), w)
			return
		}
		v := result.Versions[selected]
		vaulticOpenExplorerAtPath(c.hooks.App, v.Snapshot, func(title string, operation func(context.Context, global.Options) error) {
			if !vaulticRepositoryContextMatches(repository, c.hooks.ActiveRepository()) ||
				(binding.valid() && c.sampleBinding(repository) != binding) {
				dialog.ShowInformation(vaulticT("Dépôt modifié"), vaulticT("Actualisez la liste des instantanés."), w)
				return
			}
			c.hooks.Run(title, func(ctx context.Context, g global.Options) error {
				if !vaulticRepositoryContextMatches(repository, g.Repo) {
					return errors.New(vaulticT("Dépôt modifié"))
				}
				return operation(ctx, g)
			})
		}, v.Node.Path)
	}
	verify.OnTapped = func() {
		if selected >= 0 && selected < len(result.Versions) {
			c.confirmSampleRestore(w, repository, binding, result.Versions[selected])
		}
	}
	w.SetContent(container.NewBorder(container.NewVBox(vaulticWrappedLabel(vaulticSafeLocation(repository)), vaulticWrappedLabel(scope)), container.NewVBox(details, open, verify), nil, nil, list))
	vaulticShowWindow(w, fyne.NewSize(850, 600), fyne.NewSize(520, 400))
}
