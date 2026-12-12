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
