# PR Notes — Prefix Validation Report

## Summary

Adds `cmd/prefixreport`, a small additive CLI for empirical SPAWN entity ID prefix validation across `.rec` files, replay ZIPs, and directories.

The tool emits JSON or CSV grouped by source/version/round with dominant and secondary SPAWN prefixes, counts, and conservative warnings. It intentionally avoids parser-classification claims.

## Key commands

```bash
go run ./cmd/prefixreport -limit 10 -format json /path/to/replay.zip > /tmp/prefixreport.json
go run ./cmd/prefixreport -limit 10 -format csv /path/to/replays > /tmp/prefixreport.csv
```

## Validation checklist

- `gofmt` on the new CLI
- `go test ./...`
- Local run against `/home/vqx/openclaw-workspace/data/r6-replays/replays/BR62026_SAL_PO4_TLAvFAZE.zip`

## Notes for reviewers

- Uses `dissect.NewReader` for replay decompression/header metadata and scans the decompressed buffer exposed by `Reader.Write`.
- The scan reads the high 16 bits of the entity ID located 12 bytes before the SPAWN archetype `61 73 85 FE`.
- Reports are empirical and warning-oriented; they do not assert parser correctness or season-wide prefix rules.
