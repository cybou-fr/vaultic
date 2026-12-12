package main

import (
	"strings"
	"testing"
	"time"
)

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

// A maintenance result or an unconfirmed backup is not protection evidence.
func TestVaulticOverviewLastAttemptIgnoresMaintenance(t *testing.T) {
	now := time.Date(2026, 12, 12, 9, 0, 0, 0, time.UTC)
	maintenance := vaulticRunRecord{Trigger: vaulticTriggerRetention, Status: vaulticStatusSuccess, Ended: now}
	failed := vaulticRunRecord{Trigger: vaulticTriggerManual, Status: vaulticStatusFailure, Ended: now}
	if got := vaulticOverviewLastAttempt([]vaulticRunRecord{maintenance, failed}, time.UTC); !strings.Contains(got, vaulticStatusLabel(vaulticStatusFailure)) {
		t.Fatalf("last backup attempt hidden by maintenance: %q", got)
	}
	if got := vaulticOverviewLastAttempt([]vaulticRunRecord{maintenance}, time.UTC); got != vaulticT("Aucune exécution enregistrée pour ce profil.") {
		t.Fatalf("maintenance treated as backup: %q", got)
	}
	unconfirmed := vaulticRunRecord{Trigger: vaulticTriggerManual, Status: vaulticStatusSuccess, Ended: now}
	if got := vaulticOverviewLastAttempt([]vaulticRunRecord{unconfirmed}, time.UTC); !strings.Contains(got, vaulticStatusLabel("")) {
		t.Fatalf("unconfirmed backup treated as success: %q", got)
	}
}
