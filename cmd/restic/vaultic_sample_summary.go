package main

import (
	"fmt"
	"time"
)

func vaulticSampleSummary(record vaulticRunRecord, found bool, loc *time.Location) string {
	if !found {
		return vaulticT("Aucun test enregistré pour cet instantané.")
	}
	at := record.Ended
	if at.IsZero() {
		at = record.Started
	}
	when := vaulticFormatMoment(at, loc)
	if record.Status == vaulticStatusSuccess && record.Trigger == vaulticTriggerVerification && record.Files == 1 && record.Bytes <= vaulticSampleMaxBytes {
		return fmt.Sprintf(vaulticT("1 fichier vérifié (%s) · %s"), vaulticBytes(record.Bytes), when)
	}
	status := record.Status
	if status == vaulticStatusSuccess {
		status = vaulticStatusInterrupted
	}
	return vaulticStatusLabel(status) + " · " + when
}
