# Vaultic Experience 2.0

15 December 2026. Starting point: d66087c. Preserve Fyne and embedded
restic, local-first operation, FR/EN, existing safety confirmations and
the single-operation gate. No framework rewrite or new engine features
for decorative UI changes. No CI or release without explicit approval.

## First implementation increment

- `d64e343`: reusable Protection Center cards, keyed by stable profile
  identity (legacy name fallback only for presentation). Last recorded
  successful backup, destination, next run, dated sample verification and
  actionable warnings remain visible. Exact snapshot detail, last attempt
  and schedule frequency are disclosed on request. Existing evidence
  rules remain unchanged.
- `a30a8c1`: preserve the selected Activity record by ID when history
  changes; filter changes still clear stale selections.
- `0234586`: responsive repository cards with full selectable sanitized
  location, wrapped names and verification labels. Connect/test remain
  visible; edit/forget are disclosed. All original actions remain in
  the busy-state gate.
- `c37d009`: restore the selected historical file directly from the
  file-version results. Existing explorer and sample test remain
  available. Show the search term. Require full snapshot ID, regular
  file, validated path, matching repository binding before and after the
  folder picker and confirmation, an empty destination, and explicit
  confirmation. Reuse the engine guard and selective restore. Keep
  cancellable work in the existing operation gate; no overwrite.

## Evidence and limits

The previous local agent documented successful fixture-backed Windows
release verification and FR/EN native journeys in NATIVE_UX_2026-12-15.md
and RECOVERY_PAGINATION.md. Those results precede this increment. The
local screenshots are not present in the checkout. The remote editor has
Go 1.23.2 and GitHub DNS failure, so this new increment has not been
built or rendered natively.

A copied version-selection predicate, existing path validator and new
test passed with Go 1.23.2 and -race in an isolated standard-library
package using minimal snapshot type/localization/regexp stand-ins.
This tests one valid selection and four invalid ones. It does not test
restic, Fyne, a real folder picker or restoration. The four newly added
package regression tests await native execution. Catalog scan: 952
literal entries, no duplicates. Full AST catalog coverage and full gofmt
still require local checks.

## Local acceptance for this increment

1. Clean local checkout: pull current main, run gofmt on changed Go files,
   the complete Vaultic package tests, and fixture-backed Windows
   release verification as described in WINDOWS_RELIABILITY_SPRINT.md.
   Fix integration regressions in small commits without weakening tests.
2. Open Overview with one and five synthetic profiles; open details,
   refresh history, rename one, remove/recreate another; confirm the
   open card remains open for its existing ID only. Warnings must remain
   visible while details are collapsed. Inspect actual min-size FR/EN.
3. Add a newer Activity record while inspecting an older one. Confirm
   selection still shows that same record; filtering it out clears the
   selection. Check scroll and keyboard focus.
4. Repository cards: long names, long safe addresses, unbound identity,
   active/inactive states, disclose Edit/Forget. Confirm secrets are not
   shown, buttons follow the busy gate, and forgetting never deletes
   repository data.
5. Search for a historical file from an older batch, choose one version,
   directly restore it. Compare bytes to the known source, keep browsing
   and sample verification working. Check cancellation, wrong repository,
   nonempty destination, changed selection while confirming, closed
   results window, failed restore and no false success. Verify progress
   and cancellation stay on the correct window. At minimum size, inspect
   reachable actions and the central list viewport.
6. Capture actual native before/after screenshots in both languages;
   include physical Windows scaling if available. Do not commit logs,
   screenshots with private data, or binaries.

## Next UX priorities

P0: evidence for current source/exclusion configuration rather than
assuming older backups cover new sources; explicitly distinguish
configuration changed from failure. Design a backwards-compatible per-plan
manual destination model without silent reassignment or changing scheduled
bindings. These need explicit migration and integrated tests.

P0: Recovery Studio is now an in-page source implementation (see the
second increment below). Validate the native workflow before further
changes. A separate explorer remains available for advanced browsing and
multi-file selection. Do not hide search coverage or auto-restore.

