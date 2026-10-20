package analysis

import (
	"encoding/binary"
	"encoding/json"
	"testing"
)

func TestExtractTimerTickAtEnd(t *testing.T) {
	data := []byte{0x1f, 0x07, 0xef, 0xc9, 0x04, 0, 0, 0, 0}
	binary.LittleEndian.PutUint32(data[5:], 96)
	ticks := ExtractTimerTicks(data)
	if len(ticks) != 1 || ticks[0].Seconds != 96 {
		t.Fatalf("lost terminal raw timer: %v", ticks)
	}
}

func TestOffsetsNeverFabricateElapsedTime(t *testing.T) {
	ticks := []TimerTick{{Offset: 2000, Seconds: 180}, {Offset: 62000000, Seconds: 179}, {Offset: 63000000, Seconds: 26}}
	for _, offsets := range [][]int64{{3000, 54000000}, {0, 1}, {64000000, 65000000}} {
		tracks := []*internalTrack{{Frames: []PosFrame{{Offset: offsets[0], TimeSecs: 55}, {Offset: offsets[1], TimeSecs: 66}}}}
		AssignFrameTimes(tracks, ticks, 154)
		for _, f := range tracks[0].Frames {
			if f.TimeSecs != 0 {
				t.Fatal("invented elapsed time", f)
			}
		}
	}
	health := []HealthUpdate{{BinOffset: 56000000, TimeSecs: 44}, {BinOffset: 61000000, TimeSecs: 55}}
	AssignHealthTimes(health, ticks, 154)
	ammo := []AmmoEvent{{Offset: 2000, TimeSecs: 45}, {Offset: 3000, TimeSecs: 55}}
	AssignAmmoTimes(ammo, ticks, 154)
	if health[0].TimeSecs != 0 || health[1].TimeSecs != 0 || ammo[0].TimeSecs != 0 || ammo[1].TimeSecs != 0 {
		t.Fatal("unsafe offset fallback")
	}
	for _, off := range []int64{0, 2000, 30000000, 64000000} {
		if BuildTickElapsedMap(ticks, 154)(off) != 0 {
			t.Fatal("unsafe offset mapping")
		}
	}
}

func TestUnavailableTimeJSONPreservesEvidence(t *testing.T) {
	countdown := 96.0
	a := RoundAnalysis{Timing: UnavailableTiming(), RoundDuration: 154,
		TimerTicks:     []TimerTick{{Offset: 12345, Seconds: 96}},
		Players:        []PlayerTrack{{KilledAt: 42, Frames: []PosFrame{{Offset: 2345, TimeSecs: 0.87}}}},
		GameEvents:     []GameEvent{{Type: "kill", TimeSecs: 58, RawCountdownSecs: &countdown}},
		LibraryShots:   []LibraryShotEntry{{Seq: 77, TimeSecs: 58, RawCountdownSecs: &countdown}},
		BinaryFeedback: []BinaryMatchEvent{{WeaponID: 18446744073709551614}},
	}
	b, err := json.Marshal(a)
	if err != nil {
		t.Fatal(err)
	}
	var v map[string]json.RawMessage
	if err = json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	var players []struct {
		KilledAt *float64         `json:"killedAtSecs"`
		Frames   []map[string]any `json:"frames"`
	}
	json.Unmarshal(v["players"], &players)
	if players[0].KilledAt != nil || players[0].Frames[0]["timeSecs"] != nil || players[0].Frames[0]["offset"] != float64(2345) {
		t.Fatal(string(b))
	}
	var events []map[string]any
	json.Unmarshal(v["gameEvents"], &events)
	if events[0]["timeSecs"] != nil || events[0]["rawCountdownSecs"] != 96.0 {
		t.Fatal(string(b))
	}
	var feedback []struct {
		WeaponID uint64 `json:"weaponId"`
	}
	json.Unmarshal(v["binaryFeedback"], &feedback)
	if feedback[0].WeaponID != 18446744073709551614 {
		t.Fatal("lost uint64 precision")
	}
}

func TestCountdownSpansAreNotNamedGamePhases(t *testing.T) {
	ticks := []TimerTick{{Offset: 2000, Seconds: 45}, {Offset: 3000, Seconds: 42}, {Offset: 4000, Seconds: 180}, {Offset: 5000, Seconds: 177}}
	for _, p := range BuildTimerPhases(ticks) {
		if p.Name != "unknown" {
			t.Fatalf("unproven phase identity: %+v", p)
		}
	}
}

func TestEveryElapsedRecordSerializesNull(t *testing.T) {
	records := []any{
		PosFrame{TimeSecs: 1}, AmmoEvent{TimeSecs: 1}, ShotEvent{TimeSecs: 1},
		HealthUpdate{TimeSecs: 1}, HealthEvent{TimeSecs: 1}, BinaryMatchEvent{TimeSecs: 1},
		LibraryCameraFrame{TimeSecs: 1}, LibraryShotEntry{TimeSecs: 1}, LibraryAmmoUpdate{TimeSecs: 1},
		LibraryGameAction{TimeSecs: 1}, GameAction{TimeSecs: 1}, ScoreUpdateEvent{TimeSecs: 1},
		DroneEventEntry{TimeSecs: 1}, OperatorSwapEvent{TimeSecs: 1}, GameEvent{TimeSecs: 1},
		DestructionEvent{TimeSecs: 1}, ReviveEvent{TimeSecs: 1}, EquipmentSwitchEvent{TimeSecs: 1},
	}
	for _, r := range records {
		b, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		var v map[string]any
		if err = json.Unmarshal(b, &v); err != nil {
			t.Fatal(err)
		}
		value, present := v["timeSecs"]
		if !present || value != nil {
			t.Fatalf("%T leaked elapsed time: %s", r, b)
		}
	}
}
