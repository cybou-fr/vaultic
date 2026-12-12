package main

import "testing"

func TestVaulticNextOverviewAction(t *testing.T) {
	for _, tc := range []struct {
		repo, sources, password bool
		want                    vaulticOverviewAction
	}{
		{false, false, false, vaulticOverviewSetup},
		{false, true, true, vaulticOverviewSetup},
		{true, false, false, vaulticOverviewSources},
		{true, false, true, vaulticOverviewSources},
		{true, true, false, vaulticOverviewPassword},
		{true, true, true, vaulticOverviewRun},
	} {
		if got := vaulticNextOverviewAction(tc.repo, tc.sources, tc.password); got != tc.want {
			t.Fatalf("next action for %+v = %v", tc, got)
		}
		label, hint := tc.want.presentation()
		if label == "" || hint == "" {
			t.Fatal("action must explain what to do next")
		}
	}
}
