// hashreport scans a bounded replay corpus for SPAWN counter/hash evidence.
//
// It is intentionally an offline research tool: it does not change runtime
// entity classification, but reports the raw evidence needed to validate new
// classifications across local replay samples.
package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/rs/zerolog"
	"github.com/wnc-replay/replay-tool/dissect"
)

type report struct {
	Inputs        []string         `json:"inputs"`
	MaxArchives   int              `json:"maxArchives,omitempty"`
	MaxRounds     int              `json:"maxRounds,omitempty"`
	ArchivesSeen  int              `json:"archivesSeen"`
	RoundsScanned int              `json:"roundsScanned"`
	RoundsFailed  int              `json:"roundsFailed"`
	Failures      []failure        `json:"failures,omitempty"`
	Counters      []counterSummary `json:"counters"`
	Hashes        []hashSummary    `json:"hashes"`
	Unknowns      []entityEvidence `json:"unknowns,omitempty"`
	Records       []entityEvidence `json:"records,omitempty"`
}

type failure struct {
	Path  string `json:"path"`
	Error string `json:"error"`
}

type spawnRecord struct {
	EntityRef uint32
	Counter   uint32
	HashA     uint32
	HashB     uint32
	Hash56    uint32
	Offset    int
}

type entityEvidence struct {
	Source             string  `json:"source"`
	Round              string  `json:"round"`
	GameVersion        string  `json:"gameVersion,omitempty"`
	Map                string  `json:"map,omitempty"`
	RoundNumber        int     `json:"roundNumber,omitempty"`
	EntityRef          string  `json:"entityRef"`
	Counter            uint32  `json:"counter"`
	HashA              string  `json:"hashA"`
	HashB              string  `json:"hashB,omitempty"`
	Hash56             string  `json:"hash56,omitempty"`
	SpawnOffset        int     `json:"spawnOffset"`
	Tracked            bool    `json:"tracked"`
	RuntimeType        string  `json:"runtimeType,omitempty"`
	ProjectileType     string  `json:"projectileType,omitempty"`
	GadgetType         string  `json:"gadgetType,omitempty"`
	GadgetName         string  `json:"gadgetName,omitempty"`
	SpawnCounter       uint32  `json:"spawnCounter,omitempty"`
	FrameCount         int     `json:"frameCount,omitempty"`
	FirstSeq           int     `json:"firstSeq,omitempty"`
	LastSeq            int     `json:"lastSeq,omitempty"`
	LifespanSeq        int     `json:"lifespanSeq,omitempty"`
	HealthEventCount   int     `json:"healthEventCount,omitempty"`
	CandidateClass     string  `json:"candidateClass,omitempty"`
	CandidateReason    string  `json:"candidateReason,omitempty"`
	MeanFramesForGroup float64 `json:"meanFramesForGroup,omitempty"`
}

type counterSummary struct {
	Counter         uint32   `json:"counter"`
	SpawnRecords    int      `json:"spawnRecords"`
	TrackedEntities int      `json:"trackedEntities"`
	UnknownEntities int      `json:"unknownEntities"`
	MeanFrames      float64  `json:"meanFrames"`
	TopHashes       []hashKV `json:"topHashes"`
}

type hashSummary struct {
	Counter         uint32 `json:"counter"`
	HashA           string `json:"hashA"`
	HashB           string `json:"hashB,omitempty"`
	SpawnRecords    int    `json:"spawnRecords"`
	TrackedEntities int    `json:"trackedEntities"`
	UnknownEntities int    `json:"unknownEntities"`
	CandidateClass  string `json:"candidateClass,omitempty"`
	CandidateReason string `json:"candidateReason,omitempty"`
}

type hashKV struct {
	HashA string `json:"hashA"`
	Count int    `json:"count"`
}

type aggregate struct {
	spawns  int
	tracked int
	unknown int
	frames  int
	byHash  map[uint32]int
	byHashB map[uint64]*hashAggregate
}

type hashAggregate struct {
	spawns  int
	tracked int
	unknown int
}

type sourceRound struct {
	source string
	round  string
	open   func() (io.ReadCloser, error)
}

type positionStats struct {
	frameCount int
	firstSeq   int
	lastSeq    int
}

