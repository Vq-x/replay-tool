package main

import (
	"github.com/wnc-replay/replay-tool/analysis"
	"github.com/wnc-replay/replay-tool/dissect"
	"testing"
)

func TestUnavailableClockDisablesTemporalEnrichment(t *testing.T) {
	a := &analysis.RoundAnalysis{Timing: analysis.UnavailableTiming(), LibraryShots: []analysis.LibraryShotEntry{{PlayerIndex: 0, TimeSecs: 58}}, GameEvents: []analysis.GameEvent{{Type: "kill", Text: "A killed B", TimeSecs: 58}}}
	out := FullOutput{Analysis: a, Header: HeaderInfo{Players: []PlayerInfoHeader{{Username: "A"}, {Username: "B"}}}}
	enrichAnalysis(&out, &dissect.Reader{})
	if len(a.Hits) > 0 || len(a.Trades) > 0 || len(a.ShotDamages) > 0 || len(a.SpectatorPeriods) > 0 || a.BombPlant != nil || len(a.Reinforcements) > 0 {
		t.Fatal("temporal enrichment ran without a validated clock")
	}
}

func TestBombSitePreservesLabelWithoutInventingCenter(t *testing.T) {
	a := &analysis.RoundAnalysis{Timing: analysis.UnavailableTiming(), Players: []analysis.PlayerTrack{{PlayerIndex: 0, Frames: []analysis.PosFrame{{X: 100, Y: 100, Z: 100}}}}}
	site := classifyBombSite(a, []PlayerInfoHeader{{Spawn: "2F Office"}})
	if site == nil || site.Description != "2F Office" || site.CenterStatus != "unavailable" || site.CenterX != 0 || site.CenterY != 0 || site.CenterZ != 0 {
		t.Fatalf("invalid site center: %+v", site)
	}
}
