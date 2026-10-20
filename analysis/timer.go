package analysis

import (
	"encoding/binary"
	"math"
)

// ExtractTimerTicks scans for round timer ticks.
// Pattern: 1F 07 EF C9 04 [seconds u32 LE]
func ExtractTimerTicks(data []byte) []TimerTick {
	pat := []byte{0x1F, 0x07, 0xEF, 0xC9}
	var ticks []TimerTick

	for i := 0; i+9 <= len(data); i++ {
		if data[i] != pat[0] || data[i+1] != pat[1] || data[i+2] != pat[2] || data[i+3] != pat[3] {
			continue
		}
		if data[i+4] != 0x04 {
			continue
		}
		seconds := binary.LittleEndian.Uint32(data[i+5 : i+9])
		if seconds > 600 { // sanity: no round lasts > 10 minutes
			continue
		}
		ticks = append(ticks, TimerTick{
			Offset:  int64(i),
			Seconds: float32(seconds),
		})
	}

	return ticks
}

// BuildTimerPhases groups observed countdown spans, not validated game phases.
// A gap > 5 seconds splits spans heuristically; it does not establish phase identity.
func BuildTimerPhases(ticks []TimerTick) []TimerPhase {
	// Filter sentinels (seconds=0 at low offsets)
	var real []TimerTick
	for _, t := range ticks {
		if t.Offset > 1000 && t.Seconds > 0 {
			real = append(real, t)
		}
	}
	if len(real) < 2 {
		return nil
	}

	var phases []TimerPhase
	phaseStart := real[0]
	prevTick := real[0]

	for i := 1; i < len(real); i++ {
		gap := math.Abs(float64(real[i].Seconds - prevTick.Seconds))
		if gap > 5 {
			// Phase boundary
			dur := math.Abs(float64(phaseStart.Seconds - prevTick.Seconds))
			if dur >= 2 { // skip phases < 2s
				phases = append(phases, TimerPhase{
					Name:     "unknown",
					StartSec: phaseStart.Seconds,
					EndSec:   prevTick.Seconds,
					Duration: float32(dur),
				})
			}
			phaseStart = real[i]
		}
		prevTick = real[i]
	}

	// Final phase
	dur := math.Abs(float64(phaseStart.Seconds - prevTick.Seconds))
	if dur >= 2 {
		phases = append(phases, TimerPhase{
			Name:     "unknown",
			StartSec: phaseStart.Seconds,
			EndSec:   prevTick.Seconds,
			Duration: float32(dur),
		})
	}

	return phases
}

// RoundDurationFromTicks estimates observed countdown coverage, not round wall time.
func RoundDurationFromTicks(ticks []TimerTick) float32 {
	phases := BuildTimerPhases(ticks)
	total := float32(0)
	for _, p := range phases {
		total += p.Duration
	}
	return total
}

// AssignFrameTimes deliberately leaves elapsed time unavailable. Binary offsets
// are storage locations, not a clock; timer and position records can be separate streams.
// Deprecated numeric fields remain zero in Go and serialize as null.
func AssignFrameTimes(tracks []*internalTrack, ticks []TimerTick, totalDuration float32) {
	for _, tr := range tracks {
		for i := range tr.Frames {
			tr.Frames[i].TimeSecs = 0
		}
	}
}

// BuildTickElapsedMap is retained for source compatibility only. No supported
// offset-to-clock mapping exists. Zero is an unavailable sentinel, not elapsed time.
// Deprecated: inspect RoundAnalysis.Timing; never use this result for alignment.
func BuildTickElapsedMap(ticks []TimerTick, totalDuration float32) func(int64) float64 {
	return buildTickElapsedMap(ticks, totalDuration)
}
func buildTickElapsedMap(ticks []TimerTick, totalDuration float32) func(int64) float64 {
	return func(int64) float64 { return 0 }
}

func AssignHealthTimes(updates []HealthUpdate, ticks []TimerTick, totalDuration float32) {
	for i := range updates {
		updates[i].TimeSecs = 0
	}
}
func AssignAmmoTimes(events []AmmoEvent, ticks []TimerTick, totalDuration float32) {
	for i := range events {
		events[i].TimeSecs = 0
	}
}
