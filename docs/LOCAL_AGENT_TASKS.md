# Vaultic — local engineering and UX handoff

## Objective

Finish the reliability milestone for the next beta and make Vaultic understandable to
non-specialist users. Work on main only. No CI, GitHub Actions, forced pushes,
mandatory server or telemetry. Keep Go, Fyne and the embedded restic engine.
Preserve existing repository compatibility, French and English localization,
and explicit confirmation of destructive actions. Never use real user backups
for tests. Publication requires owner approval.

Recent work: 8de01aa, c13e0b6, c1c8095, de22bf2 and the following handoff commit.
Verify the current HEAD; do not redo these changes. The remote editor verified
only isolated Go behavior using stubs and could not clone or compile the full
repository. Native application and integrated tests are mandatory before any release.

## Latest remote implementation (12 December 2026)

The following changes are already on main; do not implement them again:

- `e42df50`: retention confirmation revalidates the live preview, policy,
  profile and repository before deletion.
- `72f6918`: per-profile Overview cards, last backup evidence versus latest
  attempt, next schedule, persistence warning and reordered navigation.
- `02e8e83`: explicit schedule destination change with consent invalidation
  when the proposed active repository changes.
- `d16eb8f`: Overview password focus and source-tab navigation, prioritized
  selective restoration and repository-bound full-restore confirmation.
- `c5693c3`: `scripts/check.py --full-engine` and `--release` modes.
  Release mode rejects headless/cross-target configurations and requires
  full engine tests, race, build and vulnerability scan.
- `896c330`: retention preview/deletion and prune verify the captured engine
  repository; the prune confirmation displays the target.
- `2daee68`: profile edit dialogs reject stale contexts and busy operations;
  successful source edits invalidate dependent retention and schedule views.
- `34d8fdc`: direct navigation from Overview profile cards; show manual
  profile/repository context before backup and prioritize persistence warnings.

The exact committed Python verification script and its unit test file were
copied into a Linux environment and their Git blob hashes checked. All four
unit tests passed; the actual release invocation with CGO_ENABLED=0 refused
to proceed. The exact Overview source and test files also passed two isolated
Go 1.23.2 tests using stubs for history/localization, with no gofmt differences.
These are not full-repository results.

These are remote source edits, not verified native builds. First run gofmt
on the modified Go files (especially the English catalog), the localization
tests, all Vaultic regressions and `py -m unittest discover -s scripts -p test_check.py`.
Then run `py scripts/check.py --release` in the native Windows environment.
Do not declare the release ready before the required manual acceptance.

UX next: capture real native screenshots, validate wrapping/spacing at minimum
window size and display scaling, including long profile names and repository
addresses. Verify direct profile-card navigation and the busy state. Make the
first-run repository setup more discoverable, show actual restore completion
evidence, add actionable failure summaries and a filterable activity history.
Verify that explicit schedule destination consent resets on target changes,
and that stale file pickers cannot edit another profile. Preserve the existing
safe restore and retention behavior. The new Overview cards are not proof
that a snapshot still exists or that restoration was verified.

## Third implementation increment — everyday UX

The following new commits are already in main. Do not duplicate them.

- `85082c9`: searchable loaded snapshot metadata (host/date/path/ID),
  distinct no-match state, count and explicit repository context; filtering
  clears the old selection and comparisons use the full loaded list.
- `d5cae56`: global persisted backup/retention activity with text and outcome
  filters, selected details, and a separate technical session log.
- `acea727`: manual backup target shown explicitly; advanced profile controls
  folded away; no empty active-repository panel on first setup; restore CTA
  guides missing repository/password; separate Overview repository widget;
  encryption-password recovery warning.
- `52efd2f`: successful selective/full restore offers opening the destination;
  comparison uses the originally captured repository; activity gives advice
  based on actual outcomes, not guessed causes.
- The following documentation/layout commit collapses restore details and
  comparison so the timeline gets more space, and labels activity scope
  accurately. Restore outcomes are not yet persisted in the activity history.

