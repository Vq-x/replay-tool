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

## Upstream PR Description

Use [`PR_DESCRIPTION.md`](PR_DESCRIPTION.md) for the polished copy-paste PR body.

Suggested PR title:

`tooling: add bounded corpus hash report for entity research`

## Test Evidence

- `GOCACHE=/tmp/go-cache go test ./...`
- `GOCACHE=/tmp/go-cache go run ./cmd/hashreport -max-archives 1 -max-rounds 1 /home/vqx/openclaw-workspace/data/r6-replays/replays`
  - scanned 1 round, failed 0
  - observed 16 counter summaries, 100 hash summaries, and 371 unknown/tracked-missing evidence rows
  - wrote `/tmp/hashreport-subagent-sample.json`
- `GOCACHE=/tmp/go-cache go run ./cmd/hashreport -format csv -max-archives 1 -max-rounds 1 /home/vqx/openclaw-workspace/data/r6-replays/replays`
  - emitted CSV headers and evidence rows for unknown/tracked-missing records
- `GOCACHE=/tmp/go-cache go run ./cmd/hashreport -max-archives 3 -max-rounds 3 /home/vqx/openclaw-workspace/data/r6-replays/replays/BR62026_SAL_PO4_TLAvFAZE.zip /home/vqx/openclaw-workspace/data/r6-replays/replays/BR62026_NAL_DAY7_M80vREBELLION.zip /home/vqx/openclaw-workspace/data/r6-replays/replays/BR62026_NAL_DAY8_DZvWC.zip`
  - scanned 3 Y11 rounds, failed 0
  - wrote `/tmp/hashreport-y11-3rounds-subagent.json`
  - surfaced candidate evidence including `standard_drone_candidate` and `projectile_vfx_candidate`

## Reviewer Notes

- This branch adds offline validation tooling only; it does not alter parser output or runtime entity classification.
- Candidate labels intentionally keep conservative `_candidate` wording. Runtime mappings belong in targeted parser changes after corpus validation.
- The sample validation paths are local corpus paths; upstream reviewers can substitute any `.rec`, `.zip`, or corpus directory.
