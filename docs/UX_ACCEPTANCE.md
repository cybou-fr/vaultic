# Vaultic — User experience acceptance contract

Baseline: main at `b2a9d935efc4144a5512ed6fdafdda539cc2c4e0`.
Status: proposed targets, not measured results. No claim of best-in-class UX
is justified by source inspection or a headless test alone.

## Product scope

Aim for the most approachable local-first encrypted file and folder backup
experience, using the embedded restic engine and user-selected storage.
Do not imply system-image, bootable recovery, or bare-metal restore support.
Those are different product capabilities. Keep Fyne, FR/EN, explicit
retention confirmation, safe restore defaults, no telemetry, no mandatory
server and no CI. No release without owner approval.

## Reference capabilities (not a measured ranking)

- Apple Time Machine: simple storage selection and browsing file versions.
  https://support.apple.com/en-us/104984
  https://support.apple.com/guide/mac-help/restore-files-mh11422/mac
- Arq: backup plans, data validation and file restore.
  https://www.arqbackup.com/documentation/arq7/English.lproj/createBackupPlan.html
  https://www.arqbackup.com/documentation/arq7/English.lproj/validate.html
- Kopia: open-source snapshots, policies and GUI restore.
  https://kopia.io/docs/installation/
- Veeam Agent: recovery media and system-image recovery; outside Vaultic's
  current file-backup scope.
  https://helpcenter.veeam.com/docs/agentforwindows/userguide/quickstart.html

## Gate 0 — establish a real baseline

First compile native Windows main, run the repository regression suite,
format and localization checks, then the release verification command.
Classify failures, including security findings and missing upstream fixtures.
Do not pile more unverified GUI changes on top of current source changes.
Capture actual native screenshots with synthetic data at 100/125/150/200%
display scaling and the supported minimum window size. Include FR and EN,
keyboard-only operation, long paths, empty/loading/error/busy states.

## Gate 1 — usability scenarios

Timing targets exclude storage I/O and network waiting; record wall time
and wait time separately. Count all meaningful user actions and recovery
steps. Use at least five consenting participants unfamiliar with Vaultic
for the initial formative test, including non-specialists. Record success,
time, mistakes, requests for help and participant comments locally; no
telemetry or personal file names. These thresholds are initial design
goals, not statistically representative market claims.

| Scenario | Proposed acceptance target |
| --- | --- |
| First local backup | At least 4/5 participants configure and start without docs or help within 3 minutes, no unsafe destination |
| Understand protection | At least 4/5 correctly identify latest recorded backup, target, next job and whether restore evidence exists within 10 seconds |
| Recover known file | At least 4/5 choose correct historical version and start safe restore within 60 seconds with a connected, unlocked disposable repository |
| Reconnect unplugged drive | Explain waiting or error, show the next safe action; no silent redirection and no false success |
| Cancel or interrupt | Outcome and uncertainty understandable; prior confirmed evidence remains distinct; no accidental deletion |
| Recover on a fresh install | Connect existing disposable restic repository and restore known file without original Vaultic settings |
| Retention | All test users identify exact repository, candidate count and irreversible impact; stale preview cannot execute |
| Accessibility | No clipped primary action; visible keyboard focus; status conveyed by text plus icon, not color alone |
| Safety | Zero wrong-target, wrong-version, overwrite or unconfirmed-deletion events in the test set |

A missed safety gate is a release blocker, regardless of satisfaction score.

## Gate 2 — implement the experience gaps in order

1. **Protection model**: derive typed states from recorded evidence, not from
   a connected repository or a successful maintenance operation. Distinguish
   configuration, running, recorded backup, stale, blocked, failed,
   interrupted, and verified sample restore. Retain the timestamp and scope
   of evidence. Stable profile/repository identity and verified native restic
   repository identity are dependencies. Never attribute legacy records or
   external snapshots by guess.
2. **File-first recovery**: allow finding a known path and browsing its
   available versions without asking users to understand snapshots first.
   Start with one explicitly selected and unlocked repository and bounded,
   cancellable reads; add optional cross-repository search only with explicit
   credential access. Present search scope, partial results and last refresh.
   Cache metadata locally only with clear privacy policy, invalidation and
   removal; do not make a cache authoritative. Preserve full snapshot IDs.
   Do not implement an unbounded walk through every snapshot on the UI thread.
3. **First-backup journey**: new or existing repository, source selection,
   explicit password/recovery warning, review, progress, result. Preserve
   non-secret inputs when navigating back; never store the password in
   plaintext or start backup without consent. Use existing controllers.
4. **Restore evidence**: explicit sample restore to a disposable empty
   directory, verification of what was actually checked, dated and scoped
   evidence linked to exact repository and snapshot. Do not equate opening a
   restored folder, metadata checks or a single sample with full recovery.
   Persistent typed operation history must distinguish backup, retention,
   restore and verification; only backup records count as backup evidence.
   Cleanup only files created by the verified test and only within its
   owned temporary directory.
5. **Job-centric configuration**: display sources, manual target, schedule
   target, next execution and credential dependency. Support adding a second
   independent destination only after stable identities, ownership and
   scheduling semantics are correct. A 3-2-1 overview must not infer
   physical independence or offsite storage from addresses alone.
6. **Actionable failures**: classify only reliable engine error evidence;
   preserve sanitized detail, clear remediation and retry with explicit
   context. Unknown outcomes stay unknown. Explain scheduler limitations
   when Vaultic is not running. Verify native lifecycle and cancellation.
7. **Visual refinement**: coherent spacing, typography, hierarchy, compact
   status cards and accessible focus; minimize nested cards and scrolling.
   Use actual native screenshots as the design target. Avoid gratuitous
   animation, theme rewrites or new controls before primary journeys pass.

## Evidence per iteration

Record starting/ending SHA, native OS/scale/language, exact commands and
PASS/FAIL/SKIP/BLOCKED, anonymized before/after screenshots, scenario
completion/time/action counts and remaining issues. Keep benchmark
comparisons on equivalent file-backup tasks, storage and data. A release
candidate needs native regression, security, crash/recovery and installation
evidence in addition to this UX contract. See TEST_MATRIX.md and
LOCAL_AGENT_TASKS.md.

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
