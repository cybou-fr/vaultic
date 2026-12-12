package main

import "testing"

func TestVaulticSnapshotOwnershipRequiresUnambiguousProfileTag(t *testing.T) {
	a := "0123456789abcdef0123456789abcdef"
	b := "fedcba9876543210fedcba9876543210"
	for _, tc := range []struct {
		name string
		id   string
		tags []string
		want bool
	}{
		{"owned", a, []string{vaulticProfileTag(a), "external-note"}, true},
		{"legacy", a, nil, false},
		{"other", a, []string{vaulticProfileTag(b)}, false},
		{"ambiguous", a, []string{vaulticProfileTag(a), vaulticProfileTag(b)}, false},
		{"duplicate", a, []string{vaulticProfileTag(a), vaulticProfileTag(a)}, false},
		{"missing-id", "", []string{vaulticProfileTag(a)}, false},
		{"malformed-id", "invalid", []string{"vaultic-profile:invalid"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := vaulticSnapshotOwnedBy(vaulticSnapshot{Tags: tc.tags}, tc.id); got != tc.want {
				t.Fatalf("owned=%v want %v", got, tc.want)
			}
		})
	}
}
