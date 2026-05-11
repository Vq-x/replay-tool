# SPAWN Prefix Report

`cmd/prefixreport` is an additive investigation tool for validating the entity ID prefix observed around SPAWN records in `.rec` replays. It does **not** classify parser correctness or infer a season rule; it only reports empirical counts from files you scan.

## What it scans

For each replay, the tool uses `dissect.NewReader` to decompress and parse the replay header, then scans the decompressed bytes for the SPAWN archetype:

```text
61 73 85 FE
```

For every hit, it reads the entity ID at `SPAWN offset - 12` and reports the high 16-bit prefix as `0xNNNN`.

## Inputs

The tool accepts any mix of:

- `.rec` files
- replay `.zip` archives containing `.rec` files
- directories, recursively scanned for `.rec` and `.zip`

Scanning is bounded by `-limit` to keep accidental large crawls manageable.

## Usage

```bash
go run ./cmd/prefixreport -limit 50 -format json /path/to/replay.zip > prefix-report.json
go run ./cmd/prefixreport -limit 25 -format csv /path/to/replays/ > prefix-report.csv
```

Flags:

- `-format json|csv` — output format, default `json`
- `-limit N` — maximum number of `.rec` files to scan, default `200`

## JSON output

JSON output contains top-level scan metadata, optional top-level `warnings` (for discovery/scan-limit/read issues), and `groups`. Groups are keyed by:

- source path (`.rec` path or containing `.zip` path)
- game version
- code version
- round number from the replay header

Each group includes:

- `fileCount` — replay files represented in the group
- `spawnCount` — total SPAWN hits
- `dominantPrefix` — most frequent observed entity ID prefix
- `secondaryPrefixes` — all other observed prefixes, descending by count
- `counts` — full prefix count map
- `warnings` — notes such as no SPAWN records or mixed prefixes

Example shape:

```json
{
  "limit": 50,
  "scanned": 3,
  "groups": [
    {
      "source": "match.zip",
      "version": "Y10S4",
      "codeVersion": 123456,
      "round": 1,
      "fileCount": 1,
      "spawnCount": 240,
      "dominantPrefix": { "prefix": "0xF006", "count": 230 },
      "secondaryPrefixes": [{ "prefix": "0xF005", "count": 10 }],
      "counts": { "0xF006": 230, "0xF005": 10 },
      "warnings": ["multiple SPAWN entity prefixes observed; report is empirical only"]
    }
  ]
}
```

## CSV output

CSV columns:

```text
source,version,codeVersion,round,fileCount,spawnCount,dominantPrefix,dominantCount,secondaryPrefixes,warnings
```

Secondary prefixes are encoded as semicolon-separated `prefix:count` pairs.

## Interpretation notes

This report is intentionally conservative:

- It validates observed SPAWN entity ID prefixes per source/version/round.
- It avoids claiming whether parser classification is correct.
- Mixed prefixes are warnings, not failures.
- Counts can include every SPAWN-like archetype hit the binary scan sees; treat this as an investigation aid and cross-check with parser behavior before changing decode logic.
