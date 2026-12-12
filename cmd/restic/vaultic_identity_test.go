package main

import (
	"encoding/json"
	"testing"
)

func TestVaulticIdentityMigrationIsStableAndNonDestructive(t *testing.T) {
	s := vaulticSettings{
		Profiles: []vaulticBackupProfile{{Name: "Photos"}, {Name: "Documents"}},
		Depots:   []vaulticDepot{{Name: "SSD", Location: "local:/repo"}},
	}
	if changed, err := vaulticEnsureIdentities(&s); err != nil || !changed {
		t.Fatalf("migration: %v %v", changed, err)
	}
	a, b, d := s.Profiles[0].ID, s.Profiles[1].ID, s.Depots[0].ID
	if !vaulticValidIdentity(a) || !vaulticValidIdentity(b) || !vaulticValidIdentity(d) || a == b || a == d || b == d {
		t.Fatal("invalid or reused configuration ID")
	}
	s.Profiles[0].Name = "Renamed"
	s.Depots[0].Name = "External"
	raw, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	reloaded, err := vaulticDecodeSettings(raw)
	if err != nil {
		t.Fatal(err)
	}
	if changed, err := vaulticEnsureIdentities(&reloaded); err != nil || changed || reloaded.Profiles[0].ID != a || reloaded.Depots[0].ID != d {
		t.Fatalf("identity changed after rename/reload: %+v %v", reloaded, err)
	}
	reloaded.Profiles = append(reloaded.Profiles, vaulticBackupProfile{Name: "Copy"})
	if _, err := vaulticEnsureIdentities(&reloaded); err != nil || reloaded.Profiles[2].ID == a || !vaulticValidIdentity(reloaded.Profiles[2].ID) {
		t.Fatal("new profile did not receive an independent identity")
	}
}

func TestVaulticIdentityMigrationRefusesDuplicateAndFutureVersion(t *testing.T) {
	id := "0123456789abcdef0123456789abcdef"
	s := vaulticSettings{Profiles: []vaulticBackupProfile{{Name: "A", ID: id}, {Name: "B"}}, Depots: []vaulticDepot{{ID: id}}}
	if changed, err := vaulticEnsureIdentities(&s); err == nil || changed || s.Profiles[1].ID != "" || s.Version != 0 {
		t.Fatal("duplicate identity must fail without modifying settings")
	}
	s.Depots[0].ID = "bad-id"
	if changed, err := vaulticEnsureIdentities(&s); err == nil || changed {
		t.Fatal("malformed identity must not be silently replaced")
	}
	if _, err := vaulticDecodeSettings([]byte(`{"version":999,"unknown":"preserve"}`)); err == nil {
		t.Fatal("future settings must be rejected")
	}
}

func TestVaulticConfiguredDepotIDRefusesMissingAndAmbiguousAddress(t *testing.T) {
	a := "0123456789abcdef0123456789abcdef"
	b := "fedcba9876543210fedcba9876543210"
	depots := []vaulticDepot{{ID: a, Location: "local:/repo"}}
	if got := vaulticConfiguredDepotID(depots, "local:/repo"); got != a {
		t.Fatalf("configured depot: %q", got)
	}
	for _, location := range []string{"", "local:/other"} {
		if got := vaulticConfiguredDepotID(depots, location); got != "" {
			t.Fatalf("unexpected identity for %q: %q", location, got)
		}
	}
	depots = append(depots, vaulticDepot{ID: b, Location: "local:/repo"})
	if got := vaulticConfiguredDepotID(depots, "local:/repo"); got != "" {
		t.Fatal("duplicate configured address must not be attributed")
	}
}
