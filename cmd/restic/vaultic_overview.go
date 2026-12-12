package main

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
		return vaulticT("Configurer le dépôt"), vaulticT("Saisissez le mot de passe du dépôt restic.")
	default:
		return vaulticT("Sauvegarder maintenant"), vaulticT("Lancez une sauvegarde du profil sélectionné vers le dépôt actif.")
	}
}