Verification performed in this chat: two isolated Go 1.23.2 tests of the
copied pure snapshot and activity filtering functions passed (12 table
cases, with minimal data/localization stubs). This is not a full package
test. Full repository clone and native Fyne build unavailable in this
environment (GitHub DNS blocked, required Go 1.26 toolchain unavailable).
All UI regression tests are added but not executed here.

### Native acceptance for this increment

1. Run gofmt on all modified Go files, catalog coverage/stale-key checks,
   then the full Vaultic suite. Fix any integration or compilation errors.
2. Open Restore with no repository, with no password, and with a connected
   repository. Verify contextual navigation/focus without an automatic
   network request. Load snapshots, filter by path/date/host/ID, select a
   filtered row, clear filters and switch repositories. Confirm the
   selected snapshot ID is always correct and comparison still offers all
   loaded snapshots.
3. Activity: verify mixed profiles, interrupted/skipped/failure/success,
   filtering, unchanged refresh and details, and that clearing the session
   log does not delete persisted history. Verify localization and long
   repository paths; the activity page currently includes only backups
   and retention, not restores.
4. Restore a harmless synthetic file and a complete disposable snapshot.
   Confirm the open-folder action appears only after engine success; verify
   the folder opens on Windows, and no completion action appears on error
   or cancellation. Opening a folder is not verification of future
   recoverability. Test the comparison dialog after repository changes.
5. Native layout: first launch, backup sources, Restore and Activity at
   minimum window and 100/125/150/200% DPI, French and English. Ensure the
   actual list remains visible and the folded advanced panels are accessible.
   Capture before/after screenshots. Improve scrolling/layout as necessary.
6. Next UX work: persistent, typed restore/verification outcomes (without
   counting restore as backup evidence); compact protection status with
   explicit recency and uncertainty; first-backup walkthrough with resume;
   meaningful structured error categories; accessible empty/loading states.
   Do not design new decorative components before validating the real UI.

## P0 — Native toolchain and current baseline

1. Inspect git status, HEAD, go version, go env, C toolchain and existing
   repository instructions. Preserve unrelated work. Obtain approval for any
   new external download required by project policy.
2. Remove test-driver settings (CGO_ENABLED=0, GOFLAGS=-tags=ci) from native
   release environment. Find/install an approved compatible Windows C compiler.
3. Run gofmt on changed Go files, including English catalog alignment. Run
   py scripts/check.py, go mod verify, go test -race ./cmd/restic -run "^TestVaultic"
   -count=1, py scripts/build.py and start the executable.
4. Execute the new regression tests by name; confirm the entire Vaultic suite
   passes. Review all failures, including legacy tests that intentionally
   constructed synthetic successful records without snapshot IDs. Do not
   weaken the production requirement for confirmed backup evidence.
5. Inspect current govulncheck output for native and headless configurations.
   Record vulnerability ID, module/version, reachable call stack, fix and
   actual release applicability. Remediate reachable release blockers.

## P0 — Complete crash recovery and identities

- Keep the existing running/final checkpoint and terminal-skip ordering.
  Verify recovery information cannot be evicted by the 300-record history
  limit. Maintain reconciliation metadata separately if needed.
- Ensure recovery of unresolved slot-persistence errors is durable and not
  lost when an unrelated operation succeeds. Distinguish pending credential
  waits from terminal skips. Bound persistence-failure retry frequency.
- Exercise real process termination with subprocess barriers at before
  checkpoint, after checkpoint, during repository writes, after snapshot
  creation, after final history and before schedule persistence. Do not
  guarantee exactly-once or claim that interrupted means no snapshot exists.
- Investigate cancellation before worker initialization and shutdown waiting
  for a worker that needs fyne.DoAndWait; use deterministic tests.
