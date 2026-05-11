## Summary

- add `cmd/prefixreport` for bounded SPAWN entity prefix validation over `.rec`, replay ZIP, or directory inputs
- emit JSON or CSV grouped by source/version/round with dominant prefix, secondary prefixes, counts, and warnings
- document usage and interpretation in `docs/PREFIX_REPORT.md`

## Testing

- `gofmt -w cmd/prefixreport/main.go`
- `go test ./...`
- `go run ./cmd/prefixreport -limit 3 -format json /home/vqx/openclaw-workspace/data/r6-replays/replays/BR62026_SAL_PO4_TLAvFAZE.zip > /tmp/prefixreport-sample.json`
