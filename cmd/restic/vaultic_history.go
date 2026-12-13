package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"
)

const (
	vaulticTriggerManual       = "manual"
	vaulticTriggerScheduled    = "scheduled"
	vaulticTriggerRetention    = "retention"
	vaulticTriggerVerification = "verification"

	vaulticStatusSuccess     = "success"
	vaulticStatusFailure     = "failure"
	vaulticStatusCancelled   = "cancelled"
	vaulticStatusSkipped     = "skipped"
	vaulticStatusRunning     = "running"
	vaulticStatusInterrupted = "interrupted"

	vaulticHistoryLimit   = 300 // records kept in total
	vaulticSummaryLimit   = 200 // characters of an error summary
	vaulticHistoryVersion = 4
)

// vaulticRunRecord is one line of execution history. It never contains the
// repository password, cloud credentials or raw engine output: only fixed,
// French summaries and a short, sanitized error line.
type vaulticRunRecord struct {
	ID         string     `json:"id"`
	Profile    string     `json:"profile"`
	ProfileID  string     `json:"profile_id,omitempty"`
	DepotID    string     `json:"depot_id,omitempty"`
	ResticID   string     `json:"restic_id,omitempty"`
	Repository string     `json:"repository"` // display form, no credentials
	Trigger    string     `json:"trigger"`
	Status     string     `json:"status"`
	CatchUp    bool       `json:"catch_up,omitempty"`
	Slot       *time.Time `json:"slot,omitempty"`
	Started    time.Time  `json:"started"`
	Ended      time.Time  `json:"ended"`
	DurationMs int64      `json:"duration_ms"`
	Files      uint64     `json:"files,omitempty"`
	Bytes      uint64     `json:"bytes,omitempty"`
	SnapshotID string     `json:"snapshot_id,omitempty"`
	Summary    string     `json:"summary,omitempty"`
}

func (r vaulticRunRecord) Duration() time.Duration {
	return time.Duration(r.DurationMs) * time.Millisecond
}

func vaulticStatusLabel(status string) string {
	switch status {
	case vaulticStatusSuccess:
		return vaulticT("Réussie")
	case vaulticStatusFailure:
		return vaulticT("Échec")
	case vaulticStatusCancelled:
		return vaulticT("Annulée")
	case vaulticStatusSkipped:
		return vaulticT("Ignorée")
	case vaulticStatusRunning:
		return vaulticT("En cours")
	case vaulticStatusInterrupted:
		return vaulticT("Interrompue")
	}
	return vaulticT("Inconnue")
}

func vaulticTriggerLabel(trigger string) string {
	if trigger == vaulticTriggerScheduled {
		return vaulticT("Planifiée")
	}
	if trigger == vaulticTriggerRetention {
		return vaulticT("Conservation")
	}
	if trigger == vaulticTriggerVerification {
		return vaulticT("Test de restauration")
	}
	return vaulticT("Manuelle")
}

var (
	vaulticControlRe = regexp.MustCompile(`[\x00-\x1f\x7f]+`)
	vaulticSpaceRe   = regexp.MustCompile(`\s+`)
)

// vaulticSanitizeSummary reduces a diagnostic message to one short line that
// is safe to store and to show: secrets masked by redact, URLs without
// credentials or queries (the redactor strips them), control characters and
// layout removed, length bounded.
func vaulticSanitizeSummary(message string, redact func(string) string) string {
	if redact != nil {
		message = redact(message)
	}
	message = vaulticControlRe.ReplaceAllString(message, " ")
	message = vaulticSpaceRe.ReplaceAllString(strings.TrimSpace(message), " ")
	message = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, message)
	runes := []rune(message)
	if len(runes) > vaulticSummaryLimit {
		message = string(runes[:vaulticSummaryLimit-1]) + "…"
	}
	return message
}

// vaulticHistoryStore keeps the history in a small JSON file next to the
// settings. Writes are atomic (temporary file, flush, rename) and the file is
// bounded, so a crash never leaves a truncated history.
type vaulticHistoryStore struct {
	mu        sync.Mutex
	path      string
	limit     int
	records   []vaulticRunRecord
	loaded    bool
	loadBlock error
}

type vaulticHistoryFile struct {
	Version int                `json:"version"`
	Records []vaulticRunRecord `json:"records"`
}

func vaulticHistoryPath() string {
	return filepath.Join(filepath.Dir(vaulticSettingsPath()), "vaultic-history.json")
}

func newVaulticHistoryStore(path string) *vaulticHistoryStore {
	return &vaulticHistoryStore{path: path, limit: vaulticHistoryLimit}
}