- Introduce stable profile and configured-repository identifiers with a
  versioned migration, preserving existing settings. Never use display
  names or editable URLs as sole identity. Distinguish an address edit from
  a replacement of the actual restic repository using its verified ID.
- Correct retention ownership with stable profile tags on new snapshots.
  Reproduce two profiles with identical source paths and different exclusions.
  Never automatically attribute legacy/foreign untagged snapshots to a
  profile. Keep preview, revalidation, explicit confirmation and separate
  prune. Test profile rename, duplicate and delete/recreate.
- Complete credential lifecycle tests: real OS-store deletion failure,
  settings failure after deletion, failed rollback when enabling remembering,
  unavailable credential store, inactive scheduled target, stale credential
  references, changed address and forgotten repository with dependent
  schedules. A failed operation must not produce a success message.
- Use synthetic secrets to test raw and encoded credential leakage in all
  settings, logs, history, reports and UI errors.

## P0 — Restore safety and integrity

Reproduce path-containment risks before altering upstream code. Test empty
target validation, reparse points, junctions, target substitution, symlinks,
reserved names, case/Unicode collisions, target/repository overlap, write
failures, cancellation and insufficient space. Keep the existing safe
restore-to-empty-directory default. Test with disposable repositories only.

Extend fault injection beyond pack writes: read, index, snapshot commit,
network interruptions, cancelled upload/restore, disk full and maintenance.
Check previously valid snapshots byte-for-byte, source integrity, repository
checks and truthful reporting. Use a disposable device for physical unplug
tests; never disconnect real backups or production storage.

## P1 — Lifecycle, upstream, transport and distribution

- Share operation lifecycle mechanisms gradually. Keep one engine operation
  at a time; reject stale progress callbacks. Verify cancellation/shutdown
  in real UI and ensure no UI-thread deadlock. Use typed results.
- Restore missing upstream fixtures where permitted. Compare full go vet
  and go test with the official restic revision using the same toolchain.
  Classify upstream failures individually and correct Vaultic regressions.
  Add explicit full-engine and release modes to the local check script.
- Verify restic interoperability in both directions with an official
  approved binary: init, backup, read, restore, check, Unicode and tags.
- Bound probe goroutines when backend ignores cancellation. Unify TLS
  policy, support private CA securely; never bypass certificate verification.
- Test SFTP, GCS emulator, TLS REST, existing S3/REST/Azure emulators and
  interruptions. Distinguish emulator from real cloud results.
- Native long-running scheduler/tray soak: multiple profiles/depositories,
  cancellation, sleep/wake, DST, clock rollback, idle CPU, heap, handles
  and goroutines. Record actual completed run lengths.
- Test clean Windows install, upgrade from 0.6.0-beta, portable drive-letter
  changes, credentials, autostart, uninstall, license files and hashes.
  No claim of signing or SmartScreen verification without actual evidence.

## UX — Make protection understandable

Keep the existing Fyne visual language (dark midnight surfaces, aqua accent),
but prioritize clarity over decoration. No engine rewrite or mock-only UI.
First launch now opens Overview, with a contextual action: configure storage,
add sources, enter password, or start a backup. Verify these states in the
native application, including an edited password and switched profile/repo.

### UX-01 — Overview / protection

Build a protection-centered summary showing every profile with its intended
repository, last confirmed backup, last attempt and next schedule. Distinguish
configured, running, overdue, waiting, failed, interrupted, incomplete and
no evidence. A successful retention or connection probe is not backup evidence.
A historic successful backup does not prove a snapshot still exists: distinguish
last recorded backup from currently verified snapshot and restore evidence.
Never show a global healthy state solely because a repository is connected.

Use one primary action and secondary contextual actions. Make active profile
and destination unambiguous. Surface persistence warnings on Overview, not
just the automation page. Avoid showing a password or endpoint credentials.

### UX-02 — First backup flow

