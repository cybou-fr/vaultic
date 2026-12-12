package main

import (
	"encoding/hex"
	"errors"
)

// Restic's authenticated config ID is a 32-byte value encoded as hex.
func vaulticValidResticID(id string) bool {
	raw, err := hex.DecodeString(id)
	return err == nil && len(raw) == 32 && hex.EncodeToString(raw) == id
}

func vaulticRequireResticID(expected, actual string) error {
	if !vaulticValidResticID(expected) {
		return errors.New(vaulticT("Vérifiez la connexion au dépôt avec son mot de passe avant de continuer."))
	}
	if !vaulticValidResticID(actual) || actual != expected {
		return errors.New(vaulticT("Ce dépôt ne correspond plus au dépôt enregistré. Aucune opération n'a été exécutée. Vérifiez le disque ou l'adresse."))
	}
	return nil
}

// An explicit authenticated connection can establish a missing binding.
// It must never silently replace an existing authenticated binding.
func vaulticBindResticID(expected, observed string) (string, error) {
	if !vaulticValidResticID(observed) {
		return expected, errors.New(vaulticT("Identifiant du dépôt restic invalide."))
	}
	if expected != "" {
		if err := vaulticRequireResticID(expected, observed); err != nil {
			return expected, err
		}
	}
	return observed, nil
}


func vaulticConfiguredResticID(depots []vaulticDepot, repo string) string {
	localID := vaulticConfiguredDepotID(depots, repo)
	if localID == "" {
		return ""
	}
	for _, depot := range depots {
		if depot.ID == localID && vaulticValidResticID(depot.ResticID) {
			return depot.ResticID
		}
	}
	return ""
}


// Schedules must retain both the configured target and its native config ID.
// An unbound legacy schedule cannot acquire a destination through a tick.
func vaulticScheduleBindingMatches(s vaulticSchedule, depotID, nativeID string) bool {
	return vaulticValidIdentity(depotID) && vaulticValidResticID(nativeID) &&
		s.DepotID == depotID && s.ResticID == nativeID
}

func vaulticBindScheduleTarget(s vaulticSchedule, old *vaulticSchedule, destination string, depots []vaulticDepot, explicit bool) (vaulticSchedule, error) {
	if s.Kind == vaulticScheduleManual {
		return s, nil
	}
	s.Repository = destination
	if old != nil && old.Repository != "" && !explicit {
		s.DepotID, s.ResticID = old.DepotID, old.ResticID
	} else {
		s.DepotID = vaulticConfiguredDepotID(depots, destination)
		s.ResticID = vaulticConfiguredResticID(depots, destination)
	}
	if s.Enabled && !vaulticScheduleBindingMatches(s, vaulticConfiguredDepotID(depots, destination), vaulticConfiguredResticID(depots, destination)) {
		return s, errors.New(vaulticT("Vérifiez le dépôt puis confirmez explicitement la destination de la planification."))
	}
	return s, nil
}