P1: semantic theme tokens for custom widgets, then light/dark/system
variants; use actual native contrast and keyboard focus evidence.
P1: action-oriented diagnostics in Activity and compact job details.
P1: durable protection evidence independent of the history display cap.
Finish participant acceptance and actual Windows DPI/keyboard tests before
claiming best-in-class UX.


## Second increment: in-page Recovery Studio — 15 December 2026

- `af6a529`: replace the initial search dialog and separate version window
  with a workspace on the existing Restore page. Edit a query and submit
  explicitly (button or Enter). Group versions by exact path and hostname
  within each bounded page. Unknown-host groups are separated by full
  snapshot ID. Keep the existing snapshot list, advanced explorer,
  direct restore, native ID guard and sample restore.
- `21ea33d`: progressively disclose results and versions; show the full
  selected path and machine, applied query and per-batch counts. Select a
  sole matching file group if appropriate, but never a version automatically.
  Disable restore/browse/test and pagination when the query changes or the
  global engine is busy. Add a headless UI regression for these transitions.
- `41a3ef5`: reset the parent scroll when switching workspaces, distinguish
  unknown-host groups in visible labels, wrap full details and avoid
  redundant input/label updates.
- This documentation commit also hides pagination before it is applicable
  and updates the empty restore-page guidance to make direct search clear.

No repository read is triggered by opening the workspace or typing.
Search remains one explicit authenticated repository, up to 10 snapshots
and 200 results per batch, with cooperative cancellation and a 45-second
search deadline. The group count describes this page, not all history.
Different machines using identical hostnames cannot be distinguished solely
from hostname metadata; exact version selection still uses the full
snapshot ID and path. Search is not a permanent or exhaustive index.
Explicit folder selection, no-overwrite restore, and confirmation remain.
The studio is cleared on repository activation or changed native binding.
Leaving the Restore page for another navigation item retains the workspace;
returning to the snapshot browser exits it. No query persistence on disk.

### Evidence

Exact committed `vaultic_file_versions.go` and
`vaultic_file_groups_test.go` blobs
c9fafa498bed33fdd891a92ab28c28b971819b3e and
cc56b97839bab395ffd71ac332df99fe2b6c8069 were reproduced locally.
Go 1.23.2, GO111MODULE=off GOTOOLCHAIN=local
`go test -race -v -count=1 .` passed the grouping test with minimal
snapshot/node model stubs. Six versions produced five distinct groups;
same path/host versions retained their original indices and absent hosts
did not merge. gofmt clean on those two files. Catalog scan: 961 keys,
no duplicates or format/newline differences; full AST coverage not run.

Native Fyne and embedded restic were not compiled or executed by the
remote editor. GitHub DNS and Go 1.26+ are still unavailable here.
Previous Windows results do not validate this new revision. The added
`TestVaulticRecoveryStudioKeepsSearchAndVersionSelectionInMainPage`
and previous package regressions must run locally.

### Acceptance

1. Build current main and repair integration/format/catalog regressions.
   Run the full native Vaultic suite and fixture-backed release verification.
2. Open Restore with a verified disposable repository. Start file search:
   no new window, focus on query, empty result panels hidden. Press Enter,
   verify grouped files, select an exact older version, confirm restore,
   compare bytes. Exercise the advanced explorer and sample verification.
3. Check multiple matching hosts and paths, missing host, long names,
   duplicate basenames, zero results, truncated results and older/newer
   batches. Verify complete paths and IDs, selection cleared on page changes,
   no implicit version, and clear per-batch search coverage.
4. Type a different query while results are loaded; verify actions are
   blocked until explicit successful search. Cancel and retry; test errors,
   busy gate, navigation and same-address identity replacement. A stale
   search or folder confirmation must never restore a different version.
5. Check native FR/EN min-window and DPI, Tab/Shift+Tab/Enter, scroll,
   visible action access and no unexpected focus jumps. Capture actual
   anonymized before/after screenshots. Test the original 60-second
   file recovery target with consenting participants; record actual
   outcomes, not simulated usability scores.

