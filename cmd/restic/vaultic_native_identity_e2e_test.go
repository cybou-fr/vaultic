package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// Both repositories use the same password, but have different authenticated
// config IDs. A replacement must not receive backup or restore operations.
func TestVaulticNativeIdentityBlocksDifferentRepositoryWithSamePassword(t *testing.T) {
	ctx := context.Background()
	a, _ := initLocalTestRepository(t, e2ePassword)
	b, _ := initLocalTestRepository(t, e2ePassword)
	optsA := e2eOptions(a, e2ePassword)
	var expected string
	optsA.ValidateRepositoryID = func(actual string) error {
		expected = actual
		return nil
	}
	if err := vaulticVerifyDepot(ctx, optsA); err != nil || !vaulticValidResticID(expected) {
		t.Fatalf("capture authenticated config ID: %q %v", expected, err)
	}
	guard := func(actual string) error { return vaulticRequireResticID(expected, actual) }
	optsA.ValidateRepositoryID = guard
	if err := vaulticVerifyDepot(ctx, optsA); err != nil {
		t.Fatal(err)
	}
	source := t.TempDir()
	if err := os.WriteFile(filepath.Join(source, "sample.txt"), []byte("sample"), 0o600); err != nil {
		t.Fatal(err)
	}
	snapshot, _, err := e2eBackup(t, b, e2ePassword, []string{source})
	if err != nil {
		t.Fatal(err)
	}
	before, err := vaulticListSnapshots(ctx, e2eOptions(b, e2ePassword))
	if err != nil || len(before) != 1 {
		t.Fatalf("baseline: %d %v", len(before), err)
	}
	optsB := e2eOptions(b, e2ePassword)
	optsB.ValidateRepositoryID = guard
	if err := vaulticVerifyDepot(ctx, optsB); err == nil {
		t.Fatal("different repository accepted")
	}
	if _, err := vaulticListSnapshots(ctx, optsB); err == nil {
		t.Fatal("snapshot listing bypassed identity check")
	}
	exec := vaulticBackupExecutor(optsB, []string{source}, nil, func(r *vaulticBackupReport, line string) {
		vaulticRecordLine(r, line)
	})
	if err := exec(ctx, &vaulticBackupReport{}); err == nil {
		t.Fatal("backup bypassed identity check")
	}
	dest := t.TempDir()
	if err := vaulticRestoreSnapshot(ctx, optsB, snapshot, nil, dest); err == nil {
		t.Fatal("restore bypassed identity check")
	}
	if entries, err := os.ReadDir(dest); err != nil || len(entries) != 0 {
		t.Fatalf("unexpected restored files: %v %v", entries, err)
	}
	after, err := vaulticListSnapshots(ctx, e2eOptions(b, e2ePassword))
	if err != nil || len(after) != 1 || after[0].ID != before[0].ID {
		t.Fatalf("replacement repository modified: %+v %v", after, err)
	}
}
