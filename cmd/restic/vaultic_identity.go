package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
)

const vaulticSettingsVersion = 1

// Configuration IDs identify local records, not the physical restic
// repository. They are never derived from names, paths or credentials.
func vaulticNewIdentity() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf(vaulticT("Impossible de créer un identifiant local : %w"), err)
	}
	return hex.EncodeToString(raw[:]), nil
}

func vaulticValidIdentity(id string) bool {
	raw, err := hex.DecodeString(id)
	return err == nil && len(raw) == 16 && hex.EncodeToString(raw) == id
}

func vaulticDecodeSettings(data []byte) (vaulticSettings, error) {
	var s vaulticSettings
	if err := json.Unmarshal(data, &s); err != nil {
		return vaulticSettings{}, fmt.Errorf(vaulticT("Préférences illisibles : %w"), err)
	}
	if s.Version < 0 || s.Version > vaulticSettingsVersion {
		return vaulticSettings{}, errors.New(vaulticT("Version des préférences non prise en charge : le fichier ne sera pas modifié."))
	}
	return s, nil
}

// Fill missing legacy IDs without rewriting any existing identity. Reject
// malformed or duplicate existing IDs rather than silently merging records.
// Work on copied slices so failures cannot partially mutate live settings.
func vaulticEnsureIdentities(s *vaulticSettings) (bool, error) {
	if s.Version < 0 || s.Version > vaulticSettingsVersion {
		return false, errors.New(vaulticT("Version des préférences non prise en charge : le fichier ne sera pas modifié."))
	}
	profiles := append([]vaulticBackupProfile(nil), s.Profiles...)
	depots := append([]vaulticDepot(nil), s.Depots...)
	seen := map[string]bool{}
	check := func(id string) error {
		if id == "" {
			return nil
		}
		if !vaulticValidIdentity(id) || seen[id] {
			return errors.New(vaulticT("Identifiants locaux invalides ou dupliqués : les préférences ne seront pas modifiées."))
		}
		seen[id] = true
		return nil
	}
	for _, p := range profiles {
		if err := check(p.ID); err != nil {
			return false, err
		}
	}
	for _, d := range depots {
		if err := check(d.ID); err != nil {
			return false, err
		}
	}
	changed := s.Version != vaulticSettingsVersion
	fill := func(id *string) error {
		if *id != "" {
			return nil
		}
		for {
			next, err := vaulticNewIdentity()
			if err != nil {
				return err
			}
			if !seen[next] {
				*id, seen[next], changed = next, true, true
				return nil
			}
		}
	}
	for i := range profiles {
		if err := fill(&profiles[i].ID); err != nil {
			return false, err
		}
	}
	for i := range depots {
		if err := fill(&depots[i].ID); err != nil {
			return false, err
		}
	}
	if changed {
		s.Profiles, s.Depots, s.Version = profiles, depots, vaulticSettingsVersion
	}
	return changed, nil
}


// A local depot identity is available only for an unambiguous configured
// address. This is intentionally not an assertion about the remote config ID.
func vaulticConfiguredDepotID(depots []vaulticDepot, repository string) string {
	if repository == "" {
		return ""
	}
	var id string
	found := false
	for _, depot := range depots {
		if depot.Location != repository {
			continue
		}
		if found || !vaulticValidIdentity(depot.ID) {
			return ""
		}
		id, found = depot.ID, true
	}
	return id
}
