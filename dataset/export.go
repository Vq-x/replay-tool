// Package dataset exports conservative, versioned tables from replay analysis JSON.
// Observations are deliberately separate from prediction-time features and labels.
package dataset

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
)

const SchemaVersion = "1"

type Options struct {
	OutputDir string
	// ParserVersion is caller-supplied provenance, not inferred from this exporter.
	ParserVersion string
	// CoordinateLimit is an absolute sanity bound, not a map geometry validator.
	CoordinateLimit float64
}
type Issue struct {
	Source string `json:"source"`
	Code   string `json:"code"`
	Detail string `json:"detail"`
}
type Report struct {
	SchemaVersion           string            `json:"schema_version"`
	AcceptedRounds          int               `json:"accepted_rounds"`
	RejectedInputs          int               `json:"rejected_inputs"`
	PlayerRows              int               `json:"player_rows"`
	PlayerObservations      int               `json:"player_observations"`
	EntityObservations      int               `json:"entity_observations"`
	InvalidPositions        int               `json:"invalid_positions"`
	MissingPositions        int               `json:"missing_positions"`
	CameraPositionsExcluded int               `json:"camera_positions_excluded"`
	MissingTimes            int               `json:"missing_times"`
	Errors                  []Issue           `json:"errors"`
	Warnings                []Issue           `json:"warnings"`
	Gates                   map[string]string `json:"gates"`
}
type player struct {
	Username        string `json:"username"`
	Operator        string `json:"operator"`
	InitialOperator string `json:"initialOperator"`
	Team            *int   `json:"teamIndex"`
	Attack          *bool  `json:"isAttack"`
	Spawn           string `json:"spawn"`
}
type team struct {
	Score *int  `json:"score"`
	Won   *bool `json:"won"`
}
type frame struct {
	IsCamera *bool    `json:"isCamera"`
	Offset   *int64   `json:"offset"`
	X        *float64 `json:"x"`
	Y        *float64 `json:"y"`
	Z        *float64 `json:"z"`
	Time     *float64 `json:"timeSecs"`
}
type track struct {
	ID     *uint64 `json:"entityId"`
	Index  *int    `json:"playerIndex"`
	Type   string  `json:"type"`
	Gadget string  `json:"spawnGadgetName"`
	Frames []frame `json:"frames"`
}
type input struct {
	Header *struct {
		Match   string   `json:"matchId"`
		Round   *int     `json:"roundNumber"`
		Map     string   `json:"mapName"`
		Version string   `json:"gameVersion"`
		Mode    string   `json:"gameMode"`
		Players []player `json:"players"`
		Teams   []team   `json:"teams"`
	} `json:"header"`
	Analysis *struct {
		Players  []track  `json:"players"`
		Entities []track  `json:"entities"`
		Duration *float64 `json:"roundDuration"`
		Outcome  *struct {
			Winner    *int   `json:"winningTeam"`
			Condition string `json:"winCondition"`
		} `json:"outcome"`
	} `json:"analysis"`
}
type table struct {
	file *os.File
	csv  *csv.Writer
}

