package main

import (
	"strings"
	"testing"
)

func TestVaulticNativeIdentityCannotSilentlyRebind(t *testing.T) {
	a, b := strings.Repeat("a", 64), strings.Repeat("b", 64)
	for _, tc := range []struct {
		name, expected, actual string
		bind, valid bool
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
