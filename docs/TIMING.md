# Timing safety contract

This change prevents false precision. It does **not** recover an accurate replay clock.

## Root cause

The old code interpolated decompressed byte offsets between timer ticks, or stretched a
stream's min/max offsets over an estimated round duration. Storage order and byte volume
are not elapsed time. Different streams occupy different regions, and even overlapping
regions do not establish temporal correspondence. The former eligibility check accepted
any timer below the maximum frame offset, including an isolated early tick followed by
a large byte gap. On the supplied 19-round corpus, 15 old outputs placed every player
frame below one second despite rounds lasting minutes. Border R01 previously reported
154 seconds and frame times approximately 0.00255–0.86927 seconds.

The other erroneous conversion was `observedRoundDuration - countdown`: an observed
154-second span and a countdown of 96 produced 58, without establishing the phase's
initial clock, its elapsed origin, reset behavior, or sampling validity. Countdown
values alone do not disambiguate preparation, action, pauses or post-plant time.

## Output contract and compatibility

- `analysis.timing.elapsedStatus` is `unavailable`; `durationStatus` is `estimated`.
- Elapsed `timeSecs`, `killedAtSecs`, and related derived time fields serialize as
  explicit JSON `null`, never fabricated zero or interpolated seconds. This is an
  intentional JSON compatibility change: clients must accept null and must not coerce
  it to zero. Legacy numeric Go fields remain only for source compatibility; zero is
  not a valid elapsed time and callers must inspect timing metadata.
- `roundDuration` is retained as a heuristic sum of observed countdown spans, not
  authoritative wall time. `timerPhases[].name` is `unknown`, not prep/action.
- Raw `timerTicks` (offset and countdown), stream offsets/sequences, health properties,
  and binary properties are preserved. `rawCountdownSecs` preserves the library value
  for game events, library shots and operator swaps, without validating its freshness
  or phase. A raw zero can mean absent/default data, not proven round end.
- Existing top-level match feedback and defuser `timeSecs`, and death timing
  `lastMovementTimeSec`, are **raw countdowns**, not elapsed clocks. Binary
  `roundTimeMs` and health `healthTime` are raw properties, not alignment guarantees.
- Game-event order follows library observation order, not fabricated time sorting.
  Raw binary action detections are retained without time-window deduplication; these
  may contain duplicate candidates and are not guaranteed unique gameplay actions.

## Intentionally unavailable derived features

Cross-stream hit attribution, shot damage estimates, trade windows, reinforcement
locations, spectator periods, bomb-plant positions, and nearest-at-spawn barricade
ownership are disabled without a validated clock. Prep-phase bomb-site centers are
also unavailable (`centerStatus: unavailable`), while the header site label remains.
Binary ammo-to-position reconstructed `shots` are disabled because nearest byte offset
is not a valid cross-stream spatial association; `libraryShots` are retained as
library-derived observations, not independently validated positions at shot time. Equipment switches cannot distinguish
initialization from in-round changes and remain unavailable. Their disappearance is a
safety/availability regression, not proof those gameplay events did not occur. Library-derived
shots, raw feedback, health, ammo, spatial frames and event types remain available. Header
and outcome computation are retained; outcome heuristics are not newly validated here.

## Evidence needed to restore timing

Decode a shared tick/frame clock and explicit phase transitions, prove associations
across position, camera, shot, ammo, health and feedback streams, and validate against
independently observed replay/game timing. Require coverage and reset tests across
formats before emitting non-null elapsed values. Do not substitute guessed FPS,
file-size fractions, countdown subtraction, or stretched min/max ranges.

Tests cover terminal timer extraction, separate/overlapping/out-of-range streams,
null serialization with raw evidence and uint64 preservation, unknown phase identity,
and disabling time-dependent enrichment. Real-sample parsing is not visual/game validation.

The timing changes are intentionally not an assertion that every legacy estimate was
numerically wrong. They remove unsupported confidence across all replay formats until
there is a validated model. `TimeSecs` marshalling is currently always null, including
when a caller manually fills the legacy Go fields; setting metadata alone does not
activate timing support.
