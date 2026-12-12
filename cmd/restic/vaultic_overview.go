package main

import "time"

type vaulticOverviewAction int

const (
	vaulticOverviewSetup vaulticOverviewAction = iota
	vaulticOverviewSources
	vaulticOverviewPassword
	vaulticOverviewRun
)

// vaulticNextOverviewAction is intentionally independent of Fyne and the engine.
func vaulticNextOverviewAction(hasRepository, hasSources, hasPassword bool) vaulticOverviewAction {
	switch {
	case !hasRepository:
		return vaulticOverviewSetup
	case !hasSources:
		return vaulticOverviewSources
	case !hasPassword:
		return vaulticOverviewPassword
	default:
		return vaulticOverviewRun
	}
}

func (action vaulticOverviewAction) presentation() (label, hint string) {
	switch action {
	case vaulticOverviewSetup:
		return vaulticT("Configurer le dépôt"), vaulticT("Choisissez où conserver vos sauvegardes.")
	case vaulticOverviewSources:
		return vaulticT("Préparer une sauvegarde"), vaulticT("Ajoutez les fichiers et dossiers que vous souhaitez protéger.")
	case vaulticOverviewPassword:
		return vaulticT("Saisir le mot de passe"), vaulticT("Saisissez le mot de passe du dépôt restic.")
	default:
		return vaulticT("Sauvegarder maintenant"), vaulticT("Lancez une sauvegarde du profil sélectionné vers le dépôt actif.")
	}
}

// vaulticOverviewLastAttempt reports backup history, not maintenance activity.
func vaulticOverviewLastAttempt(records []vaulticRunRecord, loc *time.Location) string {
	for _, record := range records {
		if record.Trigger == vaulticTriggerRetention {
			continue
		}
		status := record.Status
		if status == vaulticStatusSuccess && !vaulticConfirmedBackup(record) {
			status = ""
		}
		at := record.Ended
		if at.IsZero() {
			at = record.Started
		}
		if at.IsZero() {
			return vaulticStatusLabel(status)
		}
		return vaulticStatusLabel(status) + " · " + vaulticFormatMoment(at, loc)
	}
	return vaulticT("Aucune exécution enregistrée pour ce profil.")
}