Guide 1) destination, 2) source folders/files, 3) repository password,
4) review, 5) backup, 6) result and restore verification. Reuse existing
controllers. Let the user resume setup and recover from a failed step without
losing input. Explain where the data goes, password loss consequences and
that scheduling requires the Vaultic process to run. No automatic backup
until the user explicitly starts it.

### UX-03 — Restore flow

Make Restore a clearly named navigation entry (not hidden under technical
terminology). Guide snapshot selection, file selection, safe empty destination,
review, progress and result. Show what was and was not restored. Offer
opening the restored folder after confirmed completion. No original-location
overwrite or automatic deletion in this milestone.

### UX-04 — Profiles and scheduling

Clearly distinguish manual target from pinned schedule target. Show pending,
blocked or overdue state and one meaningful remedy. Do not silently redirect
when a repository is edited or forgotten. Show schedule/credential dependencies
before the user removes a configuration. A profile list should support finding
and editing a profile without unnecessary dialogs.

### UX-05 — Information architecture and visual verification

Keep protection, backup, restore, repositories, activity and settings easy
to find. Group integrity/storage maintenance under advanced operations without
removing existing capabilities. Use distinct icons and consistent button
hierarchy; destructive actions must not resemble primary backup actions.
Use readable wrapped labels, consistent spacing, accessible focus and status
text (not color alone). Keep French and English equally usable.

Capture actual native screenshots before and after changes at 100%, 125%,
150% and 200% Windows display scaling and at the minimum supported window
size. Test keyboard-only navigation, focus visibility, resize, long paths,
French/English text, busy state, cancellation, empty/failure/interruption
states. Inspect the screenshots visually; do not treat headless rendering
as native evidence. Prefer reusable Fyne components and actual working
interactions rather than a sweeping visual rewrite.

### UX acceptance scenarios

A new user can configure and launch a first backup without consulting docs;
a returning user can identify last recorded protection and upcoming jobs;
a failed backup has a useful next action; a user can restore a selected file
without risking an overwrite. Verify the four journeys manually with native
screenshots and regression tests where feasible.

## Execution and reporting

Begin with toolchain, formatting, new regressions and vulnerability triage.
Then implement remaining P0 issues and UX Overview/first-backup/restore
improvements in small tested commits. Continue independent work when hardware
or downloads block a task. Update TEST_MATRIX.md and ROADMAP.md with actual
evidence. Do not repeat the audit instead of implementing fixes. Report
starting/final SHA, commits, commands, PASS/FAIL/SKIP/BLOCKED, concrete
screenshots, remaining risks and release readiness. Do not publish a release.

## Next iteration: UX acceptance

Follow [UX_ACCEPTANCE.md](UX_ACCEPTANCE.md). Establish the native baseline and
record observed failures first. Then implement the file-first recovery and
protection-evidence improvements in small tested increments, subject to the
stable identity and safety dependencies. Proposed thresholds are not results.


## First file-first recovery and protection increment — 13 December 2026

Implemented in main:

- `0d35086`: file-version search orchestration and UI; explicit selection,
  full snapshot ID and existing safe selective restore flow.
- `c5724a7`: typed recorded-evidence states for each protection profile.
- `f076840`: direct file search without a prior snapshot list; the user
  explicitly starts the operation, then Vaultic reads current metadata.

The initial search is scoped to one configured repository, up to 10 newest
snapshots and 200 returned file-version rows. A 45-second context deadline
covers metadata and search; timely termination still depends on the backend
honouring cancellation. Search is partial when limits are reached. Errors
and cancellation are not presented as complete results. No persistent index
or cross-repository access. Results identify a path, snapshot and host; no
automatic restore. The existing empty-directory and confirmation rules
remain in force. Repository address checks do not replace native repository
identity verification.

Four isolated Go 1.23.2 tests passed, including 11 protection-state
subtests. Git blob hashes of the two logic files and two tests matched
the copies executed locally. Snapshot and history models/localization
were stubbed; neither Fyne nor the embedded engine ran. Native build
and integrated tests remain blocked in the remote environment because
Go 1.26 is unavailable and GitHub DNS fails. New catalog keys were
checked for duplicates; full catalog coverage and formatting remain local tasks.

