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
	Versions []vaulticFileVersion
	Scanned  int
	Total    int
	Limited  bool
}

type vaulticVersionLookup func(context.Context, string, string, int) ([]vaulticSnapshotNode, bool, error)

func vaulticFindFileVersions(ctx context.Context, snapshots []vaulticSnapshot, query string, lookup vaulticVersionLookup) (vaulticVersionSearchResult, error) {
	out := vaulticVersionSearchResult{Total: len(snapshots)}
	query = strings.TrimSpace(query)
	if query == "" {
		return out, nil
	}
	ordered := append([]vaulticSnapshot(nil), snapshots...)
	sort.SliceStable(ordered, func(i, j int) bool { return ordered[i].Time.After(ordered[j].Time) })
	if len(ordered) > vaulticVersionSnapshotLimit {
		ordered = ordered[:vaulticVersionSnapshotLimit]
		out.Limited = true
	}
	for _, sn := range ordered {
		if err := ctx.Err(); err != nil {
			return out, err
		}
		remaining := vaulticVersionResultLimit - len(out.Versions)
		if remaining == 0 {
			out.Limited = true
			break
		}
		nodes, truncated, err := lookup(ctx, sn.ID, query, remaining)
		if err != nil {
			return out, err
		}
		out.Scanned++
		out.Limited = out.Limited || truncated
		for _, node := range nodes {
			if node.Type != "file" {
				continue
			}
			if len(out.Versions) == vaulticVersionResultLimit {
				out.Limited = true
				break
			}
			out.Versions = append(out.Versions, vaulticFileVersion{Snapshot: sn, Node: node})
		}
	}
	sort.SliceStable(out.Versions, func(i, j int) bool {
		a, b := out.Versions[i], out.Versions[j]
		if a.Node.Path != b.Node.Path {
			return a.Node.Path < b.Node.Path
		}
		return a.Snapshot.Time.After(b.Snapshot.Time)
	})
	return out, ctx.Err()
}
