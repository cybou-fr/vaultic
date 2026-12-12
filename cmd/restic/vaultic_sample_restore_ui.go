package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"

	"github.com/restic/restic/internal/global"
)

type vaulticSampleBinding struct {
	DepotID, ResticID string
}

func (b vaulticSampleBinding) valid() bool {
	return vaulticValidIdentity(b.DepotID) && vaulticValidResticID(b.ResticID)
}

func (c *vaulticSnapshotsController) sampleBinding(repository string) vaulticSampleBinding {
	if c.hooks.DepotID == nil || c.hooks.ResticID == nil {
		return vaulticSampleBinding{}
	}
	return vaulticSampleBinding{c.hooks.DepotID(repository), c.hooks.ResticID(repository)}
}

func (c *vaulticSnapshotsController) confirmSampleRestore(w fyne.Window, repository string, binding vaulticSampleBinding, v vaulticFileVersion) {
	valid := func() bool {
		return binding.valid() && vaulticRepositoryContextMatches(repository, c.hooks.ActiveRepository()) &&
			c.sampleBinding(repository) == binding
	}
	if !valid() || c.hooks.History == nil {
		dialog.ShowInformation(vaulticT("Dépôt modifié"), vaulticT("Actualisez la liste des instantanés."), w)
		return
	}
	if v.Node.Type != "file" || v.Node.Size == nil || *v.Node.Size > vaulticSampleMaxBytes || !vaulticFullSnapshotID.MatchString(v.Snapshot.ID) {
		dialog.ShowInformation(vaulticT("Test de restauration"), vaulticT("Le fichier de test doit être ordinaire et ne pas dépasser 64 Mio."), w)
		return
	}
	text := vaulticT("Un seul fichier sera restauré dans un dossier temporaire, vérifié puis supprimé. En cas d'interruption brutale, une copie temporaire peut subsister. Aucun fichier source ne sera modifié.") +
		"\n\n" + vaulticSafeLocation(repository) + "\n" + v.Snapshot.ID + "\n" + v.Node.Path
	dialog.NewCustomConfirm(vaulticT("Test de restauration"), vaulticT("Tester la restauration de ce fichier…"), vaulticT("Annuler"), vaulticWrappedLabel(text), func(ok bool) {
		if !ok {
			return
		}
		if !valid() {
			dialog.ShowInformation(vaulticT("Dépôt modifié"), vaulticT("Actualisez la liste des instantanés."), w)
			return
		}
		history := c.hooks.History
		c.hooks.RunWithDepot(vaulticT("Test de restauration"), func(ctx context.Context, g global.Options) error {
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
			id, err := vaulticNewIdentity()
			if err != nil {
				return err
			}
			started := time.Now()
			record := vaulticRunRecord{
				ID: id, DepotID: binding.DepotID, ResticID: binding.ResticID,
				Repository: vaulticSafeLocation(repository), SnapshotID: v.Snapshot.ID,
				Trigger: vaulticTriggerVerification, Status: vaulticStatusRunning, Started: started,
			}
			if err := history.checkpoint(record); err != nil {
				return err
			}
			var size uint64
			testCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
			defer cancel()
			err = vaulticWithSampleDirectory(testCtx, os.TempDir(), func(dir string) error {
				return vaulticRestoreSnapshotChecked(testCtx, g, v.Snapshot.ID, []vaulticSnapshotNode{v.Node}, dir, &size)
			})
			if err == nil {
				err = testCtx.Err()
			}
			record.Ended = time.Now()
			record.DurationMs = record.Ended.Sub(started).Milliseconds()
			switch {
			case err == nil:
				record.Status, record.Files, record.Bytes = vaulticStatusSuccess, 1, size
				record.Summary = vaulticT("Seul le fichier testé a été vérifié ; ce résultat ne garantit pas la restauration complète.")
			case errors.Is(err, context.Canceled):
				record.Status = vaulticStatusCancelled
			default:
				record.Status = vaulticStatusFailure
				record.Summary = vaulticT("Le test de restauration n'a pas abouti. Consultez le journal technique.")
			}
			// Persist only the scope and outcome, never the selected path or raw error.
			if persistErr := history.checkpoint(record); persistErr != nil {
				return fmt.Errorf(vaulticT("Impossible d'enregistrer le résultat du test : %w"), persistErr)
			}
			return err
		}, func() error {
			dialog.ShowInformation(vaulticT("Test de restauration"), vaulticT("Seul le fichier testé a été vérifié ; ce résultat ne garantit pas la restauration complète."), c.hooks.Window)
			return nil
		})
	}, w).Show()
}
