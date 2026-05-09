# PR Notes: Multi-Round Batch Processing

## Summary

- Added `-batch <directory-or.zip>` mode to analyze directories, single `.rec` files, or zip archives containing multiple replay rounds.
- Batch mode writes one normal round JSON per replay plus an `index.json` match summary with per-round status, match grouping, round numbers, and aggregate kill/DBNO counts.
- Preserved existing single-round CLI behavior and JSON shape by factoring the parser into `analyzeReplay`.
- Added `-out-dir` for batch artifacts and `-batch-limit` for small triage runs against large corpora.
- Updated README usage and moved the multi-round batch TODO to done.

## Test Evidence

- `GOCACHE=/tmp/replay-tool-gocache go test ./...`
- `GOCACHE=/tmp/replay-tool-gocache go run . -batch /home/vqx/openclaw-workspace/data/r6-replays/replays/BR62026_SAL_PO4_TLAvFAZE.zip -out-dir /tmp/replay-tool-batch-validation -batch-limit 1`

Validation output:

- `Analyzed 1 replay(s): 1 succeeded, 0 failed. Index: /tmp/replay-tool-batch-validation/index.json`
- Wrote `/tmp/replay-tool-batch-validation/index.json`
- Wrote one per-round JSON for the first zip entry, about 22 MB
- Index sample: match `fb299304-4ca5-459a-89a9-ab2608ddaa69`, map `FortressY10`, mode `Bomb`, 10 players, 7 kills, 4 DBNOs

Note: the default Go build cache path was read-only in this workspace, so tests were run with `GOCACHE=/tmp/replay-tool-gocache`.

## Suggested PR Title

Add batch replay analysis for folders and zip archives

## Suggested PR Body

### Summary

- adds `-batch` CLI mode for directories, single `.rec` files, and zip archives
- writes per-round JSON files plus an `index.json` summary grouped by match/map
- documents batch usage and marks the multi-round batch TODO complete

### Testing

- `GOCACHE=/tmp/replay-tool-gocache go test ./...`
- validated `-batch` directly against one `.rec` entry inside Tyler's local pro replay corpus zip with `-batch-limit 1`
