# Windows acceptance run · 13 December 2026

**Release blocked.** Clean main was current after `git pull --ff-only` at
`932eacd7803902cf4c11879719f0299a7e9cb92c`. Last application revision
`2e28ffcf54ef3d975f728197d13e1bd7a039e04b`. No publication or CI.
Windows build 26300.10253, 1920 × 1080, 96 system DPI, Go 1.27.4
windows/amd64, CGO_ENABLED=1, WinLibs GCC 13.2.0 x86_64 UCRT POSIX SEH,
Fyne 2.8.2. The compiler directory was added to PATH for these processes.

## Native observations

Local evidence directory `vaultic-ux-review-932eacd` in the session's
visualizations folder contains `index.html`, `baseline.tsv`, `final.tsv`,
the PNGs and logs. Keep local logs private. The gallery compares native
Fyne canvas captures from temporary Go overlays, without OS window chrome.
The overlays drove navigation and supplied language, synthetic paths and
isolated portable settings. The Settings log path was substituted for privacy.
The ordinary executable built by `py scripts/build.py` was launched separately.
An initial launcher resolved to dist instead of the isolated copy. That
window was closed without running a workflow. The absolute-path launch
was verified. Desktop capture of the latter was unreliable and excluded.

The matrix covers Overview, Backup, Restore, Activity, Repositories, Storage,
Integrity, Settings, Automation and Retention, FR/EN. Reviewed contact sheets
and enlarged selected cases. Baseline at 2743e23 and final at 2e28ffc each
have 160 verified PNGs, with 32 additional final focus captures. Example
paths are `baseline/restore-fr-1.0-min.png` and `final/restore-fr-1.0-min.png`.
Launch comparisons use a forced 1180 × 760 logical baseline and the actual
automatic launch size after repairs. Oversized forced windows at 2× had
black/cropped regions. Use final launch captures for screen fit.

| FYNE_SCALE request | Final FR Overview launch | Final minimum | Observed scale |
| --- | --- | --- | --- |
| 1.0 | 1180 × 760 | 656 × 381 | 1.0 |
| 1.25 | 1180 × 760 | 853 × 496 | 1.3 |
| 1.5 | 1180 × 760 | 984 × 572 | 1.5 |
| 2.0 | 1312 × 762 | 1312 × 762 | 2.0 |

Fyne rounds to tenths. Windows scaling remained at 100%. Actual Windows
125/150/200% acceptance and exact 125% rendering remain open.

* At minimum size, opening Restore inflated the French canvas from 656 × 381
  to 656 × 802. Activity required 656 × 592. Both now stay at 656 × 381.
  Restore groups actions, hides blank counts and scrolls. Source, history
  and snapshot lists reserve 144 logical pixels. Small viewports still
  require scrolling to reach rows and lower actions.
* The setup checklist pushed both Overview actions off screen. Moving it
  below the actions fixed that. A side-by-side trial widened French to 703
  pixels. Stacking the buttons and removing the generic subtitle restored
  the minimum width and kept both actions visible.
* Sidebar focus now follows navigation, and the helper checks the active
  page. Compare `launch/focus-fr-2.0-launch.png` with
  `final/focus-fr-2.0-launch.png`. The blue blend separates keyboard focus
  from aqua selection. Tests cover scrolling both ways and label contrast.
  Captures used FocusNext/FocusPrevious. Physical Tab/Shift+Tab traversal,
  nested dialogs and complete mouse-wheel testing remain open.
* Compare `before-fr/review.png` and `after-fr/review.png`. The review now
  resolves a relative portable destination and surfaces the password warning
  above the source list. Remote locations still use the sanitizer.

## Disposable recovery run

