package main

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// These operations edit Vaultic's settings only. They never access, rename,
// delete or mutate any restic repository or snapshot.
func vaulticValidateSavedName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 40 || strings.ContainsAny(name, "\r\n\x00") {
		return "", errors.New(vaulticT("Indiquez un nom de 1 à 40 caractères, sur une seule ligne."))
	}
	return name, nil
}

func vaulticRenameSavedDepot(depots []vaulticDepot, location, name string) ([]vaulticDepot, error) {
	label, err := vaulticValidateSavedName(name)
	if err != nil {
		return nil, err
	}
	index := -1
	for i, depot := range depots {
		if depot.Location == location {
			index = i
		}
		if depot.Location != location && strings.EqualFold(strings.TrimSpace(depot.Name), label) {
			return nil, errors.New(vaulticT("Ce nom de dépôt est déjà utilisé."))
		}
	}
	if index < 0 {
		return nil, errors.New(vaulticT("Le dépôt n'est plus enregistré."))
	}
	out := append([]vaulticDepot(nil), depots...)
	out[index].Name = label
	return out, nil
}

func vaulticForgetSavedDepot(depots []vaulticDepot, active, location string) ([]vaulticDepot, string, error) {
	index := -1
	for i, depot := range depots {
		if depot.Location == location {
			index = i
			break
		}
	}
	if index < 0 {
		return nil, active, errors.New(vaulticT("Le dépôt n'est plus enregistré."))
	}
	out := append([]vaulticDepot(nil), depots[:index]...)
	out = append(out, depots[index+1:]...)
	if active == location {
		active = ""
		if len(out) > 0 {
			active = out[0].Location
		}
	}
	return out, active, nil
}

func vaulticDuplicateSavedProfile(profiles []vaulticBackupProfile, index int, name string) ([]vaulticBackupProfile, int, error) {
	if index < 0 || index >= len(profiles) {
		return nil, 0, errors.New(vaulticT("Le profil n'existe plus."))
	}
	label, err := vaulticValidateSavedName(name)
	if err != nil {
		return nil, 0, err
	}
	for _, p := range profiles {
		if strings.EqualFold(strings.TrimSpace(p.Name), label) {
			return nil, 0, fmt.Errorf(vaulticT("Le profil %q existe déjà."), label)
		}
	}
	original := profiles[index]
	clone := vaulticBackupProfile{
		Name:     label,
		Sources:  append([]string(nil), original.Sources...),
		Excludes: append([]string(nil), original.Excludes...),
	}
	out := append(append([]vaulticBackupProfile(nil), profiles...), clone)
	return out, len(out) - 1, nil
}

func vaulticDeleteSavedProfile(profiles []vaulticBackupProfile, index int) ([]vaulticBackupProfile, int, error) {
	if len(profiles) <= 1 {
		return nil, 0, errors.New(vaulticT("Il faut conserver au moins un profil de sauvegarde."))
	}
	if index < 0 || index >= len(profiles) {
		return nil, 0, errors.New(vaulticT("Le profil n'existe plus."))
	}
	out := append([]vaulticBackupProfile(nil), profiles[:index]...)
	out = append(out, profiles[index+1:]...)
	next := index
	if next >= len(out) {
		next = len(out) - 1
	}
	return out, next, nil
}

func vaulticSuggestedCopyName(profiles []vaulticBackupProfile, index int) string {
	if index < 0 || index >= len(profiles) {
		return vaulticT("Copie")
	}
	base := vaulticT("Copie de ") + profiles[index].Name
	for suffix := 1; suffix < 10000; suffix++ {
		tail := ""
		if suffix > 1 {
			tail = fmt.Sprintf(vaulticT(" (%d)"), suffix)
		}
		runes := []rune(base)
		if len(runes) > 40-utf8.RuneCountInString(tail) {
			runes = runes[:40-utf8.RuneCountInString(tail)]
		}
		candidate := strings.TrimSpace(string(runes)) + tail
		exists := false
		for _, p := range profiles {
			if strings.EqualFold(p.Name, candidate) {
				exists = true
				break
			}
		}
		if !exists {
			return candidate
		}
	}
	return vaulticT("Copie")
}

// vaulticRecordVerification stores the outcome of the latest connection test.
// It touches only Vaultic's own list and never the remote repository.
func vaulticRecordVerification(depots []vaulticDepot, location string, state vaulticConnState, at time.Time) []vaulticDepot {
	out := append([]vaulticDepot(nil), depots...)
	for i := range out {
		if out[i].Location == location {
			out[i].LastVerified = at.UTC().Format(time.RFC3339)
			out[i].LastVerifiedState = state.Key()
		}
	}
	return out
}

// vaulticSetRememberPassword returns a copy of depots with the remember flag of
// the repository at location set to on.
func vaulticSetRememberPassword(depots []vaulticDepot, location string, on bool) []vaulticDepot {
	out := append([]vaulticDepot(nil), depots...)
	for i := range out {
		if out[i].Location == location {
			out[i].RememberPassword = on
		}
	}
	return out
}

func vaulticVerificationSummary(depot vaulticDepot) string {
	at, err := time.Parse(time.RFC3339, depot.LastVerified)
	if err != nil {
		return vaulticT("Jamais vérifié")
	}
	return vaulticConnStateFromKey(depot.LastVerifiedState).Label() + " · " + at.Local().Format("02/01/2006 15:04")
}

// vaulticEditSavedDepot renames and/or relocates a saved repository entry.
// Relocation resets the verification history because it is a different target.
func vaulticEditSavedDepot(depots []vaulticDepot, oldLocation, name, newLocation string) ([]vaulticDepot, error) {
	label, err := vaulticValidateSavedName(name)
	if err != nil {
		return nil, err
	}
	if err := vaulticValidateDepot(newLocation); err != nil {
		return nil, err
	}
	index := -1
	for i, depot := range depots {
		if depot.Location == oldLocation {
			index = i
			continue
		}
		if strings.EqualFold(strings.TrimSpace(depot.Name), label) {
			return nil, errors.New(vaulticT("Ce nom de dépôt est déjà utilisé."))
		}
		if vaulticResolvedRepository(depot.Location) == vaulticResolvedRepository(newLocation) {
			return nil, errors.New(vaulticT("Cet emplacement est déjà enregistré."))
		}
	}
	if index < 0 {
		return nil, errors.New(vaulticT("Le dépôt n'est plus enregistré."))
	}
	out := append([]vaulticDepot(nil), depots...)
	out[index].Name = label
	if out[index].Location != newLocation && out[index].RememberPassword {
		return nil, errors.New(vaulticT("Sélectionnez ce dépôt et désactivez la mémorisation du mot de passe avant de modifier son adresse."))
	}
	if out[index].Location != newLocation {
		// A different address is a new local target until physical repository
		// identity can be verified; do not inherit an old target identity.
		id, err := vaulticNewIdentity()
		if err != nil {
			return nil, err
		}
		out[index].ID = id
		out[index].Location = newLocation
		out[index].ResticID = ""
		out[index].LastVerified, out[index].LastVerifiedState = "", ""
	}
	return out, nil
}