func main() {
	zerolog.SetGlobalLevel(zerolog.Disabled)

	format := flag.String("format", "json", "output format: json or csv")
	maxArchives := flag.Int("max-archives", 3, "maximum input archives/files to inspect (0 = no limit)")
	maxRounds := flag.Int("max-rounds", 3, "maximum .rec rounds to scan across all inputs (0 = no limit)")
	includeKnown := flag.Bool("include-known", false, "include every spawn record in JSON records, not only unknown/tracked-missing evidence")
	pretty := flag.Bool("pretty", true, "pretty-print JSON output")
	flag.Parse()

	if flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "Usage: hashreport [flags] <replay.rec|match.zip|directory> [...]")
		flag.PrintDefaults()
		os.Exit(2)
	}

	rounds, archivesSeen, err := discoverRounds(flag.Args(), *maxArchives, *maxRounds)
	if err != nil {
		fmt.Fprintf(os.Stderr, "discover inputs: %v\n", err)
		os.Exit(1)
	}

	rep := report{
		Inputs:       flag.Args(),
		MaxArchives:  *maxArchives,
		MaxRounds:    *maxRounds,
		ArchivesSeen: archivesSeen,
	}
	counterAgg := make(map[uint32]*aggregate)
	var records []entityEvidence

	for _, sr := range rounds {
		roundRecords, err := scanRound(sr)
		if err != nil {
			rep.RoundsFailed++
			rep.Failures = append(rep.Failures, failure{Path: sr.source + ":" + sr.round, Error: err.Error()})
			continue
		}
		rep.RoundsScanned++
		for _, rec := range roundRecords {
			agg := counterAgg[rec.Counter]
			if agg == nil {
				agg = &aggregate{byHash: make(map[uint32]int), byHashB: make(map[uint64]*hashAggregate)}
				counterAgg[rec.Counter] = agg
			}
			hashA := mustParseHex32(rec.HashA)
			hashB := mustParseHex32(rec.HashB)
			agg.spawns++
			agg.byHash[hashA]++
			key := uint64(hashA)<<32 | uint64(hashB)
			ha := agg.byHashB[key]
			if ha == nil {
				ha = &hashAggregate{}
				agg.byHashB[key] = ha
			}
			ha.spawns++
			if rec.Tracked {
				agg.tracked++
				ha.tracked++
				agg.frames += rec.FrameCount
			}
			if rec.RuntimeType == string(dissect.EntityUnknown) || !rec.Tracked {
				agg.unknown++
				ha.unknown++
				rep.Unknowns = append(rep.Unknowns, rec)
			}
			if *includeKnown {
				records = append(records, rec)
			}
		}
	}
	rep.Records = records
	rep.Counters = summarizeCounters(counterAgg)
	rep.Hashes = summarizeHashes(counterAgg)
	annotateUnknownMeans(rep.Unknowns, rep.Counters)

	switch strings.ToLower(*format) {
	case "json":
		var out []byte
		if *pretty {
			out, err = json.MarshalIndent(rep, "", "  ")
		} else {
			out, err = json.Marshal(rep)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "encode json: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(string(out))
	case "csv":
		if err := writeCSV(os.Stdout, rep.Unknowns); err != nil {
			fmt.Fprintf(os.Stderr, "write csv: %v\n", err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown -format %q\n", *format)
		os.Exit(2)
	}
}

func discoverRounds(inputs []string, maxArchives, maxRounds int) ([]sourceRound, int, error) {
	var rounds []sourceRound
	archivesSeen := 0
	addRound := func(sr sourceRound) {
		if maxRounds > 0 && len(rounds) >= maxRounds {
			return
		}
		rounds = append(rounds, sr)
	}

	for _, input := range inputs {
		if maxRounds > 0 && len(rounds) >= maxRounds {
			break
		}
		info, err := os.Stat(input)
		if err != nil {
			return nil, archivesSeen, err
		}
		if info.IsDir() {
			var paths []string
			err := filepath.WalkDir(input, func(path string, d os.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return err
				}
				ext := strings.ToLower(filepath.Ext(path))
				if ext == ".rec" || ext == ".zip" {
					paths = append(paths, path)
				}
				return nil
			})
			if err != nil {
				return nil, archivesSeen, err
			}
			sort.Strings(paths)
			childMaxArchives := remaining(maxArchives, archivesSeen)
			childMaxRounds := remaining(maxRounds, len(rounds))
			if childMaxArchives < 0 || childMaxRounds < 0 {
				continue
			}
			childRounds, childArchives, err := discoverRounds(paths, childMaxArchives, childMaxRounds)
			if err != nil {
				return nil, archivesSeen, err
			}
			archivesSeen += childArchives
			for _, sr := range childRounds {
				addRound(sr)
			}
			continue
		}

		if maxArchives > 0 && archivesSeen >= maxArchives {
			break
		}
		ext := strings.ToLower(filepath.Ext(input))
		switch ext {
		case ".rec":
			path := input
			archivesSeen++
			addRound(sourceRound{
				source: path,
				round:  filepath.Base(path),
				open: func() (io.ReadCloser, error) {
					return os.Open(path)
				},
			})
		case ".zip":
			path := input
			archivesSeen++
			zr, err := zip.OpenReader(path)
			if err != nil {
				return nil, archivesSeen, err
			}
			var names []string
			for _, f := range zr.File {
				if strings.HasSuffix(strings.ToLower(f.Name), ".rec") {
					names = append(names, f.Name)
				}
			}
			zr.Close()
			sort.Strings(names)
			for _, name := range names {
				if maxRounds > 0 && len(rounds) >= maxRounds {
					break
				}
				member := name
				addRound(sourceRound{
					source: path,
					round:  member,
					open: func() (io.ReadCloser, error) {
						zr, err := zip.OpenReader(path)
						if err != nil {
							return nil, err
						}
						for _, f := range zr.File {
							if f.Name == member {
								rc, err := f.Open()
								if err != nil {
									zr.Close()
									return nil, err
								}
								return &zipMemberReadCloser{ReadCloser: rc, closer: zr.Close}, nil
							}
						}
						zr.Close()
						return nil, fmt.Errorf("zip member not found: %s", member)
					},
				})
			}
		}
	}
	return rounds, archivesSeen, nil
}

func remaining(limit, used int) int {
	if limit <= 0 {
		return 0
	}
	if used >= limit {
		return -1
	}
	return limit - used
}

type zipMemberReadCloser struct {
	io.ReadCloser
	closer func() error
}

func (z *zipMemberReadCloser) Close() error {
	err1 := z.ReadCloser.Close()
	err2 := z.closer()
	if err1 != nil {
		return err1
	}
	return err2
}

func scanRound(sr sourceRound) ([]entityEvidence, error) {
	rc, err := sr.open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()

	reader, err := dissect.NewReader(rc)
	if err != nil {
		return nil, err
	}
	var raw bytes.Buffer
	reader.Write(&raw)
	rawData := raw.Bytes()
	if err := reader.Read(); err != nil && !dissect.Ok(err) {
		return nil, err
	}

	spawns := extractSpawnRecords(rawData)
	tracked := make(map[uint32]dissect.TrackedEntity, len(reader.TrackedEntities))
	for _, te := range reader.TrackedEntities {
		tracked[te.EntityRef] = te
	}
	playerStats := make(map[uint32]positionStats)
	for _, pu := range reader.PositionUpdates {
		if pu.PlayerIndex < 0 {
			continue
		}
		ps := playerStats[pu.EntityRef]
		if ps.frameCount == 0 {
			ps.firstSeq = pu.Seq
			ps.lastSeq = pu.Seq
		}
		ps.frameCount++
		if pu.Seq < ps.firstSeq {
			ps.firstSeq = pu.Seq
		}
		if pu.Seq > ps.lastSeq {
			ps.lastSeq = pu.Seq
		}
		playerStats[pu.EntityRef] = ps
	}

	var records []entityEvidence
	for _, sp := range spawns {
		rec := entityEvidence{
			Source:      sr.source,
			Round:       sr.round,
			GameVersion: reader.Header.GameVersion,
			RoundNumber: reader.Header.RoundNumber,
			EntityRef:   hex32(sp.EntityRef),
			Counter:     sp.Counter,
			HashA:       hex32(sp.HashA),
			HashB:       hex32(sp.HashB),
			Hash56:      hex32(sp.Hash56),
			SpawnOffset: sp.Offset,
		}
		if reader.Header.Map != 0 {
			rec.Map = reader.Header.Map.String()
		}
		if class, reason := candidateClass(sp.Counter, sp.HashA, sp.HashB, sp.Hash56); class != "" {
			rec.CandidateClass = class
			rec.CandidateReason = reason
		}
		if te, ok := tracked[sp.EntityRef]; ok {
			rec.Tracked = true
			rec.RuntimeType = string(te.Type)
			rec.ProjectileType = te.ProjectileType
			rec.GadgetType = te.GadgetType
			rec.GadgetName = te.GadgetName
			rec.SpawnCounter = te.SpawnCounter
			rec.FrameCount = len(te.Positions)
			rec.HealthEventCount = len(te.HealthEvents)
			if len(te.Positions) > 0 {
				rec.FirstSeq = te.Positions[0].Seq
				rec.LastSeq = te.Positions[len(te.Positions)-1].Seq
				rec.LifespanSeq = rec.LastSeq - rec.FirstSeq
			}
		} else if ps, ok := playerStats[sp.EntityRef]; ok {
			rec.Tracked = true
			rec.RuntimeType = "player"
			rec.SpawnCounter = sp.Counter
			rec.FrameCount = ps.frameCount
			rec.FirstSeq = ps.firstSeq
			rec.LastSeq = ps.lastSeq
			rec.LifespanSeq = ps.lastSeq - ps.firstSeq
		}
		records = append(records, rec)
	}
	return records, nil
}

func extractSpawnRecords(data []byte) []spawnRecord {
	if len(data) < 80 {
		return nil
	}
	var records []spawnRecord
	for i := 12; i+68 <= len(data); i++ {
		if data[i] != 0x61 || data[i+1] != 0x73 || data[i+2] != 0x85 || data[i+3] != 0xFE {
			continue
		}
		if binary.LittleEndian.Uint32(data[i-8:i-4]) != 0 {
			continue
		}
		eid := binary.LittleEndian.Uint32(data[i-12 : i-8])
		if eid>>24 < 0xF0 {
			continue
		}
		if binary.LittleEndian.Uint32(data[i+4:i+8]) != eid {
			continue
		}
		records = append(records, spawnRecord{
			EntityRef: eid,
			Counter:   binary.LittleEndian.Uint32(data[i-4 : i]),
			Hash56:    binary.LittleEndian.Uint32(data[i+56 : i+60]),
			HashA:     binary.LittleEndian.Uint32(data[i+60 : i+64]),
			HashB:     binary.LittleEndian.Uint32(data[i+64 : i+68]),
			Offset:    i,
		})
	}
	return records
}

func candidateClass(counter, hashA, hashB, hash56 uint32) (string, string) {
	switch {
	case counter == 154 && hashA == 0xF6E54772:
		return "standard_drone_candidate", "counter=154 with PR #6/#7 universal attacker drone hashA"
	case (counter == 98 || counter == 266) && hashA == 0xA9CE56F7:
		return "projectile_vfx_candidate", "short-lived high-volume counter with PR #6/#7 universal VFX hashA"
	case counter == 126 && hash56 == 0x45324600:
		return "prisma_candidate", "counter=126 hash56 matches existing Alibi Prisma mapping"
	case counter == 142 && hashA == 0x2D1E3A9A:
		return "jammer_candidate", "counter=142 hashA matches existing Mute jammer mapping"
	case counter == 142 && hashA == 0x2D1AAB9A:
		return "welcomemat_candidate", "counter=142 hashA matches existing Frost Welcome Mat mapping"
	case counter == 142 && hashA == 0xD2F8F39A:
		return "battery_candidate", "counter=142 hashA matches existing Bandit battery mapping"
	case counter == 142 && hashA == 0xFC72B39A:
		return "volcan_candidate", "counter=142 hashA matches existing Goyo canister mapping"
	case counter == 142 && hashA == 0x2D1E3B16:
		return "c4_candidate", "counter=142 hashA matches existing Nitro Cell mapping"
	case counter == 138 && hashA == 0x9B72AE9A:
		return "kiba_candidate", "counter=138 hashA matches existing Azami Kiba mapping"
	case counter == 150 && hashA == 0x1CA56E9A:
		return "deployable_shield_candidate", "counter=150 hashA matches existing deployable shield mapping"
	case counter == 146 && hashA == 0x133B519A && hashB == 0x0CC9B9B2:
		return "kona_candidate", "counter=146 hashA/hashB matches existing Kona Station mapping"
	case counter == 146 && hashA == 0x133B519A && hashB == 0x4F01B6B2:
		return "banshee_candidate", "counter=146 hashA/hashB matches existing Banshee mapping"
	case counter == 146 && hashA == 0x133B519A && hashB == 0x2D1C4FB2:
		return "ads_candidate", "counter=146 hashA/hashB matches existing ADS mapping"
	case counter == 146 && hashA == 0x1CA56E9A && hashB == 0x2D1DAE35:
		return "blackmirror_candidate", "counter=146 hashA/hashB matches existing Mira Black Mirror mapping"
	default:
		return "", ""
	}
}

func summarizeCounters(counterAgg map[uint32]*aggregate) []counterSummary {
	var out []counterSummary
	for counter, agg := range counterAgg {
		var hashes []hashKV
		for h, c := range agg.byHash {
			hashes = append(hashes, hashKV{HashA: hex32(h), Count: c})
		}
		sort.Slice(hashes, func(i, j int) bool {
			if hashes[i].Count == hashes[j].Count {
				return hashes[i].HashA < hashes[j].HashA
			}
			return hashes[i].Count > hashes[j].Count
		})
		if len(hashes) > 8 {
			hashes = hashes[:8]
		}
		out = append(out, counterSummary{
			Counter:         counter,
			SpawnRecords:    agg.spawns,
			TrackedEntities: agg.tracked,
			UnknownEntities: agg.unknown,
			MeanFrames:      ratio(agg.frames, agg.tracked),
			TopHashes:       hashes,
		})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].UnknownEntities == out[j].UnknownEntities {
			return out[i].SpawnRecords > out[j].SpawnRecords
		}
		return out[i].UnknownEntities > out[j].UnknownEntities
	})
	return out
}