FR and EN passed on the revised review at a2c3970. The harness supplied the
source through the profile controller, invoked repository creation with a
test password and provided an empty directory in place of the folder picker.
It activated the actual confirmation buttons, searched for sample.txt,
selected the version, verified the exact backup ID in history, opened that
version and confirmed selective recovery. Both runs recovered exactly one
31-byte file with the same SHA-256 as the source,
`be97bd1e2cdbbacf366e0ade1916fefa09d20b38342d99479fcd1d5389903732`.
The first harness attempt expected an extra selection click. The explorer
already selected the file, so the retry used the existing selection.
See `after-fr/journey.txt` and `after-en/journey.txt`. Review capture to
evidence took 17.352 s and 17.165 s respectively, including scripted waits
and I/O. These timings do not measure user performance.

Participant acceptance is **BLOCKED**. No participants, help/error counts,
action counts or separate user/wait timings were measured. The full
busy/error/cancellation, long-path, replacement, retention and schedule
state matrix, fresh-install recovery, crash and installer checks remain open.

## Verification

* At 2e28ffc, `go test ./cmd/restic -run '^TestVaultic' -count=1 -json`
  passed in 130.878 s with 293 top-level passes and six opt-in skips
  (`stable.jsonl`). The matching `go test -race ./cmd/restic -run '^TestVaultic' -count=1`
  passed in 160.009 s (`race-final.log`). The clean portable build identifies
  2e28ffc. The last two UI commits were checked locally after the isolated
  release run was started. The release summary below applies to its export.
* Four skipped local tests passed separately with VAULTIC_SCREENSHOT_DIR,
  VAULTIC_ICON_DIR and VAULTIC_SOAK_MINUTES=1. See `opt-in.log`. The two
  test-driver exports and icon export are separate from native captures.
  The soak completed 42 backups, 10 restores, four forgets, four prunes
  and four checks in 95.42 s including settling. Goroutines rose from
  11 to 35 after settling, just below the test limit of 36. Handles went
  from 236 to 245 and heap from 46.6 to 13.0 MB. Longer testing remains
  warranted. The live backend round-trip and wrong-credential tests stayed
  skipped without provisioned disposable services.
* `go mod verify`, native build, English catalog tests and `go vet ./...`
  passed after repairs. The normalized format check went from 10 failures
  to zero in 153 files. Four Python script tests passed.
* Initial local test-driver diagnostics exposed two failures. Capture the
  sample folder ID from an open handle before restoring, because Windows
  Lstat can defer ID lookup until after directory replacement. Bind the
  stale-warning fixture to its profile and depot. Both native regressions
  passed. The sample cleanup check cannot exclude concurrent hostile changes.
* First `py scripts/check.py --release` failed on missing fixtures, absent
  Unix utilities, engine vet, race compilation during concurrent edits and
  vulnerability findings. An intermediate suite also read changed catalog
  sources against an older compiled table. See `release.log` and
  `final.jsonl`. Use the stable reruns for the application outcome.
* Repeated `py scripts/check.py --release` on a clean export of a2c3970
  with Git for Windows usr/bin and 74 missing testdata files supplied from
  the local restic 6aa3a516 archive. Only missing fixtures were added in
  that export. See `fixtures.txt` and `verification.log`. Module verification,
  format, both vet checks, Vaultic tests (160.4 s), race (184.5 s) and build
  passed. Full engine tests (191.6 s) and govulncheck (26.6 s) failed.
* TestCopy and TestRestorerLongPath failed restoring timestamps on the
  copied Users ancestor. Both passed with a dedicated temporary root.
  TestParseProvider and TestRestoreSecurityDescriptors still reported
  access denied, including cleanup of a test ACL fixture. See `metadata.log`.
  No permissions were changed to force success.
* govulncheck reported eight reachable findings, GO-2026-7052, GO-2026-7051,
  GO-2026-7049, GO-2026-7039, GO-2026-7038, GO-2026-7037, GO-2026-6974 and
  GO-2026-5932. The report identifies Go, x/net, OpenTelemetry and x/crypto.
  Toolchain and dependency remediation and a clean rescan are outstanding.
