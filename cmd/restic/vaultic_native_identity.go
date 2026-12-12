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
