package main

import "strings"

const vaulticProfileTagPrefix = "vaultic-profile:"

// The native restic tag records local profile membership for new backups.
// It is not authentication: other authorized repository writers can edit tags.
func vaulticProfileTag(id string) string {
	if !vaulticValidIdentity(id) {
		return ""
	}
	return vaulticProfileTagPrefix + id
}

// Legacy untagged snapshots and ambiguous tags are never inferred from paths.
func vaulticSnapshotOwnedBy(sn vaulticSnapshot, profileID string) bool {
	want := vaulticProfileTag(profileID)
	if want == "" {
		return false
	}
	count := 0
	for _, tag := range sn.Tags {
		if !strings.HasPrefix(tag, vaulticProfileTagPrefix) {
			continue
		}
		if tag != want {
			return false
		}
		count++
	}
	return count == 1
}
