package main

import (
	"strings"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestVaulticFileVersionsRestoresFromOlderPage(t *testing.T) {
	repo, _ := initLocalTestRepository(t, e2ePassword)
	source := t.TempDir()
	sample := filepath.Join(source, "old-version.txt")
	want := []byte("only in the oldest snapshot")
	if err := os.WriteFile(sample, want, 0600); err != nil {
		t.Fatal(err)
	}
	oldest, _, err := e2eBackup(t, repo, e2ePassword, []string{source})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(sample); err != nil {
		t.Fatal(err)
	}
	counter := filepath.Join(source, "counter.txt")
	for i := range vaulticVersionSnapshotLimit {
		if err := os.WriteFile(counter, []byte(fmt.Sprint(i)), 0600); err != nil {
			t.Fatal(err)
		}
		if _, _, err := e2eBackup(t, repo, e2ePassword, []string{source}); err != nil {
			t.Fatal(err)
		}
	}
	ctx := context.Background()
	opts := e2eOptions(repo, e2ePassword)
	snapshots, err := vaulticListSnapshots(ctx, opts)
	if err != nil {
		t.Fatal(err)
	}
	ordered := vaulticOrderVersionSnapshots(snapshots)
	first, err := vaulticReadVersionPage(ctx, opts, ordered, 0, "old-version.txt")
	if err != nil || len(first.Versions) != 0 || first.Scanned != vaulticVersionSnapshotLimit || !first.Limited {
		t.Fatalf("newest page: %+v, %v", first, err)
	}
	older, err := vaulticReadVersionPage(ctx, opts, ordered, first.Start+first.Scanned, "old-version.txt")
	if err != nil || older.Limited || len(older.Versions) != 1 || older.Versions[0].Snapshot.ID != oldest {
		t.Fatalf("older page: %+v, %v", older, err)
	}
	version := older.Versions[0]
	dest := t.TempDir()
	if err := vaulticRestoreSelected(ctx, opts, version.Snapshot.ID, []vaulticSnapshotNode{version.Node}, dest); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(e2eFindRestoredRoot(t, dest, filepath.Base(source)), "old-version.txt"))
	if err != nil || !bytes.Equal(got, want) {
		t.Fatalf("restored bytes: %q, %v", got, err)
	}
}

func TestVaulticFileVersionsBoundedAndExactIdentity(t *testing.T) {
	var snapshots []vaulticSnapshot
	for i := 0; i < 12; i++ {
		snapshots = append(snapshots, vaulticSnapshot{ID: fmt.Sprint(i), Time: time.Unix(int64(i), 0)})
	}
	result, err := vaulticFindFileVersions(context.Background(), vaulticOrderVersionSnapshots(snapshots), 0, " contract ", func(_ context.Context, id, query string, limit int) ([]vaulticSnapshotNode, bool, error) {
		if query != "contract" || limit <= 0 {
			t.Fatal("invalid lookup")
		}
		return []vaulticSnapshotNode{{Path: "/docs/contract", Type: "file"}, {Path: "/dir", Type: "dir"}}, false, nil
	})
	if err != nil || result.Scanned != 10 || result.Total != 12 || !result.Limited || len(result.Versions) != 10 {
		t.Fatalf("unexpected scope: %+v %v", result, err)
	}
	if result.Versions[0].Snapshot.ID != "11" || result.Versions[9].Snapshot.ID != "2" || snapshots[0].ID != "0" {
		t.Fatal("version identity, ordering or input preservation failed")
	}
}

func TestVaulticFileVersionsCancellationAndLimit(t *testing.T) {
	snapshots := []vaulticSnapshot{{ID: "one"}, {ID: "two"}}
	calls := 0
	lookup := func(_ context.Context, _, _ string, limit int) ([]vaulticSnapshotNode, bool, error) {
		calls++
		nodes := make([]vaulticSnapshotNode, limit)
		for i := range nodes {
			nodes[i] = vaulticSnapshotNode{Type: "file", Path: "/file"}
		}
		return nodes, true, nil
	}
	result, err := vaulticFindFileVersions(context.Background(), snapshots, 0, "file", lookup)
	if err != nil || calls != 1 || !result.Limited || len(result.Versions) != vaulticVersionResultLimit {
		t.Fatalf("result limit failed: %+v %v", result, err)
	}
	if result.Scanned != 1 || !result.Truncated {
		t.Fatalf("result cap must preserve the offset of the next unread snapshot: %+v", result)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = vaulticFindFileVersions(ctx, snapshots, 0, "file", lookup)
	if !errors.Is(err, context.Canceled) || calls != 1 {
		t.Fatal("cancelled search performed a lookup")
	}
	_, err = vaulticFindFileVersions(context.Background(), snapshots, 0, " ", lookup)
	if err != nil || calls != 1 {
		t.Fatal("empty query performed a lookup")
	}
}


func TestVaulticDirectVersionRestoreRequiresExactRegularFile(t *testing.T) {
	v := vaulticFileVersion{
		Snapshot: vaulticSnapshot{ID: strings.Repeat("a", 64)},
		Node:     vaulticSnapshotNode{Type: "file", Path: "/documents/report.pdf"},
	}
	if !vaulticCanRestoreVersion(v) {
		t.Fatal("valid file version rejected")
	}
	for _, edit := range []func(*vaulticFileVersion){
		func(v *vaulticFileVersion) { v.Snapshot.ID = "aaaa1111" },
		func(v *vaulticFileVersion) { v.Node.Type = "dir" },
		func(v *vaulticFileVersion) { v.Node.Path = "/" },
		func(v *vaulticFileVersion) { v.Node.Path = "/../outside" },
	} {
		candidate := v
		edit(&candidate)
		if vaulticCanRestoreVersion(candidate) {
			t.Fatalf("unsafe direct restore accepted: %+v", candidate)
		}
	}
}