Next: validate the new studio and simplify measured friction. Then design
theme tokens and light/dark/system appearance; independently address
current-source evidence and explicit per-plan manual destinations.


## Third increment: light, dark and system appearance — 15 December 2026

- `81f5b4f`: semantic palettes for native Fyne widgets, custom surfaces,
  headings, status colors, storage selection and backend icon strokes.
  Preserve the distinct brand icon. Light primary uses #08705E on white
  foreground; dark retains #51E3C1 on midnight foreground.
- `bdb3d49`: persist an optional appearance field (dark/light/system)
  through the existing atomic settings path. Legacy/unknown settings
  preserve dark. Apply the resolved theme before building widgets.
  System mode reads Fyne's reported theme variant at startup. The
  settings selector explicitly says restart is required; no live switch
  or automatic restart. Failed settings persistence restores the prior
  value and selector state.
- `483f11f`: pure palette and preference-resolution tests, Fyne theme
  mapping regression, and settings formatting. Final follow-up corrects
  the settings page's nested call delimiters.

Evidence: executed the exact palette and test files with Go 1.23.2,
GO111MODULE=off GOTOOLCHAIN=local go test -race -v -count=1 .
Git blobs 6336316a59e047cb789ad00d2e409ded0e1557f0 and
ae762a3fbaf144d6dafd3fe4d196b325b5d3299b. Both test functions passed,
including seven preference cases and 22 opaque contrast pairs (11 per
palette). No stubs or Fyne dependencies in those two files.
Light body/background 14.15:1, muted/raised 6.20:1, primary label
6.02:1, warning/raised 6.08:1, error/raised 6.07:1, input border/raised
3.43:1. Dark input border/raised 3.20:1. Catalog static scan: 967 keys,
no duplicates or format/newline mismatches. Full AST coverage not run.

This is source implementation only. Native build, settings UI persistence
regression, Fyne theme mapping regression, actual OS theme detection,
physical display scaling, native focus and actual rendered contrast
remain unverified in this environment. No claim of WCAG compliance.
Do not infer that every Fyne fallback color or icon has been visually
accepted. System appearance is resolved at launch, not observed live.

### Native acceptance

Build current main and repair integration, formatting and catalog failures.
Test fresh/legacy preference, explicit dark and light, system under both
OS themes, invalid preference, persistence failure, restart (including
tray quit), language switching, portable preferences and no credential
changes. Verify all principal pages, storage provider cards/icons,
history, errors, focus, selection, progress, dialogs, disabled controls
and Recovery Studio in both themes and languages at actual min size and
available physical DPI. Record screenshots and compare visual contrast
of composited states. Check startup theme choice when Fyne or OS theme
settings differ. Do not silently restart or change any backup operation.

Only after native acceptance, refine navigation, typography and visual
spacing from evidence; then consider live appearance switching using
theme-aware renderers rather than mutating global canvas colors.


## Fourth increment: navigation and dashboard hierarchy — 15 December 2026

- `be7385f`: five everyday pages stay visible in the sidebar. Integrity
  and storage analysis move into an Advanced tools disclosure. Settings
  stays independent. Direct navigation to either technical page expands
  its group. Existing page objects and state are retained.
- `17beda2`: compact dashboard summary counts profiles whose current
  presentation state is recorded backup success, running, or needs review.
  Unknown states are review, not success. This is a classification of
  recorded evidence, not proof of recoverability or current source coverage.
  Consolidate repository setup with the existing backup and recovery
  actions; use wrapping rows for advanced backup actions.
- `521e4c2`: fixed advanced section title and wrapped current-section
  indicator (including when the group is closed); avoid redundant
  enable/disable updates; extend navigation and English UI regressions.