func (h *vaulticHistoryStore) load() (err error) {
	if h.loaded {
		return h.loadBlock
	}
	h.loaded = true
	quarantined := false
	defer func() {
		if !quarantined {
			h.loadBlock = err
		}
	}()
	info, err := os.Lstat(h.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() > 8<<20 {
		return errors.New(vaulticT("Le fichier d'historique est inattendu et a été ignoré."))
	}
	raw, err := os.ReadFile(h.path)
	if err != nil {
		return err
	}
	var file vaulticHistoryFile
	if err := json.Unmarshal(raw, &file); err != nil {
		// A damaged history must not block backups: start afresh and keep the
		// damaged file aside for inspection.
		if moveErr := os.Rename(h.path, h.path+".damaged"); moveErr != nil {
			return errors.Join(err, moveErr)
		}
		// The invalid file has been preserved, so later writes are safe.
		quarantined = true
		return fmt.Errorf(vaulticT("Historique illisible, un nouvel historique a été créé : %w"), err)
	}
	if file.Version > vaulticHistoryVersion || file.Version < 0 {
		return fmt.Errorf(vaulticT("Version d’historique non prise en charge : %d"), file.Version)
	}
	for _, r := range file.Records {
		if r.Status == vaulticStatusRunning {
			r.Status = vaulticStatusInterrupted
			if r.Trigger == vaulticTriggerVerification {
				r.Summary = vaulticT("Test interrompu : résultat inconnu. Un dossier temporaire peut subsister.")
			} else {
				r.Summary = vaulticT("Sauvegarde interrompue ; vérifiez le résultat dans le dépôt.")
			}
		}
		r.Summary = vaulticSanitizeSummary(r.Summary, nil)
		h.records = append(h.records, r)
	}
	if len(h.records) > h.limit {
		h.records = h.records[len(h.records)-h.limit:]
	}
	return nil
}

// checkpoint replaces a run in place. Failed writes leave the previous
// in-memory record intact, matching the last completed write to disk.
func (h *vaulticHistoryStore) checkpoint(record vaulticRunRecord) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	_ = h.load()
	if h.loadBlock != nil {
		return h.loadBlock
	}
	record.Summary = vaulticSanitizeSummary(record.Summary, nil)
	previous := h.records
	h.records = append([]vaulticRunRecord(nil), previous...)
	replaced := false
	for i := range h.records {
		if h.records[i].ID == record.ID {
			h.records[i] = record
			replaced = true
			break
		}
	}
	if !replaced {
		h.records = append(h.records, record)
	}
	if len(h.records) > h.limit {
		h.records = h.records[len(h.records)-h.limit:]
	}
	if err := h.saveLocked(); err != nil {
		h.records = previous
		return err
	}
	return nil
}

func (h *vaulticHistoryStore) hasScheduledSlot(job vaulticJob) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	_ = h.load()
	for _, record := range h.records {
		// Preserve conservative suppression for legacy slots to avoid
		// replay after upgrade. Legacy rows are never positive backup evidence.
		sameProfile := record.Profile == job.Profile
		if record.ProfileID != "" || record.DepotID != "" {
			sameProfile = record.ProfileID == job.ProfileID && record.DepotID == job.DepotID &&
				(record.ResticID == "" || record.ResticID == job.ResticID)
		}
		if record.Trigger == job.Trigger && sameProfile &&
			record.Repository == vaulticSafeLocation(job.Repository) && record.Slot != nil && record.Slot.Equal(job.Slot) {
			return true
		}
	}
	return false
}

// Load reads the history from disk (once).
func (h *vaulticHistoryStore) Load() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.load()
}

func (h *vaulticHistoryStore) saveLocked() error {
	data, err := json.MarshalIndent(vaulticHistoryFile{Version: vaulticHistoryVersion, Records: h.records}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(h.path), 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(h.path), ".vaultic-history-*")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	if err = f.Chmod(0o600); err == nil {
		_, err = f.Write(data)
	}
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	return os.Rename(name, h.path)
}

// Append adds a record, trims the history to its limit and saves atomically.
// A failed write leaves the previous in-memory history intact.
func (h *vaulticHistoryStore) Append(r vaulticRunRecord) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	loadErr := h.load()
	if h.loadBlock != nil {
		return h.loadBlock
	}
	r.Summary = vaulticSanitizeSummary(r.Summary, nil)
	previous := h.records
	h.records = append([]vaulticRunRecord(nil), previous...)
	h.records = append(h.records, r)
	if len(h.records) > h.limit {
		h.records = h.records[len(h.records)-h.limit:]
	}
	if err := h.saveLocked(); err != nil {
		h.records = previous
		return err
	}
	return loadErr
}

// Recent returns up to n records for a profile (all profiles when empty),
// newest first.
func (h *vaulticHistoryStore) Recent(profile string, n int) []vaulticRunRecord {
	h.mu.Lock()
	defer h.mu.Unlock()
	_ = h.load()
	var out []vaulticRunRecord
	for i := len(h.records) - 1; i >= 0 && len(out) < n; i-- {
		if profile == "" || h.records[i].Profile == profile {
			out = append(out, h.records[i])
		}
	}
	return out
}

// vaulticConfirmedBackup excludes maintenance records and unconfirmed snapshots.
// Older history may not contain a trigger, but must contain a snapshot ID.
func vaulticConfirmedBackup(r vaulticRunRecord) bool {
	return r.Status == vaulticStatusSuccess && vaulticBackupTrigger(r.Trigger) && r.SnapshotID != ""
}

