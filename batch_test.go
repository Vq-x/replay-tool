package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSanitizeOutputName(t *testing.T) {
	got := sanitizeOutputName("Team A/Map 1/Match-R01.rec")
	want := "Team-A-Map-1-Match-R01"
	if got != want {
		t.Fatalf("sanitizeOutputName() = %q, want %q", got, want)
	}
}

func TestBuildMatchSummaries(t *testing.T) {
	rounds := []RoundSummary{
		{OK: true, Source: "a.rec", MatchID: "m1", MapName: "Bank", GameMode: "Bomb", RoundNumber: 2, KillCount: 4, DBNOCount: 1},
		{OK: false, Source: "bad.rec", Error: "boom"},
		{OK: true, Source: "b.rec", MatchID: "m1", MapName: "Bank", GameMode: "Bomb", RoundNumber: 1, KillCount: 5, DBNOCount: 2},
	}
	got := buildMatchSummaries(rounds)
	if len(got) != 1 {
		t.Fatalf("len(buildMatchSummaries()) = %d, want 1", len(got))
	}
	if got[0].Rounds != 2 || got[0].KillCount != 9 || got[0].DBNOCount != 3 {
		t.Fatalf("summary = %+v, want aggregate counts", got[0])
	}
	if got[0].RoundNumbers[0] != 1 || got[0].RoundNumbers[1] != 2 {
		t.Fatalf("round numbers = %v, want sorted [1 2]", got[0].RoundNumbers)
	}
}

func TestDiscoverDirectoryReplays(t *testing.T) {
	dir := t.TempDir()
	paths := []string{
		filepath.Join(dir, "z.rec"),
		filepath.Join(dir, "nested", "a.REC"),
		filepath.Join(dir, "skip.txt"),
	}
	for _, p := range paths {
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := discoverDirectoryReplays(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len(discoverDirectoryReplays()) = %d, want 2", len(got))
	}
	if filepath.Base(got[0].Source) != "a.REC" || filepath.Base(got[1].Source) != "z.rec" {
		t.Fatalf("sources sorted unexpectedly: %#v", got)
	}
}