Next native acceptance: build current main; test direct search with no
prior snapshot load, empty repository, same name in different paths/hosts,
multiple file versions, long paths, 11+ snapshots, 200+ results, no matches,
timeout/cancellation, switching repositories before opening a result, and
byte-for-byte restoration from the exact selected snapshot. Test profile
states after failure, skipped run, interruption and history-write errors.
Confirm no success label implies verified restore. Use disposable data only.

Next implementation: stable identities and durable typed recovery evidence;
then first-run walkthrough and real native visual/usability tests.
Do not declare a release or claim full coverage from these isolated checks.


## Identity and safe retention increment — 13 December 2026

Implemented in main:

- `3d3c8c1`: settings schema version 1 and independent 128-bit random local
  profile/depot IDs; retain IDs across rename and save, assign new identities
  for new entries and changed depot addresses; reject duplicate/malformed
  IDs and unsupported settings versions.
- `b42055f`: new manual/scheduled GUI backups carry native restic profile
  tags. Tag-aware parent selection keeps profiles distinct. Failed settings
  migration never supplies ownership IDs.
- `6092f58`: retention requires an unambiguous exact profile tag in addition
  to matching host and sources. Bind preview fingerprint to the profile ID.
  Untagged legacy and conflicting/foreign-profile snapshots are excluded.
  Tags are metadata, not authentication or physical repository identity.
- `d59ce04`: history schema version 2; new run checkpoints and results store
  profile/depot IDs. Legacy history remains readable without being positive
  evidence for a new identity. Keep conservative legacy slot suppression.
- `89b7771`: Overview and Automation read the current local ID pair, maintain
  historical labels and explain evidence limitations. Runtime slot state
  follows profile IDs, not mutable profile names.
- `109df24`: added identity, slot and disposable restic regression scenarios,
  including identical source paths in distinct profiles and legacy snapshots.

Evidence: copied four current logic/test files into Linux Go 1.23.2,
verified their Git blob hashes and ran `GO111MODULE=off go test -race -count=1 .`
with minimal configuration/snapshot/localization stubs. Four test functions
passed, including seven ownership subtests; all four files were formatted.
These are not full-package or embedded-engine tests. New history,
configuration persistence, scheduler and real-repository integration tests
were added but have not run here. Native Go 1.26 and GitHub checkout remain
unavailable in this environment.

### Required next steps

- Native acceptance of the entire current main before further release work.
- Back up synthetic version-0 settings and version-1 history, upgrade,
  rename/duplicate/delete/re-create profiles and repositories, restart, and
  verify the original IDs are preserved and replacements receive new IDs.
  Confirm failed migration leaves original disk files intact.
- Execute the real restic tests, check actual native tags and unchanged
  untagged/other-profile snapshots, restore remaining snapshots byte-for-byte.
  Validate all updated retention signatures and localization coverage.
- Store and compare the native restic configuration ID obtained after
  authenticated open. Local depot IDs alone cannot detect another physical
  repository replacing the same endpoint. Pin schedules to both configured
  identity and verified native identity, require explicit rebind if forgotten
  or replaced, and handle recovery slot metadata independently of the display
  history cap. These are still open, not solved by this increment.
- Persist typed restore/verification outcomes keyed to native repository and
  exact snapshot identity. Then implement a bounded, explicitly requested
  sample restore with verification and safe cleanup in an owned temporary
  directory. Do not equate tags, successful backup records or a successful
  connection with verified recoverability.
- Native UX and usability acceptance remain mandatory. No release without
  owner approval.


## Authenticated repository binding — 13 December 2026

Implemented in main:

- `400938b`: optional authenticated config-ID validator in the embedded
  engine's OpenRepository path, before returning the opened repository to
  the command. The standalone CLI does not set the validator.