// LastSuccess returns the latest confirmed backup of a profile.
func (h *vaulticHistoryStore) LastSuccess(profile string) (vaulticRunRecord, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	_ = h.load()
	for i := len(h.records) - 1; i >= 0; i-- {
		if h.records[i].Profile == profile && vaulticConfirmedBackup(h.records[i]) {
			return h.records[i], true
		}
	}
	return vaulticRunRecord{}, false
}

// Len is the number of stored records.
func (h *vaulticHistoryStore) Len() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	_ = h.load()
	return len(h.records)
}

// RenameProfile keeps the history attached to a renamed profile.
func (h *vaulticHistoryStore) RenameProfile(oldName, newName string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if err := h.load(); err != nil {
		return err
	}
	previous := h.records
	next := append([]vaulticRunRecord(nil), previous...)
	changed := false
	for i := range next {
		if next[i].Profile == oldName {
			next[i].Profile = newName
			changed = true
		}
	}
	if !changed {
		return nil
	}
	h.records = next
	if err := h.saveLocked(); err != nil {
		h.records = previous
		return err
	}
	return nil
}

// LastSuccessForRepository only treats backups in the requested repository as
// evidence of protection. Switching the active repository must never reuse the
// success of another repository with the same profile name.
func (h *vaulticHistoryStore) LastSuccessForRepository(profile, repository string) (vaulticRunRecord, bool) {
	if repository == "" {
		return vaulticRunRecord{}, false
	}
	wanted := vaulticSafeLocation(repository)
	h.mu.Lock()
	defer h.mu.Unlock()
	_ = h.load()
	for i := len(h.records) - 1; i >= 0; i-- {
		r := h.records[i]
		if r.Profile == profile && r.Repository == wanted && vaulticConfirmedBackup(r) {
			return r, true
		}
	}
	return vaulticRunRecord{}, false
}

// RecentForRepository shows only records for the requested profile and storage.
// Legacy records without a repository are intentionally not attributed.
func (h *vaulticHistoryStore) RecentForRepository(profile, repository string, n int) []vaulticRunRecord {
	if repository == "" || n <= 0 {
		return nil
	}
	wanted := vaulticSafeLocation(repository)
	h.mu.Lock()
	defer h.mu.Unlock()
	_ = h.load()
	out := make([]vaulticRunRecord, 0, min(n, len(h.records)))
	for i := len(h.records) - 1; i >= 0 && len(out) < n; i-- {
		r := h.records[i]
		if r.Profile == profile && r.Repository == wanted {
			out = append(out, r)
		}
	}
	return out
}

// Current evidence is tied to both local configuration IDs. Legacy rows remain
// available in the global activity history, but cannot prove a new profile's
// backup or a re-created depot's protection. This does not establish native
// restic repository identity or current snapshot availability.
func (h *vaulticHistoryStore) RecentForIdentity(profileID, depotID string, n int, nativeID ...string) []vaulticRunRecord {
	if !vaulticValidIdentity(profileID) || !vaulticValidIdentity(depotID) || n <= 0 ||
		len(nativeID) > 1 || (len(nativeID) == 1 && !vaulticValidResticID(nativeID[0])) {
		return nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	_ = h.load()
	var out []vaulticRunRecord
	for i := len(h.records) - 1; i >= 0 && len(out) < n; i-- {
		r := h.records[i]
		if r.ProfileID == profileID && r.DepotID == depotID &&
			(len(nativeID) == 0 || r.ResticID == nativeID[0]) {
			out = append(out, r)
		}
	}
	return out
}

func (h *vaulticHistoryStore) LastSuccessForIdentity(profileID, depotID string, nativeID ...string) (vaulticRunRecord, bool) {
	for _, r := range h.RecentForIdentity(profileID, depotID, vaulticHistoryLimit, nativeID...) {
		if vaulticConfirmedBackup(r) {
			return r, true
		}
	}
	return vaulticRunRecord{}, false
}

// Only known backup triggers (including legacy empty trigger) count as
// backup attempts or successful backup evidence.
func vaulticBackupTrigger(trigger string) bool {
	return trigger == "" || trigger == vaulticTriggerManual || trigger == vaulticTriggerScheduled
}

func (h *vaulticHistoryStore) LastSampleForSnapshot(depotID, nativeID, snapshotID string) (vaulticRunRecord, bool) {
	if !vaulticValidIdentity(depotID) || !vaulticValidResticID(nativeID) || !vaulticFullSnapshotID.MatchString(snapshotID) {
		return vaulticRunRecord{}, false
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	_ = h.load()
	for i := len(h.records) - 1; i >= 0; i-- {
		r := h.records[i]
		if r.Trigger == vaulticTriggerVerification && r.DepotID == depotID &&
			r.ResticID == nativeID && r.SnapshotID == snapshotID {
			return r, true
		}
	}
	return vaulticRunRecord{}, false
}
