package main

import (
	"reflect"
	"testing"
)

func TestVaulticFileGroupsPreservePathHostAndExactVersion(t *testing.T) {
	makeVersion := func(id, host, file string) vaulticFileVersion {
		return vaulticFileVersion{Snapshot: vaulticSnapshot{ID: id, Hostname: host}, Node: vaulticSnapshotNode{Path: file, Type: "file"}}
	}
	versions := []vaulticFileVersion{
		makeVersion("latest", "pc", "/docs/report.pdf"),
		makeVersion("other-folder", "pc", "/archive/report.pdf"),
		makeVersion("other-host", "laptop", "/docs/report.pdf"),
		makeVersion("older", "pc", "/docs/report.pdf"),
		makeVersion("unknown-a", "", "/docs/report.pdf"),
		makeVersion("unknown-b", "", "/docs/report.pdf"),
	}
	groups := vaulticGroupFileVersions(versions)
	if len(groups) != 5 || !reflect.DeepEqual(groups[0].Indices, []int{0, 3}) {
		t.Fatalf("incorrect grouping: %+v", groups)
	}
	for i, g := range groups {
		for _, j := range g.Indices {
			if versions[j].Node.Path != g.Path || versions[j].Snapshot.Hostname != g.Host {
				t.Fatalf("group %d lost exact path/host", i)
			}
		}
	}
	if len(vaulticGroupFileVersions(nil)) != 0 {
		t.Fatal("empty results created a group")
	}
}
