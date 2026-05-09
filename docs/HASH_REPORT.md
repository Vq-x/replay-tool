# Corpus Hash Report

`cmd/hashreport` is an offline research helper for validating entity SPAWN
counter and hash classifications against a bounded local replay corpus. It does
not modify runtime parser behavior.

The tool accepts `.rec` files, `.zip` archives containing `.rec` members, or
directories. Zip members are streamed directly from the archive; the corpus is
not copied or unpacked.

## Usage

```bash
go run ./cmd/hashreport \
  -max-archives 3 \
  -max-rounds 3 \
  /home/vqx/openclaw-workspace/data/r6-replays/replays
```

Useful flags:

- `-max-archives`: maximum input `.zip`/`.rec` files to inspect. Defaults to 3.
- `-max-rounds`: maximum `.rec` rounds to parse across all inputs. Defaults to 3.
- `-format json|csv`: JSON summary or CSV rows for unknown/tracked-missing
  evidence. Defaults to JSON.
- `-include-known`: include all SPAWN records in JSON `records`, not just
  unknown or untracked evidence.

## Report Contents

The JSON output contains:

- `counters`: aggregate SPAWN counter counts, tracked/unknown entity counts,
  mean frame counts, and top `hashA` values.
- `hashes`: aggregate `(counter, hashA, hashB)` distributions, with conservative
  candidate labels for already observed research values.
- `unknowns`: per-entity evidence for runtime `unknown` entities or SPAWN
  records that did not become tracked entities.

Candidate labels intentionally use research wording such as
`standard_drone_candidate` and `projectile_vfx_candidate`. Runtime naming belongs
in parser changes such as PR #7; this command is meant to provide validation
evidence for those changes and for follow-up unknown-hash research.
