# Reliability engineering baseline

The working tree started clean on `main` at `97ff776cad592fa205502a8020131768665cd93e` (`v0.6.0-beta`). Vaultic embeds restic 0.19.1 from upstream revision `6aa3a516ce654808a1f28f9fa21e9b7c8e6e90bf`, as recorded in THIRD_PARTY_NOTICES.md. Fyne is pinned to 2.8.2.

The original import is `5be35e3`. The peeled official tag matches the revision above. A content comparison of the official archive and the baseline's tracked files, excluding line-ending differences, found the following differences among files present in both trees:

- `cmd/restic/main.go` initializes the desktop entry point.
- `cmd/restic/cmd_restore.go` and `internal/restorer/restorer.go` add the Windows ACL inheritance option.
- `cmd/restic/lock.go` and `internal/global/global.go` close backend resources.
- `internal/backend/azure/azure.go` omits the access tier when unspecified.
- `go.mod` and `go.sum` carry the GUI and dependency changes.
- `.gitignore`, `README.md` and `LICENSE` describe the Vaultic repository and distribution. The upstream license is retained as `LICENSE.restic`.

Upstream binary fixtures are not all present. The comparison covers modified shared paths, not omitted files.

## Architecture and findings

- The Fyne controllers own repository selection, backup profiles, restore, maintenance and scheduling. Engine operations share one atomic gate. The backup coordinator owns cancellation, schedule decisions, reports and history.
- Settings hold profiles and destination addresses. Repository passwords can be kept in the active entry or explicitly saved in the OS credential store. Cloud credentials live in sessions keyed by repository.
- A schedule already persists its destination, but the coordinator previously checked the active repository and the controller reread its password and address at launch.
- The backup coordinator saved a schedule slot before its history record. A crash in that gap could consume the slot without leaving a run record.

## Local verification

Windows amd64, Go 1.27.4 and Python 3.14. A native Fyne build requires CGO and a compatible C compiler. The Fyne test-driver build tag is used only for local checks when a native toolchain is unavailable.

| Baseline command | Result | Scope |
| --- | --- | --- |
| `go mod verify` | PASS | Cached dependencies matched module checksums. |
| `py scripts/check.py --no-race --no-build` | PASS | Format, package vet and Vaultic tests with the Fyne test driver. |
| `go vet ./...` | FAIL | Existing format-verb and unkeyed-literal diagnostics in embedded restic tests. |
| `go test ./... -count=1` | FAIL | Missing embedded test fixtures and Windows restorer failures. |
| `govulncheck -tags ci ./...` | FAIL | Findings in dependencies and the Go standard library with the Fyne test driver. Re-evaluate the native build before release. |
| Native build and race detection | BLOCKED | No compatible C compiler for CGO was available in this session. |
| Live backend and native GUI checks | SKIP | The checks above used temporary local repositories and the Fyne test driver. |

The local test-driver commands used `CGO_ENABLED=0` and `GOFLAGS=-tags=ci`.
The full-suite failures reproduced on the unchanged starting revision.