- `cf1ab7d`: explicit authenticated create/connect/test establishes the
  native ID and saves it; a mismatch cannot silently replace the binding.
  GUI engine opens and backup jobs use the captured expected identity.
- `2a2fb7c`: schedules carry local and native target IDs. Missing or
  replacement bindings do not launch or consume slots automatically.
- `65b46d3`: guide the user to verify an unbound target; show pending
  schedule confirmation, including the same address; reset consent when
  the candidate identity changes.
- `77d20d0`: live backup evidence requires the profile, configured depot
  and native restic ID. Earlier history remains in Activity, not positive
  evidence for a new binding.
- `17d11ca`: settings schema 2/history schema 3; disposable two-repository
  test for listing, backup and restore with identical passwords but
  distinct config IDs; mismatch text describes access refusal.

The native ID is authenticated repository configuration metadata, not
physical disk identity. An exact repository clone can have the same ID.
No claim of protection against malicious authorized writers, arbitrary
storage replacement during an already-open operation, or complete
backend verification. This changes the embedded open boundary; audit
every engine entry point in integrated tests.

Migration is intentionally conservative: existing depots require an
explicit password-verified connection; existing schedules require explicit
destination confirmation, even when the address did not change.
Do not auto-adopt legacy identity or restore history. If a truly different
repository is to be used, forget the old configured entry without deleting
remote data, register the new one and explicitly rebind the schedule.

Evidence: copied native identity helper/test and existing local identity
helper into isolated Go 1.23.2 with minimal settings/schedule/localization
stubs. The exact final native helper and test Git blobs
`f14a57885bf0f35a4a8b847d5631c532d6b76091` and
`1c12bb9b320f38be2408cde290cf3a562edd8c32` matched. Two test functions
passed with race detector (eight native identity subtests and explicit
schedule-binding scenarios). No full restic/Fyne execution. The native
toolchain is still unavailable and GitHub DNS fails in the execution
environment.

### Local acceptance before recovery verification

1. Build, gofmt, verify catalogs, run full current main regressions and
   the release check. Fix integration/compilation failures before more UI
   changes.
2. Upgrade a disposable schema-0/1 settings and history fixture. Verify
   no silent rewrite of unsupported versions, no accidental launch of
   unbound schedules, explicit same-address confirmation after successful
   password check, failed persistence and cancellation. Check both locales.
3. Run TestVaulticNativeIdentityBlocksDifferentRepositoryWithSamePassword
   and extend it to forget/prune/check/search and backend emulator coverage.
   Test backend replacement, password failure, persistence failure, restart,
   and same-ID clone limitations; CLI interoperability without validator.
4. Verify Overview and Automation show no positive backup evidence from
   old rows without native identity; history is still visible globally.
5. Next: typed, persisted sample recovery evidence scoped to exact native
   repository/snapshot ID; bounded verified sample restore in an owned
   temporary directory and safe cleanup. Then guided first backup and
   native visual/usability acceptance. Do not claim recoverability solely
   from identity, tags or successful backup records.


## Scoped recovery verification — 13 December 2026

Implemented in main:

- `d2cf766`: reuse restic RestoreTo and VerifyFiles under one read lock.
  Require a full snapshot ID, exactly one ordinary file, authoritative
  snapshot size no more than 64 MiB, and exactly one verified file. Use
  a newly created temporary directory; fail the test on cleanup error or
  detected directory replacement. The ordinary restore path is unchanged.
- `f93246f`: explicit test action on a historical file-version result.
  Capture local/native repository identity, require confirmation and use
  a two-minute context deadline (backend cancellation is cooperative).
  Checkpoint running and terminal outcomes in history schema 4. Persist
  scope and fixed summary, not the selected path or raw diagnostic.
  Verification is a separate operation type, never backup evidence.
- `9e03ebb`: Overview shows the latest recorded test of the exact last
  successful backup snapshot, with file count, size and date; a later
  failure/interruption is not hidden by earlier success. Activity displays
  test records and full snapshot ID. Add history and real-restic regression
  scenarios.

