package main

import "testing"

func TestVaulticFirstBackupProgressDerivedFromFacts(t *testing.T) {
	f := vaulticFirstBackupFacts{}
	for _, tc := range []struct {
		edit func(*vaulticFirstBackupFacts)
		want vaulticFirstBackupStep
	}{
		{func(*vaulticFirstBackupFacts) {}, vaulticFirstSources},
		{func(f *vaulticFirstBackupFacts) { f.HasSources = true }, vaulticFirstDestination},
		{func(f *vaulticFirstBackupFacts) { f.HasRepository = true }, vaulticFirstUnlock},
		{func(f *vaulticFirstBackupFacts) { f.HasPassword = true }, vaulticFirstUnlock},
		{func(f *vaulticFirstBackupFacts) { f.HasBinding = true }, vaulticFirstReview},
		{func(f *vaulticFirstBackupFacts) {}, vaulticFirstReview},
		{func(f *vaulticFirstBackupFacts) { f.HasEvidence = true }, vaulticFirstComplete},
		{func(f *vaulticFirstBackupFacts) { f.HasPassword = false }, vaulticFirstComplete},
		{func(f *vaulticFirstBackupFacts) { f.HasBinding = false }, vaulticFirstUnlock},
		{func(f *vaulticFirstBackupFacts) { f.HasBinding = true; f.HasSources = false }, vaulticFirstSources},
	} {
		tc.edit(&f)
		if got := vaulticFirstBackupNext(f); got != tc.want {
			t.Fatalf("facts %+v: got %d want %d", f, got, tc.want)
		}
	}
}

func TestVaulticFirstBackupReviewRejectsChangedContext(t *testing.T) {
	original := vaulticFirstBackupReview{ProfileID: "profile", ProfileName: "Docs", Repository: "local:/repo", DepotID: "depot", ResticID: "native", Sources: []string{"/docs"}, Excludes: []string{"*.tmp"}}
	if !original.matches(original) {
		t.Fatal("unchanged review rejected")
	}
	for _, edit := range []func(*vaulticFirstBackupReview){
		func(r *vaulticFirstBackupReview) { r.ProfileID = "replacement" },
		func(r *vaulticFirstBackupReview) { r.ProfileName = "Renamed" },
		func(r *vaulticFirstBackupReview) { r.Repository = "local:/other" },
		func(r *vaulticFirstBackupReview) { r.DepotID = "new" },
		func(r *vaulticFirstBackupReview) { r.ResticID = "new" },
		func(r *vaulticFirstBackupReview) { r.Sources = []string{"/photos"} },
		func(r *vaulticFirstBackupReview) { r.Excludes = nil },
		func(r *vaulticFirstBackupReview) { r.Sources = nil },
	} {
		current := original
		edit(&current)
		if original.matches(current) {
			t.Fatalf("stale review accepted: %+v", current)
		}
	}
}
