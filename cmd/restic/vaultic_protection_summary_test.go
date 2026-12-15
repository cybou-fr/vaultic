package main

import "testing"

func TestVaulticProtectionCountsNeverTreatUnknownAsSuccess(t *testing.T) {
	var c vaulticProtectionCounts
	for _, state := range []vaulticProtectionState{
		vaulticProtectionRecorded, vaulticProtectionRecorded, vaulticProtectionRunning,
		vaulticProtectionUnconfigured, vaulticProtectionWaiting, vaulticProtectionUncertain,
		vaulticProtectionFailed, vaulticProtectionCancelled, vaulticProtectionStale,
		vaulticProtectionNoEvidence, vaulticProtectionState(100),
	} {
		c.add(state)
	}
	if c != (vaulticProtectionCounts{Total: 11, Recorded: 2, Running: 1, Review: 8}) {
		t.Fatalf("unexpected summary: %+v", c)
	}
}