Evidence: executed the exact committed temporary-directory helper and
test files (Git blobs d266f1078b21046b49cd5d185ed440a41104a61c and
0c4cf2c6b04b0302dae8659192e7453ebdb0639a) with a localization stub,
Go 1.23.2 Linux, GO111MODULE=off GOTOOLCHAIN=local go test -race -v -count=1.
Both tests passed: success/error cleanup, preservation of a neighboring
file, and refusal to delete a detected replacement. gofmt reported no
changes for those two files. No actual restic verification or native
Fyne test was executed here.

Limits: a successful test concerns one file at the recorded date, not
the entire backup, current snapshot existence or disaster recovery.
A hard process kill can leave plaintext temporary files. Normal deletion
is not secure erasure. The path identity check is not a complete defense
against a hostile local process racing directory replacement; Windows
ACLs, reparse points, cleanup of read-only files, parent replacement and
crash cleanup require native testing. Do not silently clean arbitrary
folders by name. History remains bounded to 300 records; no durable
independent recovery journal yet. No background or automatic sample
restores in this increment.

### Native acceptance

Build current main and run full checks. Test correct and wrong native
repository ID, zero-byte and nonempty files, exact version, missing file,
oversize metadata, cancellation, deadline, read errors, verification
failure, history write failure, read-only cleanup, and a real process
kill. Run TestVaulticSampleRestoreVerifiesExactFile and
TestVaulticSampleEvidenceIsScopedAndNeverBackupEvidence. Check FR/EN
labels and actual restore-test UI at multiple DPI scales. Verify current
snapshot selection, no source changes, no persisted file path, no
backup evidence from verification, and no success on failed cleanup.
Only use disposable repositories and synthetic files. Confirm the
existing scheduler crash and retention regression suites still pass.

Next: native baseline repair and Smart Onboarding; improve recovery
verification only after the integrated engine/cleanup behavior is proven.
No release without approval.


## Guided first backup — 13 December 2026

Implemented in main:

- `e14648c`: the Overview guides the current profile through choosing
  sources, selecting a destination, entering the password/confirming the
  authenticated repository binding, and reviewing the first manual backup.
  The guide derives its state from current settings and scoped backup
  history, rather than a separate persisted wizard flag. It reuses existing
  source/repository controllers and does not store passwords or enable
  schedules. A review displays sources, exclusions and safe destination.
  The final confirmation checks the current profile, both repository IDs,
  sources, exclusions, credential presence and busy state again.
- `3b78b74`: explicit Continue setup links in source and repository
  configuration return to the top of Overview. Guide actions disappear
  once matching backup history is available. The separate manual backup
  workflow is retained for experienced users.

Verification: two exact committed files (vaultic_onboarding.go blob
b6f1df6cf270ae126838657b85b10d255710c6ee and vaultic_onboarding_test.go
blob 9ccee45a59d27e296563cfc90313ad547c1ce831) were copied and hashes
verified in the Linux container. Go 1.23.2,
GO111MODULE=off GOTOOLCHAIN=local go test -race -v -count=1 . passed
both test functions (10 progress transitions, 8 changed-review cases
plus unchanged review). gofmt -l reported no changes for those two files.
No Fyne or actual backup engine was linked or executed. Repository clone
remains blocked by DNS and required Go 1.26 is not installed here.

The guide is integrated into the existing Overview rather than a separate
modal wizard. A successful scoped backup record is historical evidence,
not proof that all currently selected sources are covered, that a repository
is reachable now, or that restoration is verified. A later source edit
does not by itself reset historical backup evidence. No automatic backup
is triggered by the guide, including at the last step. Existing previously
configured schedules are not changed by it.

### Native acceptance and visual quality gate

Before adding more functionality or publishing a release, the local agent
must compile current main and repair integration regressions, run full
formatting/localization checks, targeted GUI tests, restic integration,
native race/security/release checks, then record actual native screenshots.

