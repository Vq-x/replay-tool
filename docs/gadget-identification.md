# Gadget identification and ML data quality

The counter-independent SPAWN identifier lookup now keeps only unambiguous
hashes at the correct byte offset. In particular, `0x1CA56E9A` alone does not
uniquely identify a deployable shield or Shock Drone. A recognized two-hash
pair takes precedence over a single-hash match, allowing the Mira pair to be
identified without being masked by the shared first hash. Alibi's identifier
is checked at +56, not included in the +60 table.

This deliberately leaves ambiguous SPAWN names unresolved. Consumers must not
treat an unresolved name as evidence that no gadget exists. Existing entity
classification may still use separate heuristics. This change does not make
entity owner attribution, placement timing, or gadget coverage ground truth.

`ExtractSpawnHashA` continues to expose the raw +60 identifier for downstream
auditing. Tests use synthetic byte records to cover shared identifiers, stronger
pair matches, correct offsets, zero entity IDs and truncated inputs. Passing
these tests would validate lookup behavior, not real replay compatibility.

Before model training, visually compare representative replays with exported
entity tracks. Preserve unknown values. Do not interpret the first observation
as a guaranteed final placement or use future observations in earlier snapshots.
