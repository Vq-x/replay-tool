package analysis

import "encoding/json"

// TimingQuality states whether fields can be used on a shared elapsed-time axis.
// Raw countdowns, record offsets, sequences and timer spans remain audit evidence.
type TimingQuality struct {
	ElapsedStatus  string `json:"elapsedStatus"`
	DurationStatus string `json:"durationStatus"`
	Source         string `json:"source"`
	Reason         string `json:"reason"`
}

func UnavailableTiming() TimingQuality {
	return TimingQuality{
		ElapsedStatus:  "unavailable",
		DurationStatus: "estimated",
		Source:         "raw_countdown_spans",
		Reason:         "Binary streams have no validated shared clock; byte offsets and countdown values cannot establish elapsed alignment. Duration is observed countdown coverage only.",
	}
}

// Numeric Go timing fields are retained for source compatibility only. Their JSON
// representation is explicitly null until a validated clock model is implemented.
// In particular, zero must not silently mean the beginning of a round.

func (v HitEvent) MarshalJSON() ([]byte, error) {
	type raw HitEvent
	return json.Marshal(struct {
		raw
		ShotTimeSecs *float64 `json:"shotTimeSecs"`
		HitTimeSecs  *float64 `json:"hitTimeSecs"`
	}{raw: raw(v)})
}

func (v TradeKill) MarshalJSON() ([]byte, error) {
	type raw TradeKill
	return json.Marshal(struct {
		raw
		TraderTimeSecs *float64 `json:"traderTimeSecs"`
		TradedTimeSecs *float64 `json:"tradedTimeSecs"`
		WindowSecs     *float64 `json:"windowSecs"`
	}{raw: raw(v)})
}

func (v ReinforceEvent) MarshalJSON() ([]byte, error) {
	type raw ReinforceEvent
	return json.Marshal(struct {
		raw
		TimeSecs *float64 `json:"timeSecs"`
	}{raw: raw(v)})
}

func (v SpectatorPeriod) MarshalJSON() ([]byte, error) {
	type raw SpectatorPeriod
	return json.Marshal(struct {
		raw
		StartSecs *float64 `json:"startSecs"`
		EndSecs   *float64 `json:"endSecs"`
	}{raw: raw(v)})
}

func (v BombPlantInfo) MarshalJSON() ([]byte, error) {
	type raw BombPlantInfo
	return json.Marshal(struct {
		raw
		TimeSecs *float64 `json:"timeSecs"`
	}{raw: raw(v)})
}

func (v ShotDamage) MarshalJSON() ([]byte, error) {
	type raw ShotDamage
	return json.Marshal(struct {
		raw
		ShotTimeSecs *float64 `json:"shotTimeSecs"`
	}{raw: raw(v)})
}

func (v PosFrame) MarshalJSON() ([]byte, error) {
	type raw PosFrame
	return json.Marshal(struct {
		raw
		TimeSecs *float64 `json:"timeSecs"`
	}{raw: raw(v)})
}

func (v PlayerTrack) MarshalJSON() ([]byte, error) {
	type raw PlayerTrack
	return json.Marshal(struct {
		raw
		KilledAt *float64 `json:"killedAtSecs"`
	}{raw: raw(v)})
}

func (v AmmoEvent) MarshalJSON() ([]byte, error) {
	type raw AmmoEvent
	return json.Marshal(struct {
		raw
		TimeSecs *float64 `json:"timeSecs"`
	}{raw: raw(v)})
}

func (v ShotEvent) MarshalJSON() ([]byte, error) {
	type raw ShotEvent
	return json.Marshal(struct {
		raw
		TimeSecs *float64 `json:"timeSecs"`
	}{raw: raw(v)})
}

func (v HealthUpdate) MarshalJSON() ([]byte, error) {
	type raw HealthUpdate
	return json.Marshal(struct {
		raw
		TimeSecs *float64 `json:"timeSecs"`
	}{raw: raw(v)})
}

func (v HealthEvent) MarshalJSON() ([]byte, error) {
	type raw HealthEvent
	return json.Marshal(struct {
		raw
		TimeSecs *float64 `json:"timeSecs"`
	}{raw: raw(v)})
}

func (v BinaryMatchEvent) MarshalJSON() ([]byte, error) {
	type raw BinaryMatchEvent
	return json.Marshal(struct {
		raw
		TimeSecs *float64 `json:"timeSecs"`
	}{raw: raw(v)})
}

func (v LibraryCameraFrame) MarshalJSON() ([]byte, error) {
	type raw LibraryCameraFrame
	return json.Marshal(struct {
		raw
		TimeSecs *float64 `json:"timeSecs"`
	}{raw: raw(v)})
}

func (v LibraryShotEntry) MarshalJSON() ([]byte, error) {
	type raw LibraryShotEntry
	return json.Marshal(struct {
		raw
		TimeSecs *float64 `json:"timeSecs"`
	}{raw: raw(v)})
}

func (v LibraryAmmoUpdate) MarshalJSON() ([]byte, error) {
	type raw LibraryAmmoUpdate
	return json.Marshal(struct {
		raw
		TimeSecs *float64 `json:"timeSecs"`
	}{raw: raw(v)})
}

func (v LibraryGameAction) MarshalJSON() ([]byte, error) {
	type raw LibraryGameAction
	return json.Marshal(struct {
		raw
		TimeSecs *float64 `json:"timeSecs"`
	}{raw: raw(v)})
}

func (v GameAction) MarshalJSON() ([]byte, error) {
	type raw GameAction
	return json.Marshal(struct {
		raw
		TimeSecs *float64 `json:"timeSecs"`
	}{raw: raw(v)})
}

func (v ScoreUpdateEvent) MarshalJSON() ([]byte, error) {
	type raw ScoreUpdateEvent
	return json.Marshal(struct {
		raw
		TimeSecs *float64 `json:"timeSecs"`
	}{raw: raw(v)})
}

func (v DroneEventEntry) MarshalJSON() ([]byte, error) {
	type raw DroneEventEntry
	return json.Marshal(struct {
		raw
		TimeSecs *float64 `json:"timeSecs"`
	}{raw: raw(v)})
}

func (v OperatorSwapEvent) MarshalJSON() ([]byte, error) {
	type raw OperatorSwapEvent
	return json.Marshal(struct {
		raw
		TimeSecs *float64 `json:"timeSecs"`
	}{raw: raw(v)})
}

func (v GameEvent) MarshalJSON() ([]byte, error) {
	type raw GameEvent
	return json.Marshal(struct {
		raw
		TimeSecs *float64 `json:"timeSecs"`
	}{raw: raw(v)})
}

func (v DestructionEvent) MarshalJSON() ([]byte, error) {
	type raw DestructionEvent
	return json.Marshal(struct {
		raw
		TimeSecs *float64 `json:"timeSecs"`
	}{raw: raw(v)})
}

func (v ReviveEvent) MarshalJSON() ([]byte, error) {
	type raw ReviveEvent
	return json.Marshal(struct {
		raw
		TimeSecs *float64 `json:"timeSecs"`
	}{raw: raw(v)})
}

func (v EquipmentSwitchEvent) MarshalJSON() ([]byte, error) {
	type raw EquipmentSwitchEvent
	return json.Marshal(struct {
		raw
		TimeSecs *float64 `json:"timeSecs"`
	}{raw: raw(v)})
}