Test the guide with fresh settings, sources-first and repository-first
configuration, create/connect existing repository, missing/wrong password,
failed connection/persistence, return links, restart mid-setup, cancel
review, changed sources/exclusions/destination/profile while confirmation
is open, busy engine, failed/cancelled first backup, successful first
backup and later password wipe. Test French and English. Ensure sources
and credentials are never silently changed or stored by the guide. Check
that an existing user can still restore without completing the guide.

Visual review: use synthetic data only; capture Overview, first backup,
Repositories, Restore, Activity and verification screens at 100/125/150/200%
DPI and minimum supported window size. Check clipping, wrapping, keyboard
focus, scroll reachability, state contrast and visible primary actions.
Use observed screenshots and scenario timings to prioritize changes;
do not infer visual quality from the source or chat mockups. Test
usability with at least five consenting participants and report raw
completion/action/time/error counts against the UX acceptance contract.
No release before native and safety gates are satisfied.


## Visual refinement and native review handoff — 13 December 2026

`662c364` moves secondary metadata behind a technical disclosure, keeps
Restore in the primary action area, wraps stat captions, emphasizes the
current onboarding step, and separates interactive input borders from
decorative strokes. It adds a nine-pair Go contrast regression.

Independent calculation from the committed opaque palette: text on
background 17.35:1; text on panel 15.01:1; muted on panel 6.96:1;
muted on raised 6.23:1; warning on raised 9.32:1; error on raised 5.68:1;
primary action 11.80:1; input border on sidebar 3.93:1 and raised
3.20:1. All nine meet the chosen 4.5:1 text / 3:1 border targets.
The committed Go theme regression itself has not run. A static scan of
951 catalog entries found no duplicate keys or format/newline mismatches;
full literal coverage and stale-key validation still require the AST tests.

Re-executed the exact committed onboarding logic/test copies (blob hashes
b6f1df6cf270ae126838657b85b10d255710c6ee and
9ccee45a59d27e296563cfc90313ad547c1ce831) with Go 1.23.2 and race detector:
both tests passed. Native build is still BLOCKED (GitHub DNS failure and
Go 1.23.2 rather than required 1.26+). No actual native screenshot or
usability observation was possible here.

The next action is the concrete native sprint in
[NATIVE_UX_REVIEW.md](NATIVE_UX_REVIEW.md), not more speculative interface
changes. Complete native build/repair first and use actual screenshot
evidence. No release until native safety/quality gates pass.

## Experience 2.0 — 15 December 2026

First source increment: reusable compact protection cards, stable Activity selection, simplified repository cards and direct historical-file restoration. See [Experience 2.0](EXPERIENCE_2_0.md) for precise acceptance, limits and remaining scope. Native validation of this increment is pending.
Prioritize the new acceptance matrix and actual screenshots before adding the next UI changes.

## Recovery Studio acceptance — 15 December 2026

Run the new source increment checks in [Experience 2.0](EXPERIENCE_2_0.md) before further visual work. Use native screenshots, byte-exact restores and the existing full release verification, not isolated test results as a release claim.

## Appearance acceptance — 15 December 2026

The new light/dark/system-at-launch implementation requires native build and visual acceptance in both languages and both palettes. Follow [Experience 2.0](EXPERIENCE_2_0.md). Do not advertise live switching or compliance based on palette tests.

## Navigation and dashboard acceptance — 15 December 2026

Complete the new fourth-increment acceptance checks in [Experience 2.0](EXPERIENCE_2_0.md) alongside the previous appearance and recovery studio tests before further native UI changes. Source and isolated tests are not release approval.

## Adaptive Recovery Studio acceptance — 15 December 2026

Complete fifth-increment checks in [Experience 2.0](EXPERIENCE_2_0.md) on the current native build. No CI or release; use actual screenshots and tests rather than source geometry as a visual acceptance result.
