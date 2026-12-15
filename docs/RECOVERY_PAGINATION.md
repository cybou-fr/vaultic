# Browsing older file versions

The file search opens with the newest snapshots. Use **Older snapshots**
to continue even when the first results page is empty. **Newer snapshots**
returns to a previously visited batch. The header shows the inspected
snapshot range and the number of matching files. Results within a batch
are ordered newest first, with the original path and full snapshot ID in
the selection details.

Each request reads up to ten snapshots, returns up to 200 file versions
and uses a 45-second deadline. A broad query can omit matches within a
snapshot. The result explains when to narrow the query. If the result
limit stops a batch, the next batch resumes at the next unread snapshot.
The search uses the list of snapshot IDs collected when it started.
Start a new search to include newer backups or refresh after retention
changes the list. Matching file rows are kept only for the displayed batch.

Navigation uses the shared operation gate and authenticated repository
binding. Cancellation or an error preserves the displayed batch.
Changing pages clears the selection. Verification and selective restore
continue to require the existing confirmations.

## Verification

The Windows integration test creates eleven real restic snapshots in a
disposable repository. The test file occurs in the oldest snapshot only.
It checks the empty first batch, the exact older snapshot ID and the
restored bytes. Additional tests exercise cancellation before a lookup
and the batch cursor when the result cap is reached.

The native FR and EN runs used a temporary Go overlay to supply
synthetic paths and activate Fyne controls. Each run found zero results
in snapshots 1–10, loaded the match in snapshot 11, went back to the
newer batch and repeated the older search. Finally it verified the exact
snapshot and restored the original 31-byte file. Both SHA-256 checks
matched. The local `recovery-pagination` evidence folder contains
`newest-empty.png`, `older-match.png`, `versions-min.png` and
`journey.txt` for each language. The captures use the native Fyne canvas
at the current display scale. The overlay supplies the folder choice.

The fixture-backed `scripts/check.py --release` passed on Windows with
Go 1.27.5 and CGO enabled. Vaultic tests took 166.4 s, the full engine
suite 101.7 s, race tests 160.8 s and the build 5.7 s. The command log
is in `.vaultic-build/recovery-pagination/release.log`.
