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

P0: Recovery Studio as one in-page workspace with editable query, grouped
file paths and host identity, bounded paginated versions, details and
direct restore. The direct restore action is only the first increment;
the separate file-version window and snapshot explorer still exist.
Do not collapse different paths/hosts into the same file identity, hide
search coverage or auto-restore.

P1: semantic theme tokens for custom widgets, then light/dark/system
variants; use actual native contrast and keyboard focus evidence.
P1: action-oriented diagnostics in Activity and compact job details.
P1: durable protection evidence independent of the history display cap.
Finish participant acceptance and actual Windows DPI/keyboard tests before
claiming best-in-class UX.
