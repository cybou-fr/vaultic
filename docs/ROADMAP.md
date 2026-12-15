# Vaultic roadmap

The [older file-version search](RECOVERY_PAGINATION.md) adds explicit
navigation through bounded snapshot batches, with verified FR and EN
recovery from the eleventh snapshot.

The [15 December native UX sprint](NATIVE_UX_2026-12-15.md) covers setup progress, profile evidence, activity and recovery. Physical DPI, full keyboard traversal and participant acceptance remain open.

The [Windows reliability sprint](WINDOWS_RELIABILITY_SPRINT.md) closed the automated engine and security gates from the [first native run](NATIVE_REVIEW_2026-12-13.md). Manual acceptance and owner approval remain outstanding.

The reliability milestone targets v0.7.0. Evidence applies to the stated scope
and environment. See [the engineering baseline](ENGINEERING_BASELINE.md) for
the starting revision and local verification limits.

| Phase | Evidence | Remaining work |
| --- | --- | --- |
| A · Baseline | The full suite passed on Windows using the pinned fixture archive. | Keep the local archive and its checksum aligned with the embedded engine. |
| B · Scheduling | Implemented and unit-tested. Jobs carry their pinned repository and profile inputs. Dispatch rotates between due profiles. | Manually verify two configured depots in the native Windows GUI. |
| C · Recovery | Implemented in part. History records the start before restic and the result before advancing the slot. Unit tests simulate interrupted work and failed writes. | Separate queued and finalizing states, process termination tests, power loss and a real full disk remain open. |
| D · Integrity | Integration-tested for local backup and restore, incremental backups, Windows paths and an injected pack-write failure. | Extend fault injection to interrupted uploads, cancellation and unavailable storage. |
| E · Restore safety | Implemented for selective restore and existing-file handling. | Verify path containment and Windows reparse-point behavior. |
| F · Security | Implemented for opt-in repository passwords in the OS store and sanitized history summaries. | Audit storage and transport end to end and triage scanner findings. |
| G–J · Operational reliability | Implemented in part. Engine operations share a gate, and opt-in backend tests exist. | Unify lifecycle handling, verify official restic interoperability and run backend and soak tests. |
| K · Windows distribution | Native Windows amd64 build passed with Go 1.27.5 and GCC 13.2.0. | Verify installation and upgrade on a clean Windows machine. |
| L–M · Architecture and features | Not implemented in this milestone. | Continue after P0 and P1 reliability work. |
| N · Cross-platform | Blocked for native verification in this Windows session. | Verify Linux and macOS builds, credentials and desktop behavior on their target platforms. |

Work stays on main. Release publication requires the owner’s approval and
evidence for the acceptance gates, including race detection, fault injection,
secret regression tests, dependency review, interoperability and installation.

## Continuation after the reliability and UX changes

The following changes are in main, but their integrated and native regression
checks remain pending:

- `8de01aa`: rollback failed history writes; distinguish actual backup
  evidence from successful retention; show persisted backup evidence on Overview.
- `c13e0b6`: preserve the remembered flag when secret deletion fails; prevent
  implicit credential rebinding after an address change.
- `c1c8095`: persist terminal skipped slots before advancing schedules;
  explicitly display interrupted runs.
- `de22bf2`: guide the next backup step from Overview, including first launch.

See [LOCAL_AGENT_TASKS.md](LOCAL_AGENT_TASKS.md) for the next implementation and
native acceptance work. Do not mark the milestone or publish a release on
the strength of isolated tests or static inspection alone.


## Reliability & Experience — second implementation increment

Source changes are now in main for a per-profile protection dashboard,
actionable profile cards, explicit manual and scheduled targets, restore-first
navigation, retention/restore/prune confirmation binding, and stale profile
dialog rejection. A native release verification mode and upstream-wide checks
have been implemented. See [the test matrix](TEST_MATRIX.md) for verified scope
and [local engineering handoff](LOCAL_AGENT_TASKS.md) for remaining work.

Stable profile and repository identity, snapshot ownership, crash recovery
under actual process termination, restore containment, vulnerability
remediation, native UI acceptance and release distribution remain open.
Do not declare a release solely on source changes.

## Everyday UX increment — source implemented

Snapshot metadata search, filterable activity, clearer manual destination,
first-run repository controls and restore completion actions are in main.
Native acceptance, persistent restore evidence and visual layout verification
remain open. See [local handoff](LOCAL_AGENT_TASKS.md).

## UX quality gate — next priority

See [UX_ACCEPTANCE.md](UX_ACCEPTANCE.md) for proposed measurable usability,
recovery, safety and accessibility targets. Validate the existing native build
before extending the UI further. File-first recovery and scoped restore evidence
are next product priorities, not yet implemented.

## File-first recovery — initial implementation

Direct bounded file-version search and explicit profile evidence states are in main. See [UX acceptance](UX_ACCEPTANCE.md) for scope and native acceptance. Stable identities, persistent restore evidence, complete onboarding and usability testing remain open.

## Local identity and retention ownership — source implemented

Stable local IDs, native profile tags, conservative retention and ID-pair
history evidence are now in main. See [UX acceptance](UX_ACCEPTANCE.md) for
the scope and remaining native acceptance. Verified physical restic repository
identity, explicit schedule rebind, crash-journal independence, persistent
restore verification and native UX testing remain open.

## Authenticated identity — source implementation

Native restic config validation, explicit target binding and strict backup evidence are in main. See [UX acceptance](UX_ACCEPTANCE.md). Full native acceptance, independent crash journal, typed sample restore evidence, onboarding and usability testing remain open.

## Scoped recovery verification — initial source implementation

One-file restore tests, native content verification, persisted scoped outcomes and Overview/Activity presentation are in main. See [UX acceptance](UX_ACCEPTANCE.md). Native integration and cleanup safety acceptance, independent crash journal, guided onboarding and visual/usability testing remain open.

## Guided first backup — initial source implementation

The Overview guide and explicit review/return navigation are in main. See [UX acceptance](UX_ACCEPTANCE.md). Next milestone is native baseline repair, real visual refinement and usability testing, not another batch of unverified GUI features.

## Native visual acceptance — immediate priority

Overview hierarchy and input contrast refined in source. Follow [native UX review](NATIVE_UX_REVIEW.md) for build, screenshot and usability evidence. Further feature and light-theme work is deferred until the current native baseline is accepted.

## Experience 2.0 — 15 December 2026

First source increment: reusable compact protection cards, stable Activity selection, simplified repository cards and direct historical-file restoration. See [Experience 2.0](EXPERIENCE_2_0.md) for precise acceptance, limits and remaining scope. Native validation of this increment is pending.

## Experience 2.0 — Recovery Studio

In-page editable file search, grouped versions and direct restoration now have a source implementation. Native acceptance remains pending; see [Experience 2.0](EXPERIENCE_2_0.md).

## Experience 2.0 — appearance

Semantic light/dark palettes and persisted dark/light/system-at-launch selection are implemented in source. Native rendering and OS preference acceptance pending. See EXPERIENCE_2_0.md.

## Experience 2.0 — daily navigation and dashboard hierarchy

Advanced tools disclosure, stable current-section marker and recorded-state profile summary are implemented in source. Native acceptance pending; see EXPERIENCE_2_0.md.

## Experience 2.0 — adaptive recovery workspace

Responsive result panes and inline incomplete-search feedback are in source. Native rendering, selection retention and integrated recovery acceptance remain pending; see EXPERIENCE_2_0.md.
