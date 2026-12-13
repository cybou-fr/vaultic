package main

import "slices"

type vaulticFirstBackupStep int

const (
	vaulticFirstSources vaulticFirstBackupStep = iota
	vaulticFirstDestination
	vaulticFirstUnlock
	vaulticFirstReview
	vaulticFirstComplete
)

type vaulticFirstBackupFacts struct {
	HasSources, HasRepository, HasPassword, HasBinding, HasEvidence bool
}

// Derive progress from current configuration and recorded backup evidence.
// No independent wizard state or stored password is necessary.
func vaulticFirstBackupNext(f vaulticFirstBackupFacts) vaulticFirstBackupStep {
	switch {
	case f.HasEvidence && f.HasSources && f.HasRepository && f.HasBinding:
		return vaulticFirstComplete
	case !f.HasSources:
		return vaulticFirstSources
	case !f.HasRepository:
		return vaulticFirstDestination
	case !f.HasPassword || !f.HasBinding:
		return vaulticFirstUnlock
	default:
		return vaulticFirstReview
	}
}

type vaulticFirstBackupReview struct {
	ProfileID, ProfileName, Repository, DepotID, ResticID string
	Sources, Excludes                                     []string
}

func (r vaulticFirstBackupReview) matches(current vaulticFirstBackupReview) bool {
	return r.ProfileID != "" && r.DepotID != "" && r.ResticID != "" &&
		r.ProfileID == current.ProfileID && r.ProfileName == current.ProfileName &&
		r.Repository == current.Repository && r.DepotID == current.DepotID &&
		r.ResticID == current.ResticID && len(r.Sources) > 0 &&
		slices.Equal(r.Sources, current.Sources) && slices.Equal(r.Excludes, current.Excludes)
}
