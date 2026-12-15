# Reliability test matrix

See the [15 December native review](NATIVE_UX_2026-12-15.md) for the latest UI, recovery and release-check results.

The [Windows reliability sprint](WINDOWS_RELIABILITY_SPRINT.md) records the current full-engine, recovery and security results. The [first Windows run](NATIVE_REVIEW_2026-12-13.md) preserves the baseline.

| Scenario | Method | Expected evidence |
| --- | --- | --- |
| Write failure during backup | Wrap the backend of an isolated local repository and reject restic pack writes | The backup reports an error without a snapshot ID. SHA-256 manifests confirm the source tree is unchanged and the earlier snapshot restores byte for byte. Restic check succeeds afterward. |
| Unfinished operation at restart | Load a history containing a running record | The operation becomes interrupted and the scheduler does not repeat its recorded slot. |
| History written before settings | Inject a schedule-write error after a confirmed backup | The result remains in history and the slot can be reconciled without a second run. |
| Final history replacement fails | Redirect the history destination to a directory after the engine produces a result | The existing checkpoint survives and appears as interrupted after restart. |
| History schema is newer than supported | Load an unsupported version into the history store | Vaultic refuses to overwrite the file. |

These are deterministic tests on synthetic data. Physical removal of a disk,
forced process termination, real disk exhaustion and network faults remain
outside this verified set.

## Pending verification after the reliability and UX changes

| Scenario | Added or updated | Verification status |
| --- | --- | --- |
| Maintenance is not backup evidence | History lookup regression | Isolated behavior checked; repository test pending |
| Failed history append and rename | History rollback regression | Isolated behavior checked; repository test pending |
| Credential removal failure / address replacement | Credential regressions | Address guard checked with stubbed dependencies; native credential store pending |
| Terminal skip persistence and restart | Recovery regressions | Ordering model checked; repository test pending |
| Next action on Overview | Pure next-action test | Pure Go logic checked with localization stub; native interface pending |

The remote-editing environment could not clone the full repository or build
the native application. Its isolated Linux Go 1.23.2 checks are not a full
Vaultic build, a race run of Vaultic, or evidence that these commits pass the
repository suite. Run the actual tests at the current main revision.


## Remote source changes, 12 December 2026 — awaiting integrated verification

| Scenario | Added regression | Evidence status |
| --- | --- | --- |
| Context changes after retention confirmation | TestVaulticRetentionReviewRejectsContextChangesAfterConfirmation | Added, not run in full repository |
| Maintenance is not backup evidence | TestVaulticOverviewLastAttemptIgnoresMaintenance | Added, not run in full repository |
| Schedule redirection requires explicit consent | TestVaulticAutomationDestinationChangeRequiresExplicitChoice | Added, not run in full repository |
| Restore confirmation remains tied to original repository | TestVaulticRestoreConfirmationStaysBoundToRepository | Added, not run in full repository |
| Native release guard rejects test driver or cross-target | scripts/test_check.py | PASS: four isolated Python unit tests, exact committed blobs verified; actual CGO-disabled invocation rejected |
| Overview action and latest-attempt presentation | TestVaulticNextOverviewAction, TestVaulticOverviewLastAttemptIgnoresMaintenance | PASS: isolated Go 1.23.2 checks of exact committed files with stubs; full package not run |
| Stale source picker, busy engine and dependent views | TestVaulticSourceEditsInvalidateDependentViewsAndRefuseBusyEngine | Added, not run in full repository |

Native UI, full engine, race detector, vulnerability scan and installation
remain required. Source-level changes alone are not release evidence.

## Everyday UX — 12 December 2026

| Scenario | Evidence |
| --- | --- |
| Snapshot metadata search (date, host, path, ID, empty/no-match) | PASS: six cases in isolated copied pure function; full Fyne regression added, not run |
| Activity status and text filtering | PASS: six cases in isolated copied pure function; Fyne refresh/selection tests added, not run |
| Restore selection invalidation and repository switch | Regression added, native verification pending |
| Opening destination after successful restoration | Source implemented; native Windows verification pending |
| Activity guidance and accurate scope | Regression added, not run |
| Native first-run/backup/restore/activity layout | BLOCKED in remote environment; local screenshots required |

## File-first recovery and protection — 13 December 2026

| Scenario | Evidence |
| --- | --- |
| Search ordering, exact snapshot identity and scope | PASS, isolated Go logic with stub data models |
| Search cancellation, blank query and result limit | PASS, isolated Go logic with stub lookup |
| Protection state precedence (11 subtests) | PASS, isolated Go logic |
| Maintenance does not hide failed backup; success without ID is uncertain | PASS, isolated Go logic |
| Direct search before snapshot listing and busy state | Fyne regression added, not executed |
| Real file search and byte-exact selected-version restoration | Native/integrated test pending |

Four tested file blobs verified against GitHub; no native build or restic integration claim.

## Local identity and ownership — 13 December 2026