func (t *table) row(v ...string) error { return t.csv.Write(v) }
func num[T ~int | ~int64 | ~uint64](v *T) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(*v)
}
func str(v *float64) string {
	if v == nil {
		return ""
	}
	return strconv.FormatFloat(*v, 'g', -1, 64)
}
func boolean(v *bool) string {
	if v == nil {
		return ""
	}
	return strconv.FormatBool(*v)
}
func digest(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

// Export processes sorted explicit files into a new directory. Existing output is
// never overwritten. Malformed/duplicate inputs are reported and skipped; callers
// should fail their pipeline when RejectedInputs > 0. Output is staged atomically.
func Export(paths []string, opts Options) (report Report, err error) {
	report = Report{SchemaVersion: SchemaVersion, Errors: []Issue{}, Warnings: []Issue{}, Gates: map[string]string{
		"split":              "group by match_id; never randomly split frames or rounds from the same match",
		"temporal_features":  "blocked: no validated phase-aware clock provenance in input contract",
		"actor_positions":    "exclude camera frames; missing camera discriminator remains unknown, not confirmed actor evidence",
		"placement_features": "blocked: entity tracks are observations, not verified deployment events",
		"pre_pick_features":  "blocked: final operator and spawn/loadout observations are not pre-pick evidence",
		"labels":             "post-round only; never join label columns into prediction features",
	}}
	if len(paths) == 0 {
		return report, fmt.Errorf("no input files")
	}
	if opts.OutputDir == "" {
		return report, fmt.Errorf("output directory required")
	}
	if opts.CoordinateLimit == 0 {
		opts.CoordinateLimit = 1000
	}
	if opts.CoordinateLimit <= 0 || math.IsNaN(opts.CoordinateLimit) || math.IsInf(opts.CoordinateLimit, 0) {
		return report, fmt.Errorf("invalid coordinate limit")
	}
	if _, e := os.Stat(opts.OutputDir); e == nil {
		return report, fmt.Errorf("output already exists: %s", opts.OutputDir)
	} else if !os.IsNotExist(e) {
		return report, e
	}
	if e := os.MkdirAll(filepath.Dir(opts.OutputDir), 0755); e != nil {
		return report, e
	}
	stage, e := os.MkdirTemp(filepath.Dir(opts.OutputDir), ".dataset-")
	if e != nil {
		return report, e
	}
	defer os.RemoveAll(stage)
	tables := map[string]*table{}
	headers := map[string][]string{
		"round_features":      {"round_id", "match_id", "round_number_zero_based", "map_name", "game_mode", "game_version"},
		"players":             {"round_id", "match_id", "player_index", "username", "team_index", "is_attack", "observed_final_operator", "explicit_initial_operator", "observed_spawn", "operator_availability"},
		"player_observations": {"round_id", "match_id", "player_index", "track_ordinal", "entity_id", "observation_index", "binary_offset", "x", "y", "z", "position_status", "raw_time_secs", "time_status", "is_camera", "actor_position_status"},
		"entities":            {"round_id", "match_id", "track_ordinal", "entity_id", "observed_type", "observed_spawn_name", "observation_count", "placement_status"},
		"entity_observations": {"round_id", "match_id", "track_ordinal", "entity_id", "observed_type", "observed_spawn_name", "observation_index", "binary_offset", "x", "y", "z", "position_status", "raw_time_secs", "time_status", "placement_status"},
		"round_labels":        {"round_id", "match_id", "winning_team", "win_condition", "team0_postround_score", "team1_postround_score", "label_status"},
		"provenance":          {"round_id", "source_path", "analysis_json_sha256", "parser_version", "schema_version", "clock_status", "raw_round_duration", "replay_sha256"},
	}
	defer func() {
		for _, t := range tables {
			t.file.Close()
		}
	}()
	for name, h := range headers {
		f, e := os.Create(filepath.Join(stage, name+".csv"))
		if e != nil {
			return report, e
		}
		t := &table{f, csv.NewWriter(f)}
		tables[name] = t
		if e = t.row(h...); e != nil {
			return report, e
		}
	}
	write := func(name string, values ...string) {
		if err == nil {
			err = tables[name].row(values...)
		}
	}
	reject := func(path, code, detail string) {
		report.RejectedInputs++
		report.Errors = append(report.Errors, Issue{path, code, detail})
	}
	paths = append([]string(nil), paths...)
	sort.Strings(paths)
	seen := map[string]bool{}
	for _, path := range paths {
		b, e := os.ReadFile(path)
		if e != nil {
			reject(path, "read_error", e.Error())
			continue
		}
		var in input
		if e = json.Unmarshal(b, &in); e != nil {
			reject(path, "invalid_json", e.Error())
			continue
		}
		if in.Header == nil || in.Analysis == nil {
			reject(path, "missing_sections", "header and analysis are required")
			continue
		}
		h, a := in.Header, in.Analysis
		if h.Match == "" || h.Round == nil || *h.Round < 0 {
			reject(path, "missing_identity", "nonempty matchId and nonnegative roundNumber required for leakage-safe grouping")
			continue
		}
		// JSON array encoding avoids delimiter collisions in arbitrary match identifiers.
		idBytes, _ := json.Marshal([]any{h.Match, *h.Round})
		id := string(idBytes)
		if seen[id] {
			reject(path, "duplicate_round", "same matchId and roundNumber already exported")
			continue
		}
		seen[id] = true
		report.AcceptedRounds++
		write("round_features", id, h.Match, num(h.Round), h.Map, h.Mode, h.Version)
		version := opts.ParserVersion
		if version == "" {
			report.Warnings = append(report.Warnings, Issue{path, "unknown_parser_version", "parser version unavailable; do not substitute exporter build version"})
		}
		write("provenance", id, path, digest(b), version, SchemaVersion, "unvalidated_blocked", str(a.Duration), "")
		if len(h.Players) == 0 {
			report.Warnings = append(report.Warnings, Issue{path, "missing_roster", "no header players"})
		}
		for i, p := range h.Players {
			write("players", id, h.Match, strconv.Itoa(i), p.Username, num(p.Team), boolean(p.Attack), p.Operator, p.InitialOperator, p.Spawn, "observed_final_not_pre_pick")
			report.PlayerRows++
		}
		winner, condition, status := "", "", "missing"
		if a.Outcome != nil && a.Outcome.Winner != nil && *a.Outcome.Winner >= 0 && *a.Outcome.Winner < len(h.Teams) {
			winner = num(a.Outcome.Winner)
			condition = a.Outcome.Condition
			status = "analysis_outcome_unverified"
			for i, t := range h.Teams {
				if t.Won != nil && *t.Won != (i == *a.Outcome.Winner) {
					winner = ""
					condition = ""
					status = "conflicting_sources"
					break
				}
			}
		}
		if status != "analysis_outcome_unverified" {
			report.Warnings = append(report.Warnings, Issue{path, "label_" + status, "winner omitted; absent, invalid, or contradictory evidence"})
		}
		scores := []string{"", ""}
		for i := 0; i < len(h.Teams) && i < 2; i++ {
			scores[i] = num(h.Teams[i].Score)
		}
		write("round_labels", id, h.Match, winner, condition, scores[0], scores[1], status)
		invalidBefore := report.InvalidPositions
		emit := func(t track, ordinal int, isPlayer bool) {
			index := num(t.Index)
			if isPlayer && (t.Index == nil || *t.Index < 0 || *t.Index >= len(h.Players)) {
				index = ""
				report.Warnings = append(report.Warnings, Issue{path, "invalid_player_reference", fmt.Sprintf("track %d has no valid roster index", ordinal)})
			}
			for j, f := range t.Frames {
				pos := "observed_unvalidated"
				x, y, z := str(f.X), str(f.Y), str(f.Z)
				if f.X == nil || f.Y == nil || f.Z == nil {
					pos = "missing"
					report.MissingPositions++
				} else if math.Abs(*f.X) > opts.CoordinateLimit || math.Abs(*f.Y) > opts.CoordinateLimit || math.Abs(*f.Z) > opts.CoordinateLimit {
					pos = "quarantined_out_of_bounds"
					report.InvalidPositions++
				}
				if pos != "observed_unvalidated" {
					x, y, z = "", "", ""
				}
				ts := "unvalidated_blocked"
				if f.Time == nil {
					ts = "missing_blocked"
					report.MissingTimes++
				}
				tail := []string{strconv.Itoa(j), num(f.Offset), x, y, z, pos, str(f.Time), ts}
				if isPlayer {
					v := []string{id, h.Match, index, strconv.Itoa(ordinal), num(t.ID)}
					actorStatus := "unknown_camera_discriminator"
					if f.IsCamera != nil {
						actorStatus = "observed_unvalidated"
						if *f.IsCamera {
							actorStatus = "excluded_camera"
							tail[2], tail[3], tail[4] = "", "", ""
							tail[5] = "excluded_camera"
							report.CameraPositionsExcluded++
						} else if pos != "observed_unvalidated" {
							actorStatus = pos
						}
					}
					tail = append(tail, boolean(f.IsCamera), actorStatus)
					write("player_observations", append(v, tail...)...)
					report.PlayerObservations++
				} else {
					v := []string{id, h.Match, strconv.Itoa(ordinal), num(t.ID), t.Type, t.Gadget}
					v = append(v, tail...)
					write("entity_observations", append(v, "not_established")...)
					report.EntityObservations++
				}
			}
		}
		for i, t := range a.Players {
			emit(t, i, true)
		}
		for i, t := range a.Entities {
			write("entities", id, h.Match, strconv.Itoa(i), num(t.ID), t.Type, t.Gadget, strconv.Itoa(len(t.Frames)), "not_established")
			emit(t, i, false)
		}
		if report.InvalidPositions > invalidBefore {
			report.Warnings = append(report.Warnings, Issue{path, "quarantined_positions", fmt.Sprintf("%d positions exceeded sanity bound", report.InvalidPositions-invalidBefore)})
		}
		if err != nil {
			return report, err
		}
	}
	for _, t := range tables {
		t.csv.Flush()
		if e := t.csv.Error(); e != nil {
			return report, e
		}
		if e := t.file.Close(); e != nil {
			return report, e
		}
	}
	qb, e := json.MarshalIndent(report, "", "  ")
	if e != nil {
		return report, e
	}
	if e = os.WriteFile(filepath.Join(stage, "quality_report.json"), append(qb, '\n'), 0644); e != nil {
		return report, e
	}
	if e = os.Rename(stage, opts.OutputDir); e != nil {
		return report, e
	}
	return report, nil
}

// ReadReport is a convenience for automation consuming the quality gate result.
func ReadReport(r io.Reader) (Report, error) {
	var v Report
	e := json.NewDecoder(r).Decode(&v)
	return v, e
}
