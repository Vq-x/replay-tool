# PR Description: Batch replay analysis for folders and zip archives

## Suggested title

Add batch replay analysis for folders and zip archives

## Suggested PR body

### Summary

This adds an opt-in batch analysis mode so replay users can analyze a whole match folder or ZIP archive in one command instead of invoking the tool once per round.

- Adds `-batch <path>` for directories, single `.rec` files, and `.zip` archives containing replay files.
- Adds `-out-dir <dir>` to write batch artifacts and `-batch-limit <n>` for quick triage/sample runs.
- Writes one standard per-round JSON output per replay, preserving the existing single-round JSON shape.
- Writes an `index.json` summary with per-round success/error status, match/map grouping, round numbers, player counts, duration, teams, and aggregate kill/DBNO counts.
- Refactors the existing CLI path through `analyzeReplay`/`marshalJSON` so single-round behavior remains unchanged.
- Documents batch usage in `README.md` and marks the multi-round batch-processing TODO complete.

### Why

The README already tracks multi-round batch processing as a TODO. Local/pro replay corpora are usually distributed as match folders or ZIPs with one `.rec` per round, so this makes the CLI more practical for corpus analysis and downstream tooling while keeping the existing one-file workflow intact.

### Implementation notes

- Directory inputs are walked recursively and `.rec` files are analyzed in stable sorted path order.
- ZIP inputs are indexed by `.rec` entry name in stable sorted order; each entry is streamed through the same replay analysis pipeline used by normal file input.
- Output filenames are prefixed with a stable numeric index (`NNN-...json`) and sanitized from the source path/entry name.
- `index.json` includes both raw per-round rows and aggregate `matches[]` rows keyed by match ID + map name when available.
- Failed rounds are retained in `index.json` with their error message; the command exits non-zero if any batch item fails.
- `-header` and `-pretty` also apply in batch mode.

### Testing

Latest local validation after rebasing onto upstream `dd535f6`:

- `gofmt -w batch.go batch_test.go main.go`
- `GOCACHE=/tmp/replay-tool-gocache go test ./...`
- `GOCACHE=/tmp/replay-tool-gocache go run . -batch /home/vqx/openclaw-workspace/data/r6-replays/replays/BR62026_SAL_PO4_TLAvFAZE.zip -out-dir /tmp/replay-tool-batch-cron-20260512T1427 -batch-limit 1`

Validation sample from the local pro replay corpus:

- Batch run analyzed 1 replay: 1 succeeded, 0 failed.
- Wrote `/tmp/replay-tool-batch-cron-20260512T1427/index.json`.
- Wrote one per-round JSON artifact for the first ZIP entry (~22 MB).
- Index metadata included match `fb299304-4ca5-459a-89a9-ab2608ddaa69`, map `FortressY10`, mode `Bomb`, 10 players, 7 kills, and 4 DBNOs.

Note: this workspace's default Go build cache path is read-only, so the commands above set `GOCACHE=/tmp/replay-tool-gocache`.

### Compatibility

Single-round usage is unchanged:

```bash
r6-replay-tool match-R01.rec
r6-replay-tool -pretty match-R01.rec
r6-replay-tool -o analysis.json match-R01.rec
r6-replay-tool -header match-R01.rec
```

New batch usage:

```bash
r6-replay-tool -batch ./Match-2026-04-19_16-15-19-32912 -out-dir ./analysis
r6-replay-tool -batch ./BR62026_SAL_PO4_TLAvFAZE.zip -out-dir ./analysis -pretty
r6-replay-tool -batch ./BR62026_SAL_PO4_TLAvFAZE.zip -out-dir ./sample-analysis -batch-limit 2
```
