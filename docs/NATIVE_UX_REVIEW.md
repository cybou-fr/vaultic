# Vaultic — native visual acceptance sprint

Baseline: `662c3647260f734a74af3caf4e1db22f72ae0987` or later main.
Goal: verify the actual Windows application, repair the accumulated changes,
and refine usability with observed evidence. No release, no CI, no framework
rewrite, no new features until the baseline builds and primary workflows pass.
FR/EN remain mandatory. Use synthetic data, disposable repositories and
test-only credentials. Do not copy real data or secrets into screenshots/logs.

## 1. Build baseline

Run in the existing local checkout, after checking for local changes.
Do not reset, stash or overwrite unrelated work. If the checkout is clean,
fast-forward main to the current remote. Record SHA and environment.

PowerShell:

```powershell
git status --short
git rev-parse HEAD
go version
go env GOOS GOARCH CGO_ENABLED CC GOFLAGS
Get-Command gcc -ErrorAction SilentlyContinue
go mod verify
go test ./cmd/restic -run '^TestVaultic' -count=1
go test ./cmd/restic -run '^TestVaulticEnglishCatalog' -count=1
```

Use Go 1.26+ and compatible native C compiler for Fyne. A headless test
driver is useful for diagnostics, not native acceptance. Fix actual
compile errors first, then formatting, catalog mismatches and failing
regressions. Keep small isolated commits; do not remove or weaken tests
to make the checks green. Run `py scripts/check.py --release` after the
targeted suite passes. Record actual PASS/FAIL/BLOCKED/SKIP, including
upstream fixtures, platform differences and vulnerability findings.
Use the binary produced by scripts/build.py; do not invent output paths.

## 2. Capture actual native UI

Store anonymized evidence outside the checkout, e.g.
`$env:TEMP\vaultic-ux-review-<short-sha>`. Do not commit generated screenshots,
binaries, real user file names, or credentials. Capture before and after each
visual repair. Record language, OS version, Windows display scaling, actual
window dimensions, and screenshot filename. Test on a real desktop, not
Fyne's headless driver.

| Screen | Required states |
| --- | --- |
| Overview | fresh install; first backup review; successful backup; failed attempt; interrupted; sample test success/failure |
| Backup | source selection; many/long paths; exclusions; destination; busy/cancelled |
| Repositories | no depot; existing depot; password missing/wrong; successful connection; replacement mismatch |
| Restore | no repository; empty repository; snapshot results; file-version results; no match; cancellation |
| Activity | no history; multiple operation types; filters; failure and interruption; selected details |
| Automation | valid schedule; old unbound schedule; changed identity; paused |
| Retention | preview; same-source foreign snapshots excluded; stale confirmation; explicit prune |
| Settings | language/background controls; native system behavior |

Capture normal window size and smallest supported size at 100%, 125%, 150%,
200% scaling in both languages. If a display cannot support a requested
combination, mark it blocked and record the actual tested dimensions.
Use screenshot names such as `restore-en-150-min-before.png`.

## 3. Prioritize observed fixes

P0: clipping or inaccessible primary actions, zero-height lists, wrong
selection or stale confirmation, focus trapped or invisible, false success
or misleading protection state, unsafe source/destination actions.
P1: overly tall headers, excessive scrolling, duplicated status, long-path
wrapping, inconsistent control hierarchy, keyboard navigation, unclear error
remediation. P2: decorative polish. Do not add animation, themes or new
features until P0 and P1 are accepted.

Specific source hypotheses to verify rather than assume:
- Restore currently has a fixed top/bottom border layout. Confirm that at
  minimum size and high DPI the central snapshot list still has usable
  height, especially when comparison details are expanded.
- The backup source section is inside a scrolling page. Confirm that a
  nonempty list has useful visible height and mouse/keyboard scrolling.
- Long French labels and repository addresses can widen or wrap layouts.
  Check sidebar, profile selectors, restore results and confirmation dialogs.
- Overview now puts Restore next to the primary backup action and moves
  technical counts into a disclosure. Verify both actions remain reachable.
- The existing focus-follow helper must work on the visible page and in
  nested scrolls. Verify Tab/Shift+Tab, focus visibility and cancellation.

## 4. Visual acceptance checklist

- All primary actions reachable at the actual supported minimum size.
- Status conveyed by words and appropriate visual cues, not just color.
- Long text wraps or ellipsizes without hiding essential identity; selected
  details expose the complete relevant path/ID.
- Keyboard navigation and visible focus are usable without a mouse.
- Correct FR/EN translations and no clipping or overlap at tested scales.
- Backup and recovery state distinguish recorded history, live availability,
  and a dated one-file recovery test.
- No false success, wrong snapshot, wrong destination or unconfirmed delete.

The current dark palette has passed numerical checks of nine opaque color
pairs. This does not establish accessibility compliance or native visual
quality. Verify actual widget colors and focus in screenshots. Light-theme
work remains deferred until the existing native dark theme is accepted.

## 5. Deliver evidence

Record starting/ending SHA, native compiler and OS, exact command outcomes,
screenshot paths, observed issues with reproduction steps and before/after
evidence. Report usability outcomes against UX_ACCEPTANCE.md, including
participant completion, time, meaningful actions and errors. If participants
or native GUI are not available, mark the corresponding checks BLOCKED.
Do not call Vaultic release-ready or world-class on the basis of source
inspection, isolated tests, mockups or palette calculations.
