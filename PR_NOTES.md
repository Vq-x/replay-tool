# PR Notes: Multi-Round Batch Processing

Polished upstream-ready PR copy is in [`PR_DESCRIPTION.md`](./PR_DESCRIPTION.md).

## Suggested PR Title

Add batch replay analysis for folders and zip archives

## Summary

- Added opt-in `-batch <path>` mode for directories, single `.rec` files, and zip archives containing multiple replay rounds.
- Added `-out-dir` for batch artifacts and `-batch-limit` for bounded triage/sample runs.
- Batch mode writes one normal per-round JSON file per replay plus an `index.json` summary with per-round status, match/map grouping, round numbers, player counts, duration, teams, and aggregate kill/DBNO counts.
- Preserved existing single-round CLI behavior and JSON shape by factoring the existing parser path into `analyzeReplay` and reusing `marshalJSON`.
- Updated README usage and moved the multi-round batch TODO to done.

## Test Evidence

Latest local validation after rebasing onto upstream `dd535f6`:

- `gofmt -w batch.go batch_test.go main.go`
- `GOCACHE=/tmp/replay-tool-gocache go test ./...`
- `GOCACHE=/tmp/replay-tool-gocache go run . -batch /home/vqx/openclaw-workspace/data/r6-replays/replays/BR62026_SAL_PO4_TLAvFAZE.zip -out-dir /tmp/replay-tool-batch-cron-20260512T1427 -batch-limit 1`

Validation output:

- `Analyzed 1 replay(s): 1 succeeded, 0 failed. Index: /tmp/replay-tool-batch-cron-20260512T1427/index.json`
- Wrote `/tmp/replay-tool-batch-cron-20260512T1427/index.json`.
- Wrote one per-round JSON for the first zip entry, about 22 MB.
- Index sample: match `fb299304-4ca5-459a-89a9-ab2608ddaa69`, map `FortressY10`, mode `Bomb`, 10 players, 7 kills, 4 DBNOs.

Note: the default Go build cache path was read-only in this workspace, so tests were run with `GOCACHE=/tmp/replay-tool-gocache`.
