package main

// Presentation states describe recorded evidence only. They are not an
// assertion that files are currently recoverable or that a repository exists.
type vaulticProtectionState int

const (
	vaulticProtectionUnconfigured vaulticProtectionState = iota
	vaulticProtectionRunning
	vaulticProtectionWaiting
	vaulticProtectionUncertain
	vaulticProtectionFailed
	vaulticProtectionCancelled
	vaulticProtectionStale
	vaulticProtectionNoEvidence
	vaulticProtectionRecorded
)

type vaulticProtectionFacts struct {
	HasSources, HasRepository bool
	Running, Waiting, Stale   bool
	PersistenceProblem        bool
	Latest                    string
	HasRecordedBackup         bool
}

func vaulticProtectionFor(f vaulticProtectionFacts) vaulticProtectionState {
	switch {
	case f.PersistenceProblem:
		return vaulticProtectionUncertain
	case f.Running:
		return vaulticProtectionRunning
	case !f.HasSources || !f.HasRepository:
		return vaulticProtectionUnconfigured
	case f.Waiting:
		return vaulticProtectionWaiting
	case f.Latest == vaulticStatusInterrupted || f.Latest == vaulticStatusRunning:
		return vaulticProtectionUncertain
	case f.Latest == vaulticStatusFailure || f.Latest == vaulticStatusSkipped:
		return vaulticProtectionFailed
	case f.Latest == vaulticStatusCancelled:
		return vaulticProtectionCancelled
	case f.Stale:
		return vaulticProtectionStale
	case !f.HasRecordedBackup:
		return vaulticProtectionNoEvidence
	default:
		return vaulticProtectionRecorded
	}
}

func (s vaulticProtectionState) label() string {
	switch s {
	case vaulticProtectionUnconfigured:
		return vaulticT("Configuration à compléter")
	case vaulticProtectionRunning:
		return vaulticT("Sauvegarde en cours")
	case vaulticProtectionWaiting:
		return vaulticT("En attente du dépôt ou du mot de passe")
	case vaulticProtectionUncertain:
		return vaulticT("Résultat incertain")
	case vaulticProtectionFailed:
		return vaulticT("Dernière tentative non réussie")
	case vaulticProtectionCancelled:
		return vaulticT("Dernière tentative annulée")
	case vaulticProtectionStale:
		return vaulticT("Sauvegarde ancienne")
	case vaulticProtectionRecorded:
		return vaulticT("Sauvegarde réussie enregistrée")
	default:
		return vaulticT("Aucune preuve de sauvegarde")
	}
}

func vaulticLatestBackupStatus(records []vaulticRunRecord) string {
	for _, r := range records {
		if r.Trigger == vaulticTriggerRetention {
			continue
		}
		if r.Status == vaulticStatusSuccess && !vaulticConfirmedBackup(r) {
			return vaulticStatusInterrupted
		}
		return r.Status
	}
	return ""
}
