package dataset

import (
	"encoding/csv"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const sample = `{"header":{"matchId":"match-a","roundNumber":0,"mapName":"Map","gameVersion":"v","teams":[{"score":1,"won":true},{"score":0,"won":false}],"players":[{"username":"P","operator":"Final","teamIndex":0,"isAttack":false}]},"analysis":{"roundDuration":0.7,"players":[{"entityId":0,"playerIndex":0,"frames":[{"offset":0,"x":0,"y":0,"z":0,"timeSecs":0},{"x":1001,"y":0,"z":0},{"y":1,"z":2}]}],"entities":[{"entityId":3,"type":"gadget","frames":[{"x":1,"y":2,"z":3,"timeSecs":0.1}]}],"outcome":{"winningTeam":0,"winCondition":"Time"}}}`

func fixture(t *testing.T, name, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if e := os.WriteFile(p, []byte(body), 0600); e != nil {
		t.Fatal(e)
	}
	return p
}
func read(t *testing.T, out, name string) [][]string {
	t.Helper()
	f, e := os.Open(filepath.Join(out, name+".csv"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	r, e := csv.NewReader(f).ReadAll()
	if e != nil {
		t.Fatal(e)
	}
	return r
}
func TestExportSeparationAndMissingness(t *testing.T) {
	p := fixture(t, "input.json", sample)
	out := filepath.Join(t.TempDir(), "out")
	r, e := Export([]string{p}, Options{OutputDir: out})
	if e != nil {
		t.Fatal(e)
	}
	if r.AcceptedRounds != 1 || r.PlayerRows != 1 || r.PlayerObservations != 3 || r.EntityObservations != 1 || r.InvalidPositions != 1 || r.MissingPositions != 1 || r.MissingTimes != 2 {
		t.Fatalf("%+v", r)
	}
	rows := read(t, out, "player_observations")
	if rows[1][2] != "0" || rows[1][4] != "0" || rows[1][6] != "0" || rows[1][7] != "0" || rows[1][11] != "0" {
		t.Fatal("legitimate zero lost", rows[1])
	}
	if rows[2][7] != "" || rows[2][10] != "quarantined_out_of_bounds" || rows[3][10] != "missing" {
		t.Fatal(rows)
	}
	features := read(t, out, "round_features")
	for _, v := range features[0] {
		if strings.Contains(v, "score") || strings.Contains(v, "operator") || strings.Contains(v, "win") {
			t.Fatal("leakage", v)
		}
	}
	players := read(t, out, "players")
	if players[1][5] != "false" || players[1][7] != "" {
		t.Fatal(players)
	}
	labels := read(t, out, "round_labels")
	if labels[1][2] != "0" || labels[1][4] != "1" {
		t.Fatal(labels)
	}
	prov := read(t, out, "provenance")
	if len(prov[1][2]) != 64 || prov[1][3] != "" || prov[1][7] != "" {
		t.Fatal(prov)
	}
	if _, e = Export([]string{p}, Options{OutputDir: out}); e == nil {
		t.Fatal("overwrote existing directory")
	}
}
func TestRejectedInputs(t *testing.T) {
	cases := []string{`{`, `{}`, `{"header":{"matchId":"m","roundNumber":-1},"analysis":{}}`, `{"header":{"roundNumber":0},"analysis":{}}`, `{"header":{"matchId":"m"},"analysis":{}}`, sample + ` {}`, strings.Replace(sample, `"x":0`, `"x":1e999`, 1)}
	for _, body := range cases {
		t.Run(body[:1], func(t *testing.T) {
			p := fixture(t, "bad.json", body)
			r, e := Export([]string{p}, Options{OutputDir: filepath.Join(t.TempDir(), "out")})
			if e != nil || r.RejectedInputs != 1 || r.AcceptedRounds != 0 {
				t.Fatalf("%+v %v", r, e)
			}
		})
	}
}
func TestDuplicateRoundAndDeterminism(t *testing.T) {
	p := fixture(t, "a.json", sample)
	q := fixture(t, "b.json", sample)
	o1, o2 := filepath.Join(t.TempDir(), "out"), filepath.Join(t.TempDir(), "out")
	r, e := Export([]string{q, p}, Options{OutputDir: o1})
	if e != nil || r.RejectedInputs != 1 || r.AcceptedRounds != 1 {
		t.Fatalf("%+v %v", r, e)
	}
	_, e = Export([]string{p, q}, Options{OutputDir: o2})
	if e != nil {
		t.Fatal(e)
	}
	names, _ := os.ReadDir(o1)
	for _, n := range names {
		a, _ := os.ReadFile(filepath.Join(o1, n.Name()))
		b, _ := os.ReadFile(filepath.Join(o2, n.Name()))
		if !reflect.DeepEqual(a, b) {
			t.Fatal("non-deterministic", n.Name())
		}
	}
}
func TestUnknownAndConflictingLabels(t *testing.T) {
	for _, body := range []string{strings.Replace(sample, `"winningTeam":0`, `"winningTeam":-1`, 1), strings.Replace(sample, `"won":true`, `"won":false`, 1), strings.Replace(sample, `"winningTeam":0,`, "", 1)} {
		p := fixture(t, "a.json", body)
		out := filepath.Join(t.TempDir(), "out")
		_, e := Export([]string{p}, Options{OutputDir: out})
		if e != nil {
			t.Fatal(e)
		}
		if rows := read(t, out, "round_labels"); rows[1][2] != "" {
			t.Fatal(rows)
		}
	}
}
func TestBadReferenceAndNull(t *testing.T) {
	body := strings.Replace(sample, `"playerIndex":0`, `"playerIndex":8`, 1)
	body = strings.Replace(body, `"timeSecs":0`, `"timeSecs":null`, 1)
	out := filepath.Join(t.TempDir(), "out")
	r, e := Export([]string{fixture(t, "a.json", body)}, Options{OutputDir: out})
	if e != nil {
		t.Fatal(e)
	}
	rows := read(t, out, "player_observations")
	if rows[1][2] != "" || rows[1][11] != "" || r.MissingTimes != 3 {
		t.Fatal(rows, r)
	}
	b, _ := json.Marshal(r)
	rr, e := ReadReport(strings.NewReader(string(b)))
	if e != nil || rr.SchemaVersion != SchemaVersion {
		t.Fatal(rr, e)
	}
}
func TestBoundariesAndOptions(t *testing.T) {
	if _, e := Export(nil, Options{}); e == nil {
		t.Fatal("empty input")
	}
	p := fixture(t, "a.json", strings.Replace(sample, `"x":1001`, `"x":-1000`, 1))
	r, e := Export([]string{p}, Options{OutputDir: filepath.Join(t.TempDir(), "out")})
	if e != nil || r.InvalidPositions != 0 {
		t.Fatal(r, e)
	}
	if _, e := Export([]string{p}, Options{OutputDir: filepath.Join(t.TempDir(), "out"), CoordinateLimit: -1}); e == nil {
		t.Fatal("invalid limit")
	}
}

func TestNoFrameEntityAndReadError(t *testing.T) {
	body := strings.Replace(sample, `"entities":[`, `"entities":[{"entityId":4,"frames":[]},`, 1)
	out := filepath.Join(t.TempDir(), "out")
	r, e := Export([]string{fixture(t, "a.json", body), filepath.Join(t.TempDir(), "missing.json")}, Options{OutputDir: out, ParserVersion: "known-parser"})
	if e != nil || r.AcceptedRounds != 1 || r.RejectedInputs != 1 {
		t.Fatal(r, e)
	}
	rows := read(t, out, "entities")
	if len(rows) != 3 || rows[1][6] != "0" || rows[1][3] != "4" {
		t.Fatal(rows)
	}
	if rows := read(t, out, "provenance"); rows[1][3] != "known-parser" {
		t.Fatal(rows)
	}
}

func TestCameraPositionsExcluded(t *testing.T) {
	for _, tc := range []struct {
		flag, status, cell string
		excluded           int
	}{{`,"isCamera":true`, "excluded_camera", "true", 1}, {`,"isCamera":false`, "observed_unvalidated", "false", 0}, {"", "unknown_camera_discriminator", "", 0}} {
		body := strings.Replace(sample, `"offset":0`, `"offset":0`+tc.flag, 1)
		out := filepath.Join(t.TempDir(), "out")
		r, e := Export([]string{fixture(t, "a.json", body)}, Options{OutputDir: out})
		if e != nil {
			t.Fatal(e)
		}
		row := read(t, out, "player_observations")[1]
		if row[13] != tc.cell || row[14] != tc.status || r.CameraPositionsExcluded != tc.excluded {
			t.Fatal(row, r)
		}
		if tc.excluded == 1 && (row[7] != "" || row[8] != "" || row[9] != "" || row[10] != "excluded_camera") {
			t.Fatal("camera coordinate leak", row)
		}
		if tc.excluded == 0 && row[7] != "0" {
			t.Fatal("non-camera raw observation lost", row)
		}
	}
}
