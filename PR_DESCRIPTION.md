# PR Description: `tooling: add bounded corpus hash report for entity research`

## Suggested title

`tooling: add bounded corpus hash report for entity research`

## Copy-paste PR body

```markdown
## Summary

- Add `cmd/hashreport`, an offline research command that scans bounded replay corpus samples for SPAWN counter/hash evidence.
- Support `.rec` files, zip archives containing `.rec` members, and directories, streaming zip members directly without unpacking or copying the corpus.
- Emit JSON summaries or CSV evidence rows covering SPAWN counters, `(counter, hashA, hashB)` distributions, runtime tracking status, frame/lifetime stats, health-event counts, and conservative candidate labels.
- Document the workflow in `docs/HASH_REPORT.md`, link the tool from the README, and add a roadmap TODO for expanding the unknown entity hash catalogue.

This is validation tooling only: it does not change runtime parser behavior, entity classification, or public output schemas. It is intended to support follow-up entity/hash research and to complement the SpawnHashA/drone/projectile-VFX mapping work in PR #7 with bounded corpus evidence.

## Details

`cmd/hashreport` walks a limited replay sample using `-max-archives` and `-max-rounds` defaults so local corpus scans stay intentional and reviewable. For each round it:

- extracts SPAWN records from the raw replay bytes;
- joins those records with parsed tracked entities and player position data where possible;
- aggregates counter-level and hash-pair-level distributions;
- highlights unknown or untracked SPAWN evidence; and
- labels only conservative research candidates such as `standard_drone_candidate` and `projectile_vfx_candidate`.

The JSON output is meant for aggregate review, while `-format csv` makes it easier to inspect unknown/tracked-missing evidence in spreadsheets or ad-hoc scripts.

## Test plan

- `GOCACHE=/tmp/go-cache go test ./...`
- `GOCACHE=/tmp/go-cache go run ./cmd/hashreport -max-archives 1 -max-rounds 1 /home/vqx/openclaw-workspace/data/r6-replays/replays`
  - scanned 1 round, failed 0
  - observed 16 counter summaries, 100 hash summaries, and 371 unknown/tracked-missing evidence rows in the sampled replay
- `GOCACHE=/tmp/go-cache go run ./cmd/hashreport -format csv -max-archives 1 -max-rounds 1 /home/vqx/openclaw-workspace/data/r6-replays/replays`
  - emitted CSV headers and evidence rows for unknown/tracked-missing SPAWN records
- `GOCACHE=/tmp/go-cache go run ./cmd/hashreport -max-archives 3 -max-rounds 3 /home/vqx/openclaw-workspace/data/r6-replays/replays/BR62026_SAL_PO4_TLAvFAZE.zip /home/vqx/openclaw-workspace/data/r6-replays/replays/BR62026_NAL_DAY7_M80vREBELLION.zip /home/vqx/openclaw-workspace/data/r6-replays/replays/BR62026_NAL_DAY8_DZvWC.zip`
  - scanned 3 Y11 rounds, failed 0
  - observed candidate evidence including `standard_drone_candidate` and `projectile_vfx_candidate`
```

## Reviewer notes

- The command is intentionally scoped as an offline `cmd/` research helper; no parser classifications are changed in this branch.
- Candidate labels use `_candidate` suffixes on purpose. Runtime naming/mapping should remain in dedicated parser PRs after corpus validation.
- The sample commands reference Tyler's local replay corpus path for validation evidence; upstream users can substitute their own corpus directory or individual `.rec`/`.zip` files.
