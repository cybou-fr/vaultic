# Windows reliability sprint · 13 December 2026

Started on clean main at `b0be00c`. Final application code tested at
`51d12392b0bd6bdc87e3fa738f832d3cbeae9528`. Version remains 0.6.0-beta.
Local verification only. No CI, packaging, version bump or publication.

## Reproducing the checks

Use Windows amd64, a native MinGW GCC on PATH (tested with 13.2.0 UCRT),
CGO_ENABLED=1 and Go 1.27.5. Git for Windows usr/bin supplied the command
fixtures (including true, false and sleep). The checkout omits binary
upstream fixtures. Supply the GitHub source archive of restic revision
`6aa3a516ce654808a1f28f9fa21e9b7c8e6e90bf` locally. The script accepts
SHA-256 `6318c51f187bafbaf33d1ab6dcb5abde9a94de11476651cbb2982f1ba89ca8a8`.
This is the commit archive, distinct from the signed release tarball.
Use an empty, user-writable temporary root on a local NTFS volume. Tests
that copy ancestor permissions can fail inside a protected Users hierarchy.

```powershell
$env:CGO_ENABLED = '1'
$env:GOTOOLCHAIN = 'go1.27.5'
$env:PATH += ';C:\Program Files\Git\usr\bin'
$env:TEMP = 'C:\VaulticSprint-' + [guid]::NewGuid().ToString('N')
$env:TMP = $env:TEMP
New-Item -ItemType Directory $env:TEMP -ErrorAction Stop
py -B -m unittest discover -s scripts -p 'test_*.py'
py -B scripts/check.py --release --restic-archive .vaultic-build/restic-upstream-6aa3a516.tar.gz
```

The check temporarily supplied 74 missing files under testdata and removed
them after the engine suite. Do not stage these files or run a second
fixture-backed check in the same checkout simultaneously. A hard kill can
leave fixtures behind. Existing files are preserved, as are changed files
at cleanup. The archive is never downloaded by the script.

## Results and limitations

Local logs are in `.vaultic-build/sprint-b0be00c`. Keep raw logs private.
The first release run (`release.log`) failed four Windows tests. The
subsequent run (`final-release.log`) used the same compiler and temp root.
Release command results appear below.

| Final check | Outcome | Wall time |
| --- | --- | --- |
| Module verification | PASS | 6.9 s |
| gofmt, 153 files | PASS | 3.2 s |
| Vaultic vet | PASS | 4.9 s |
| Vaultic tests | PASS | 121.5 s |
| Full vet | PASS | 6.9 s |
| Full engine tests | PASS | 118.3 s |
| Vaultic race detector | PASS | 146.3 s |
| Native build | PASS | 5.9 s |
| govulncheck | PASS | 17.2 s |

Exit code 0. The scanner went from eight reachable findings to zero.
Six findings in imported packages and one in required modules had no
reported call path. The local binary SHA-256 was
`c54726f678900d18f798b5fe79218e645a2d148a92d55c1a8118def70c43865a`.

* Five Python verification tests passed. All 13 changed Go files were
  formatted after normalizing Windows line endings. Linux amd64 cross-build
  of the internal/fs test binary passed. Linux execution was not tested.
* An earlier native JSON run on 7c25db5 recorded 299 top-level passes and two
  opt-in skips. The local backend passed including a wrong repository
  password. S3 wrong-secret testing requires a disposable S3 service.
* The opt-in 10-minute soak started before the final metadata changes.
  It passed in 633.24 s with 450 backups, 112 restores, 45 forgets, 45
  prunes and 45 integrity checks. After settling there were 33 goroutines,
  259 handles and 13.0 MB heap, versus 11, 230 and 46.6 MB at baseline.
  These numbers bound this run only.
* A real child process was killed after it checkpointed a running sample
  verification. Reopening the history marked the operation interrupted
  and retained the previous confirmed backup. Power loss, full disk,
  termination during live data transfer and plaintext cleanup after a crash
  remain unverified.

## Windows and dependency changes

* When COM refuses IVssAdmin creation with access denied, provider lookup
  checks the local VSS registrations read-only. Unknown IDs and ambiguous
  names fail. All six provider cases passed. Snapshot creation still
  requires normal Windows VSS permissions and was not proven by this test.
* Windows now applies the restored security descriptor after timestamps
  and mode. Test fixtures restore their original permissions for cleanup.
  A foreign DACL can allow reading its descriptor while denying extended
  attributes. The tests independently probe FILE_READ_EA and require an
  explicit denial when Windows denies it, alongside the exact descriptor
  comparisons and modification time. A local descriptor exercises normal
  readback. The production error is still propagated.
* Go, x/net, x/crypto and OpenTelemetry were updated. The deprecated
  OpenPGP implementation was replaced with ProtonMail go-crypto while
  retaining the embedded restic key. Tests verified the official 0.19.1
  checksum list and rejected tampered data and a truncated signature.
  This does not enable automatic updates.

## Native experience

Local gallery `vaultic-sprint-b1fbf4f/index.html` in the session's
visualizations folder. The 64 native Fyne canvas captures on b1fbf4f cover
Backup, Restore and focus in both directions, FR and EN, at startup and
minimum sizes. Source controls now appear above exclusions. Restore
explains connecting an existing repository, hides unavailable filters and
keeps the filter editable when a search has no matches. At 1× both pages
fit a 656 × 381 canvas at minimum size. Requested Fyne scales were
1, 1.25, 1.5 and 2. Fyne rounded 1.25 to 1.3. Physical Windows display
scaling beyond 100% remains open.

The four journeys in the gallery's `51d1239` folder used the final
application code with a temporary UI harness. It supplied synthetic input,
a folder-picker result and button actions, including explicit confirmations.
Each language created a repository, backed up a 31-byte file, searched,
verified the exact snapshot and selectively restored it. A second portable
instance in each language started without repository, history or source
settings and reconnected using the password after the source directory
was renamed. All four outputs matched SHA-256
`be97bd1e2cdbbacf366e0ade1916fefa09d20b38342d99479fcd1d5389903732`.
A fresh portable profile is distinct from a clean Windows installation.
Clean-machine upgrade, physical keyboard and DPI acceptance, external
backend validation and participant testing remain outstanding.