| Scenario | Evidence |
| --- | --- |
| Local ID migration, rename and reload, duplicates/future version | PASS, isolated Go with race detector and minimal model stubs |
| Configured depot lookup, missing/duplicate address | PASS, isolated Go with race detector |
| Exact profile tag, legacy/foreign/conflicting/duplicate/malformed tags | PASS, seven isolated subtests with race detector |
| History evidence requires both IDs; renamed/replaced schedule slot | Added, full package not run |
| Same-source tagged/untagged snapshots, forget and byte-exact restore | Real restic regression extended, not run |
| Native config migration, profile/depot edits and restart | Pending native verification |

Four isolated test functions passed; verified committed file blobs, not a
full Vaultic race run. Go 1.26/native build and integrated tests remain blocked.

## Authenticated repository binding — 13 December 2026

| Scenario | Evidence |
| --- | --- |
| Native config ID validation, mismatch and missing binding | PASS: eight isolated subtests with race detector |
| Explicit scheduled target binding and replacement | PASS: isolated Go test with race detector |
| Same-address consent and changed identity | Fyne regression added, not run |
| Evidence requires native identity | History regression added, not run |
| Distinct restic repositories using identical passwords: list, backup, restore | Disposable integration test added, not run |
| Migration and all engine entry points | Native/full integration pending |

Exact final native helper and test Git blobs verified locally. Full build remains blocked; no release claim.

## Scoped recovery verification — 13 December 2026

| Scenario | Evidence |
| --- | --- |
| Fresh temporary directory, cleanup after success/error, neighboring file unchanged | PASS, isolated Go race test |
| Detected directory replacement not removed | PASS, isolated Go race test |
| Exact snapshot and native repository evidence, interruption and backup exclusion | Regression added, not run |
| Actual restic one-file restore and content verification, missing path | Disposable integration test added, not run |
| Native cancellation, disk/permissions, crash and reparse-point containment | Pending |

Two exact committed Go blobs verified and gofmt clean; no integrated engine or Fyne verification.

## Guided first backup — 13 December 2026

| Scenario | Evidence |
| --- | --- |
| Setup progress (10 transitions, including restart-equivalent missing password and replaced binding) | PASS: isolated Go race test |
| Review rejects changes to sources, exclusions, profile and repository IDs (8 cases plus unchanged review) | PASS: isolated Go race test |
| Guide navigation, first backup, cancellation, persisted settings, keyboard and DPI | Native/integrated acceptance pending |

Exact committed pure logic and test blobs matched; gofmt clean for these two files. No native build or restic integration claim.

## Visual refinement — 13 December 2026

| Scenario | Evidence |
| --- | --- |
| Nine opaque palette contrast pairs | PASS: independent numeric calculation from committed source; Go theme regression added, not run |
| Catalog duplicate/format/newline scan | PASS: 951 entries; full AST coverage/stale-key checks not run |
| Onboarding logic | PASS: two exact isolated test files, race detector, hashes verified |
| Actual native window and screenshot acceptance | BLOCKED: no compatible Go toolchain/checkout in remote environment |

See NATIVE_UX_REVIEW.md for local acceptance matrix.

## Experience 2.0 — first source increment

| Scenario | Evidence |
| --- | --- |
| Exact regular-file version selection | PASS, isolated Go race test with model stubs (one valid and four invalid cases) |
| Compact card disclosure and identity across refresh | Package test added, not run |
| Activity selection after newer record insertion | Package test added, not run |
| Repository actions and full safe location | Package test added, not run |
| Direct file restore, cancellation, confirmation and min-size UI | Native acceptance pending |

Prior Windows pass predates these changes. See EXPERIENCE_2_0.md.

## In-page Recovery Studio — 15 December 2026

| Scenario | Evidence |
| --- | --- |
| Six versions grouped into five exact path/host groups, unknown hosts separated | PASS: isolated Go race test, exact source and test Git blobs |
| Editable query, explicit version, busy gate and native-ID invalidation | Headless package regression added, not run |
| Catalog duplicate/format/newline scan | PASS: 961 keys; AST coverage not run |
| Actual search, older page, restore, sample test, FR/EN DPI and keyboard | Native acceptance pending |

## Appearance — 15 December 2026

| Scenario | Evidence |
| --- | --- |
| Seven mode resolution cases; 22 opaque palette contrast pairs | PASS: exact standalone Go files, race detector |
| Fyne theme mapping and settings persistence/rollback | Package regressions added, not run |
| Catalog duplicate/format/newline scan | PASS: 967 keys; AST coverage pending |
| Native light/dark/system startup, focus, icons and DPI | Pending native acceptance |

## Navigation and dashboard — 15 December 2026

| Scenario | Evidence |
| --- | --- |
| Eleven protection states, unknown not counted as success | PASS: isolated Go race test, exact helper/test blobs, copied enum |
| Navigation state, advanced disclosure, English labels | Package regression added/extended, not run |
| Catalog duplicate/format/newline scan | PASS: 970 keys; AST coverage pending |
| Actual native sidebar, focus, wrapping and DPI | Pending |

## Adaptive Recovery Studio — 15 December 2026

| Scenario | Evidence |
| --- | --- |
| Nine geometry cases | PASS: exact standalone source and test with Go race detector |
| Fyne reflow, hidden panes, selection retention, incomplete-search feedback | Package regressions added/extended, not run |
| Actual native resize, keyboard, DPI, integrated restore | Pending |