Evidence: executed the exact committed protection summary and test files,
Git blobs 98e9abff7394added751b83a25c27c39a15dc4c8 and
17aef707134ee013cc5d4ec96f84661ad7d19cdc, using Go 1.23.2,
GO111MODULE=off GOTOOLCHAIN=local go test -race -v -count=1 .
One test passed, eleven input states including an unknown state; only
the existing protection enum was copied into a minimal standalone package.
gofmt clean for the two files. Catalog static scan: 970 entries, no
duplicate keys or format/newline differences. Full AST coverage not run.

Native navigation and layout tests are added/extended but not executed
here. The remote container still has Go 1.23.2 and GitHub DNS failure.
No new native screenshots, actual Fyne build, or usability timings.

### Acceptance

Pull latest main locally and complete the outstanding build, gofmt,
catalog and native tests from previous increments. In both languages
and both themes, verify initial navigation, keyboard focus, opening
advanced pages from contextual buttons, closing/reopening advanced
tools while the page is active, preservation of edited fields, scroll
positions, and clear current-page indication. Check minimal window size
and physical display scaling; measure sidebar width before/after opening
advanced tools. Verify all eight destinations remain reachable.
With synthetic profiles exercise every protection state and check the
summary counts alongside the unchanged detailed warnings. Verify
backup/restore/setup actions wrap without clipping, and setup is not
presented as a second competing primary action.

The next priorities remain native visual acceptance, adaptive Recovery
Studio layouts, keyboard navigation based on tested behavior, current
source/exclusion evidence, and explicit per-plan manual destinations.
No claims of best-in-class UX or accessibility compliance before actual
native and participant evidence. No release or CI.


## Fifth increment: adaptive recovery workspace — 15 December 2026

- `d422e8e`: stable file and version panes reflow horizontally when the
  available logical content width is at least 760 and both pane minimum
  widths fit. At narrower widths the panes stack. Selected-version
  details and actions remain below the lists. Existing widgets,
  search boundaries, identity checks and confirmations are unchanged.
  The layout reserves stacked minimum height at both widths to avoid a
  width-dependent minimum-size feedback loop in a scrolling parent;
  side-by-side lists use that height instead of reducing the page height.
- `57158c3`: parent scroll refresh on result visibility changes; add
  Fyne layout and selection-preservation regressions for wide/narrow/wide
  transitions, single visible pane and hidden pane minimum size.
- `4eff805`: inline incomplete-search feedback for failed/cancelled or
  rejected search and pagination attempts. Prior results are explicitly
  identified as retained; different queries still cannot act on them.

Evidence: executed both exact committed pure Go geometry files, blobs
f0e0ba3b7fcbd4486ac5389526485400b49deef1 and
2921d7ed694a086be649c4f36b44440bcb729d7f, using Go 1.23.2,
GO111MODULE=off GOTOOLCHAIN=local go test -race -v -count=1 .
All nine subtests passed (breakpoint, minima, and intermediate size
constraints). gofmt clean on those files. No Fyne stubs used. Static
catalog scan: 972 entries, 0 duplicates and 0 format/newline differences.
Full AST coverage remains pending.

Native Fyne and restic were not built or run in the remote container;
Go 1.23.2 is below the project's required toolchain and GitHub DNS
resolution failed. The new Fyne regressions are not yet executed.
No screenshot or real DPI result is claimed.

### Native acceptance

Build latest main and run all outstanding package/release checks. In
FR/EN and both themes, resize an actual search result with multiple
files and historical versions from wide to narrow and back. Confirm
that files and versions reflow without overlap, the same version
remains selected, lists remain scrollable and the restore action is
reachable. Check long paths, an empty result, single group, no selected
version, query edit, older batches, cancellation and global busy state.
Measure content width, not physical screen pixels; the actual window
breakpoint depends on the sidebar, padding and localized widget minima.
Exercise failed and cancelled searches with and without prior results.
Verify no new success is reported on failure, and stale queries cannot
restore. Run actual exact-byte restores and sample verification on
disposable repositories, check keyboard focus and physical DPI, and
capture actual screenshots before further visual work.
