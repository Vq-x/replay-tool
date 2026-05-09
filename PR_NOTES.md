# PR Notes

## Summary

Adds `cmd/hashreport`, a bounded offline corpus report command for SPAWN
counter/hash research. It scans `.rec` files directly and `.rec` members inside
zip archives without copying or unpacking Tyler's local corpus.

The report complements active PR #7 (`feat(spawn): map drone + projectile-VFX
hashes, surface SpawnHashA`) by producing validation evidence instead of adding
runtime classification fields or mappings. It summarizes SPAWN counters,
`hashA`/`hashB` distributions, tracked/runtime entity types, frame counts,
lifetimes, health event counts, and conservative candidate labels.

Docs were added in `docs/HASH_REPORT.md`, with README updates for the new RE
tool and the unknown-hash research TODO.

## Test Evidence

- `GOCACHE=/tmp/go-cache go test ./...`
- `GOCACHE=/tmp/go-cache go run ./cmd/hashreport -max-archives 1 -max-rounds 1 /home/vqx/openclaw-workspace/data/r6-replays/replays`
  - scanned 1 round, failed 0
  - wrote `/tmp/hashreport-sample.json`
- `GOCACHE=/tmp/go-cache go run ./cmd/hashreport -format csv -max-archives 1 -max-rounds 1 /home/vqx/openclaw-workspace/data/r6-replays/replays`
  - emitted CSV rows for unknown/tracked-missing evidence
- `GOCACHE=/tmp/go-cache go run ./cmd/hashreport -max-archives 3 -max-rounds 3 /home/vqx/openclaw-workspace/data/r6-replays/replays/BR62026_SAL_PO4_TLAvFAZE.zip /home/vqx/openclaw-workspace/data/r6-replays/replays/BR62026_NAL_DAY7_M80vREBELLION.zip /home/vqx/openclaw-workspace/data/r6-replays/replays/BR62026_NAL_DAY8_DZvWC.zip`
  - scanned 3 Y11 rounds, failed 0
  - wrote `/tmp/hashreport-y11-3rounds.json`
  - surfaced `standard_drone_candidate` and `projectile_vfx_candidate` records

## Suggested PR Title

`tooling: add bounded corpus hash report for entity research`

## Suggested PR Body

```markdown
## Summary

- add `cmd/hashreport` to scan bounded `.rec`/zip corpus samples for SPAWN
  counter/hash evidence
- report counter/hash distributions, runtime classifications, frame counts,
  lifetimes, and candidate labels as JSON or CSV
- document the workflow in `docs/HASH_REPORT.md` and link it from the README

This complements PR #7 by providing validation tooling for SpawnHashA and
unknown entity research without changing runtime entity classification.

## Test plan

- `GOCACHE=/tmp/go-cache go test ./...`
- `GOCACHE=/tmp/go-cache go run ./cmd/hashreport -max-archives 1 -max-rounds 1 /home/vqx/openclaw-workspace/data/r6-replays/replays`
- `GOCACHE=/tmp/go-cache go run ./cmd/hashreport -format csv -max-archives 1 -max-rounds 1 /home/vqx/openclaw-workspace/data/r6-replays/replays`
- `GOCACHE=/tmp/go-cache go run ./cmd/hashreport -max-archives 3 -max-rounds 3 /home/vqx/openclaw-workspace/data/r6-replays/replays/BR62026_SAL_PO4_TLAvFAZE.zip /home/vqx/openclaw-workspace/data/r6-replays/replays/BR62026_NAL_DAY7_M80vREBELLION.zip /home/vqx/openclaw-workspace/data/r6-replays/replays/BR62026_NAL_DAY8_DZvWC.zip`
```
