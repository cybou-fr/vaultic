package main

import (
	"strings"
	"testing"
)

func TestVaulticNativeIdentityCannotSilentlyRebind(t *testing.T) {
	a, b := strings.Repeat("a", 64), strings.Repeat("b", 64)
	for _, tc := range []struct {
		name, expected, actual string
		bind, valid            bool
	}{
		{"initial binding", "", a, true, true},
		{"same", a, a, false, true},
		{"replacement", a, b, false, false},
		{"replacement cannot bind", a, b, true, false},
		{"missing binding", "", a, false, false},
		{"malformed stored", "bad", a, true, false},
		{"malformed observed", a, "bad", true, false},
		{"empty observed", a, "", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var err error
			if tc.bind {
				var got string
				got, err = vaulticBindResticID(tc.expected, tc.actual)
				if err != nil && got != tc.expected {
					t.Fatal("failure changed the binding")
				}
				if err == nil && got != tc.actual {
					t.Fatal("wrong observed ID")
				}
			} else {
				err = vaulticRequireResticID(tc.expected, tc.actual)
			}
			if (err == nil) != tc.valid {
				t.Fatalf("unexpected validation: %v", err)
			}
		})
	}
}

// A same-address replacement must not inherit the previous schedule.
func TestVaulticScheduleBindingRequiresExplicitVerifiedTarget(t *testing.T) {
	localA, localB := strings.Repeat("a", 32), strings.Repeat("b", 32)
	nativeA, nativeB := strings.Repeat("c", 64), strings.Repeat("d", 64)
	address := "local:/repo"
	depots := []vaulticDepot{{ID: localA, ResticID: nativeA, Location: address}}
	s := vaulticSchedule{Kind: vaulticScheduleDaily, Enabled: true}
	initial, err := vaulticBindScheduleTarget(s, nil, address, depots, false)
	if err != nil || !vaulticScheduleBindingMatches(initial, localA, nativeA) {
		t.Fatalf("new verified binding: %+v %v", initial, err)
	}
	legacy := s
	legacy.Repository = address
	if _, err := vaulticBindScheduleTarget(s, &legacy, address, depots, false); err == nil {
		t.Fatal("legacy schedule silently adopted a verified repository")
	}
	if _, err := vaulticBindScheduleTarget(s, &legacy, address, depots, true); err != nil {
		t.Fatal(err)
	}
	depots[0].ID, depots[0].ResticID = localB, nativeB
	if _, err := vaulticBindScheduleTarget(s, &initial, address, depots, false); err == nil {
		t.Fatal("replacement inherited schedule")
	}
	next, err := vaulticBindScheduleTarget(s, &initial, address, depots, true)
	if err != nil || !vaulticScheduleBindingMatches(next, localB, nativeB) {
		t.Fatalf("explicit replacement: %+v %v", next, err)
	}
	depots[0].ResticID = ""
	if _, err := vaulticBindScheduleTarget(s, &initial, address, depots, true); err == nil {
		t.Fatal("unverified replacement accepted")
	}
}
