# Conservative ML dataset export (schema 1)

Build the standalone command; it does not change the replay parser:

```sh
go build -o dataset-export ./cmd/dataset-export
./dataset-export -out ./dataset ./analyses/Match*.json
```

Pass explicit analysis JSON files (the normal `header` + `analysis` wrapper), not summary JSON or `*-header.json`. An output directory must not exist. Files are sorted for deterministic processing and CSV/JSON output, staged in a sibling temporary directory, then renamed on success. CSV files use UTF-8, standard quoting and headers even when empty. Do not import replay usernames into a spreadsheet as formulas; treat all string columns as literal data.

Exit status 0 means the export succeeded without rejected inputs, not that every possible ML task is supported. Exit 2 means some inputs were rejected or no rounds were accepted; inspect the written quality report. Exit 1 indicates an operational failure. Rejected inputs never contribute rows. Duplicate `(matchId, roundNumber)` rounds are rejected, even if filenames differ, to prevent silent double counting. Do not batch old and re-parsed versions of the same rounds together.

## Tables and availability

- `round_features.csv`: strictly allowlisted context only: map, mode, game version, zero-based round number, and grouping keys. Team scores and outcomes never enter this table. Validate whether each context field is available at your intended prediction cutoff.
- `players.csv`: roster and observed final operator/spawn context. This is an observation table, **not pre-pick features**. `explicit_initial_operator` is populated only if actually present in the header. Missing initial operator is never filled from the final operator. Even an explicit initial operator is not necessarily available at a pre-pick cutoff.
- `entities.csv`: one row per non-player track, including tracks with zero frames. Type and spawn name retain parser classification; they are not confirmed placements or ownership. Track ordinals disambiguate repeated IDs inside a round.
- `player_observations.csv`, `entity_observations.csv`: individual source-order frames, raw binary offsets and positions. Indices are source observation ordinals, **not time or tick numbers**. Repeated IDs and frames are retained, not silently deduplicated. A player index must reference the header roster; invalid indices are blank and warned. The source parser's index correspondence is assumed, not independently established.
- `round_labels.csv`: post-round outcome plus header team 0/1 scores. Scores are post-round cumulative scores, never prior scores. Invalid/missing winners and contradictions with header team `won` evidence produce a missing winner and status. Other outcomes are explicitly `analysis_outcome_unverified`; exporter consistency checks are not game-truth validation.
- `provenance.csv`: exact input JSON SHA-256, source path, schema version, clock status, raw duration. `-parser-version COMMIT_OR_VERSION` is optional caller-supplied provenance for the parser that generated the inputs, not the current exporter. Unknown parser and `.rec` checksums remain blank, not fabricated. The JSON digest is **not** a replay-file checksum.
- `quality_report.json`: accepted/rejected counts, missingness/quarantine counts, source-specific warnings/errors, and mandatory downstream restrictions.

Missing values are blank CSV cells, distinct from explicit numeric zero and `false`. Incomplete XYZ triples are blanked together. Positions beyond ±1000 units on any axis are quarantined by default; `-coordinate-limit` changes that heuristic. Boundary values are included. This is a broad numeric sanity filter, not map geometry validation: plausible-but-wrong data can still pass. Original evidence is retained in the checksum-addressed input; it is not copied into the CSV's clean coordinate fields.

## Mandatory model-quality gates

1. Split train/validation/test **by match_id**, never by frames or rounds independently. `round_id` is the JSON encoding `[match_id, zero_based_round_number]` to avoid delimiter collisions. It is a join key, not a model feature. Player identity can additionally cause cross-match leakage; use player-grouped evaluation when testing generalization to unseen players.
2. Temporal features are blocked for schema 1. `raw_time_secs` and `raw_round_duration` are audit evidence only. They are not elapsed clocks, and zero is not assumed to mean missing. Missing/null time is marked separately. No speed, timing windows, ordering across tracks, placement timestamps, or time-based joins are produced, even if a numeric time looks plausible.
3. Entity spawn/classification/position observations do not establish a gadget deployment or exact site placement. No ownership or placement feature is inferred.
4. Final operators, observed spawn, outcomes, scoreboards and full-round observations must not be fed into a pre-round/pre-pick model. The separation is deliberate; joining labels/observations does not make them prediction-time-safe.
5. Missing map/version/roster data can require task-specific rejection. This exporter is a conservative foundation, not a universal training-admission policy. Record input parser version where known and preserve source JSONs.

## Verification

```sh
go test ./dataset ./cmd/dataset-export
go test ./...
go build ./...
go vet ./...
```

Unit coverage includes malformed/trailing/overflow JSON, required grouping identity, duplicate rounds and deterministic output, zero/false versus missing/null, invalid roster references, coordinate boundaries/quarantine, unknown/conflicting outcome labels, non-overwrite behavior and feature/label separation. Real smoke tests should pass explicit `Match*.json` files while excluding header-only and aggregate files.

### Camera-frame exclusion

Player observations preserve the nullable `is_camera` discriminator and carry `actor_position_status`. Frames explicitly tagged as camera/drone view (`isCamera: true`) have XYZ blanked and `excluded_camera` status: their coordinates may be copied actor coordinates, not actual actor movement. The report counts these as `camera_positions_excluded` separately from invalid numeric positions. An explicit false permits only `observed_unvalidated`, not validated physical position. An absent/null flag remains `unknown_camera_discriminator`: older parser JSON uses omission for false, but the exporter cannot infer that convention for arbitrary inputs. Do not treat unknown rows as confirmed actor evidence without validating their producing parser. The raw position status and source JSON remain available for audit.