func summarizeHashes(counterAgg map[uint32]*aggregate) []hashSummary {
	var out []hashSummary
	for counter, agg := range counterAgg {
		for key, ha := range agg.byHashB {
			hashA := uint32(key >> 32)
			hashB := uint32(key)
			class, reason := candidateClass(counter, hashA, hashB, 0)
			out = append(out, hashSummary{
				Counter:         counter,
				HashA:           hex32(hashA),
				HashB:           hex32(hashB),
				SpawnRecords:    ha.spawns,
				TrackedEntities: ha.tracked,
				UnknownEntities: ha.unknown,
				CandidateClass:  class,
				CandidateReason: reason,
			})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].UnknownEntities == out[j].UnknownEntities {
			return out[i].SpawnRecords > out[j].SpawnRecords
		}
		return out[i].UnknownEntities > out[j].UnknownEntities
	})
	if len(out) > 100 {
		out = out[:100]
	}
	return out
}

func annotateUnknownMeans(records []entityEvidence, counters []counterSummary) {
	means := make(map[uint32]float64, len(counters))
	for _, c := range counters {
		means[c.Counter] = c.MeanFrames
	}
	for i := range records {
		records[i].MeanFramesForGroup = means[records[i].Counter]
	}
}

func writeCSV(w io.Writer, records []entityEvidence) error {
	cw := csv.NewWriter(w)
	defer cw.Flush()
	header := []string{"source", "round", "gameVersion", "map", "roundNumber", "entityRef", "counter", "hashA", "hashB", "hash56", "spawnOffset", "tracked", "runtimeType", "projectileType", "gadgetType", "gadgetName", "spawnCounter", "frameCount", "firstSeq", "lastSeq", "lifespanSeq", "healthEventCount", "candidateClass", "candidateReason"}
	if err := cw.Write(header); err != nil {
		return err
	}
	for _, r := range records {
		row := []string{
			r.Source, r.Round, r.GameVersion, r.Map, fmt.Sprint(r.RoundNumber),
			r.EntityRef, fmt.Sprint(r.Counter), r.HashA, r.HashB, r.Hash56,
			fmt.Sprint(r.SpawnOffset), fmt.Sprint(r.Tracked), r.RuntimeType,
			r.ProjectileType, r.GadgetType, r.GadgetName, fmt.Sprint(r.SpawnCounter),
			fmt.Sprint(r.FrameCount), fmt.Sprint(r.FirstSeq), fmt.Sprint(r.LastSeq),
			fmt.Sprint(r.LifespanSeq), fmt.Sprint(r.HealthEventCount),
			r.CandidateClass, r.CandidateReason,
		}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	return cw.Error()
}

func ratio(n, d int) float64 {
	if d == 0 {
		return 0
	}
	return float64(n) / float64(d)
}

func hex32(v uint32) string {
	if v == 0 {
		return ""
	}
	return fmt.Sprintf("0x%08X", v)
}

func mustParseHex32(s string) uint32 {
	if s == "" {
		return 0
	}
	var v uint32
	fmt.Sscanf(s, "0x%X", &v)
	return v
}
