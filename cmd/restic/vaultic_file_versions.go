package main

import (
	"context"
	"sort"
	"strings"
)

// Initial file-first recovery is deliberately bounded. No persistent index,
// implicit access to other repositories, or claim of exhaustive coverage.
const (
	vaulticVersionSnapshotLimit = 10
	vaulticVersionResultLimit   = 200
)

type vaulticFileVersion struct {
	Snapshot vaulticSnapshot
	Node     vaulticSnapshotNode
}

type vaulticVersionSearchResult struct {
	Versions  []vaulticFileVersion
	Scanned   int
	Total     int
	Limited   bool
	Start     int
	Truncated bool
}

type vaulticVersionLookup func(context.Context, string, string, int) ([]vaulticSnapshotNode, bool, error)

func vaulticOrderVersionSnapshots(snapshots []vaulticSnapshot) []vaulticSnapshot {
	ordered := append([]vaulticSnapshot(nil), snapshots...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].Time.Equal(ordered[j].Time) {
			return ordered[i].ID < ordered[j].ID
		}
		return ordered[i].Time.After(ordered[j].Time)
	})
	return ordered
}

func vaulticFindFileVersions(ctx context.Context, ordered []vaulticSnapshot, start int, query string, lookup vaulticVersionLookup) (vaulticVersionSearchResult, error) {
	start = max(0, min(start, len(ordered)))
	out := vaulticVersionSearchResult{Total: len(ordered), Start: start}
	query = strings.TrimSpace(query)
	if query == "" {
		return out, nil
	}
	for _, sn := range ordered[start:min(start+vaulticVersionSnapshotLimit, len(ordered))] {
		if err := ctx.Err(); err != nil {
			return out, err
		}
		remaining := vaulticVersionResultLimit - len(out.Versions)
		if remaining == 0 {
			break
		}
		nodes, truncated, err := lookup(ctx, sn.ID, query, remaining)
		if err != nil {
			return out, err
		}
		out.Scanned++
		out.Truncated = out.Truncated || truncated
		for _, node := range nodes {
			if node.Type != "file" {
				continue
			}
			if len(out.Versions) == vaulticVersionResultLimit {
				out.Truncated = true
				break
			}
			out.Versions = append(out.Versions, vaulticFileVersion{Snapshot: sn, Node: node})
		}
	}
	sort.SliceStable(out.Versions, func(i, j int) bool {
		a, b := out.Versions[i], out.Versions[j]
		if !a.Snapshot.Time.Equal(b.Snapshot.Time) {
			return a.Snapshot.Time.After(b.Snapshot.Time)
		}
		if a.Node.Path != b.Node.Path {
			return a.Node.Path < b.Node.Path
		}
		return a.Snapshot.ID < b.Snapshot.ID
	})
	out.Limited = out.Truncated || out.Start+out.Scanned < out.Total
	return out, ctx.Err()
}
