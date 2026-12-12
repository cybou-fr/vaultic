package main

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestVaulticFileVersionsBoundedAndExactIdentity(t *testing.T) {
	var snapshots []vaulticSnapshot
	for i := 0; i < 12; i++ {
		snapshots = append(snapshots, vaulticSnapshot{ID: fmt.Sprint(i), Time: time.Unix(int64(i), 0)})
	}
	result, err := vaulticFindFileVersions(context.Background(), snapshots, " contract ", func(_ context.Context, id, query string, limit int) ([]vaulticSnapshotNode, bool, error) {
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
	result, err := vaulticFindFileVersions(context.Background(), snapshots, "file", lookup)
	if err != nil || calls != 1 || !result.Limited || len(result.Versions) != vaulticVersionResultLimit {
		t.Fatalf("result limit failed: %+v %v", result, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = vaulticFindFileVersions(ctx, snapshots, "file", lookup)
	if !errors.Is(err, context.Canceled) || calls != 1 {
		t.Fatal("cancelled search performed a lookup")
	}
	_, err = vaulticFindFileVersions(context.Background(), snapshots, " ", lookup)
	if err != nil || calls != 1 {
		t.Fatal("empty query performed a lookup")
	}
}
