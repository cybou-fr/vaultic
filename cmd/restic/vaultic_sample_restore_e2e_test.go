package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestVaulticSampleRestoreVerifiesExactFile(t *testing.T) {
	repo, _ := initLocalTestRepository(t, e2ePassword)
	ctx := context.Background()
	source := t.TempDir()
	data := []byte("verification sample")
	if err := os.WriteFile(filepath.Join(source, "sample-verification.txt"), data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := e2eBackup(t, repo, e2ePassword, []string{source}); err != nil {
		t.Fatal(err)
	}
	opts := e2eOptions(repo, e2ePassword)
	list, err := vaulticListSnapshots(ctx, opts)
	if err != nil || len(list) != 1 {
		t.Fatalf("snapshots: %v %v", list, err)
	}
	id := list[0].ID
	nodes, _, err := vaulticSearchSnapshot(ctx, opts, id, "sample-verification.txt", 10)
	if err != nil || len(nodes) != 1 || nodes[0].Type != "file" {
		t.Fatalf("sample search: %v %v", nodes, err)
	}
	var size uint64
	err = vaulticWithSampleDirectory(ctx, t.TempDir(), func(dir string) error {
		return vaulticRestoreSnapshotChecked(ctx, opts, id, nodes, dir, &size)
	})
	if err != nil || size != uint64(len(data)) {
		t.Fatalf("verification: size=%d err=%v", size, err)
	}
	nodes[0].Path += "-missing"
	if err := vaulticWithSampleDirectory(ctx, t.TempDir(), func(dir string) error {
		return vaulticRestoreSnapshotChecked(ctx, opts, id, nodes, dir, &size)
	}); err == nil {
		t.Fatal("missing file reported as verified")
	}
}
