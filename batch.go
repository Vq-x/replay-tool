package main

import (
	"archive/zip"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

// BatchOptions configures multi-round replay analysis.
type BatchOptions struct {
	InputPath  string
	OutputDir  string
	Pretty     bool
	HeaderOnly bool
	Limit      int
}

// BatchSummary is written as index.json in the batch output directory.
type BatchSummary struct {
	Input       string         `json:"input"`
	OutputDir   string         `json:"outputDir"`
	IndexPath   string         `json:"indexPath"`
	TotalRounds int            `json:"totalRounds"`
	Succeeded   int            `json:"succeeded"`
	Failed      int            `json:"failed"`
	Rounds      []RoundSummary `json:"rounds"`
	Matches     []MatchSummary `json:"matches"`
}

// RoundSummary is a compact index row for one .rec file.
type RoundSummary struct {
	Source        string     `json:"source"`
	Output        string     `json:"output,omitempty"`
	OK            bool       `json:"ok"`
	Error         string     `json:"error,omitempty"`
	GameVersion   string     `json:"gameVersion,omitempty"`
	MatchID       string     `json:"matchId,omitempty"`
	MapName       string     `json:"mapName,omitempty"`
	GameMode      string     `json:"gameMode,omitempty"`
	RoundNumber   int        `json:"roundNumber,omitempty"`
	RoundDuration float32    `json:"roundDuration,omitempty"`
	PlayerCount   int        `json:"playerCount,omitempty"`
	KillCount     int        `json:"killCount,omitempty"`
	DBNOCount     int        `json:"dbnoCount,omitempty"`
	Teams         []TeamInfo `json:"teams,omitempty"`
}

// MatchSummary aggregates successful rounds by match ID and map.
type MatchSummary struct {
	Key          string     `json:"key"`
	MatchID      string     `json:"matchId,omitempty"`
	MapName      string     `json:"mapName,omitempty"`
	GameMode     string     `json:"gameMode,omitempty"`
	Teams        []TeamInfo `json:"teams,omitempty"`
	Rounds       int        `json:"rounds"`
	RoundNumbers []int      `json:"roundNumbers,omitempty"`
	KillCount    int        `json:"killCount"`
	DBNOCount    int        `json:"dbnoCount"`
}

type batchReplay struct {
	Source string
	Open   func() (io.ReadCloser, error)
}

// RunBatch analyzes every .rec found directly or recursively under InputPath.
// InputPath may be a directory, a single .rec file, or a .zip archive.
func RunBatch(opts BatchOptions) (BatchSummary, error) {
	if opts.InputPath == "" {
		return BatchSummary{}, fmt.Errorf("-batch input is required")
	}
	if opts.OutputDir == "" {
		return BatchSummary{}, fmt.Errorf("-out-dir is required")
	}
	replays, err := discoverBatchReplays(opts.InputPath)
	if err != nil {
		return BatchSummary{}, err
	}
	if len(replays) == 0 {
		return BatchSummary{}, fmt.Errorf("no .rec files found in %s", opts.InputPath)
	}
	if opts.Limit < 0 {
		return BatchSummary{}, fmt.Errorf("-batch-limit cannot be negative")
	}
	if opts.Limit > 0 && opts.Limit < len(replays) {
		replays = replays[:opts.Limit]
	}
	if err := os.MkdirAll(opts.OutputDir, 0755); err != nil {
		return BatchSummary{}, err
	}

	summary := BatchSummary{
		Input:       opts.InputPath,
		OutputDir:   opts.OutputDir,
		IndexPath:   filepath.Join(opts.OutputDir, "index.json"),
		TotalRounds: len(replays),
	}

	for i, replay := range replays {
		row := RoundSummary{Source: replay.Source}
		outName := fmt.Sprintf("%03d-%s.json", i+1, sanitizeOutputName(replay.Source))
		row.Output = filepath.Join(opts.OutputDir, outName)

		rc, err := replay.Open()
		if err != nil {
			row.Error = err.Error()
			summary.Failed++
			summary.Rounds = append(summary.Rounds, row)
			continue
		}
		output, err := analyzeReplay(rc, opts.HeaderOnly)
		closeErr := rc.Close()
		if err == nil {
			err = closeErr
		}
		if err != nil {
			row.Error = err.Error()
			summary.Failed++
			summary.Rounds = append(summary.Rounds, row)
			continue
		}

		jsonBytes, err := marshalJSON(output, opts.Pretty)
		if err != nil {
			row.Error = err.Error()
			summary.Failed++
			summary.Rounds = append(summary.Rounds, row)
			continue
		}
		if err := os.WriteFile(row.Output, jsonBytes, 0644); err != nil {
			row.Error = err.Error()
			summary.Failed++
			summary.Rounds = append(summary.Rounds, row)
			continue
		}

		row.OK = true
		fillRoundSummary(&row, output)
		summary.Succeeded++
		summary.Rounds = append(summary.Rounds, row)
	}

	summary.Matches = buildMatchSummaries(summary.Rounds)
	indexBytes, err := marshalJSON(summary, opts.Pretty)
	if err != nil {
		return summary, err
	}
	if err := os.WriteFile(summary.IndexPath, indexBytes, 0644); err != nil {
		return summary, err
	}
	return summary, nil
}

func discoverBatchReplays(input string) ([]batchReplay, error) {
	info, err := os.Stat(input)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return discoverDirectoryReplays(input)
	}
	if strings.EqualFold(filepath.Ext(input), ".zip") {
		return discoverZipReplays(input)
	}
	if isRecPath(input) {
		return []batchReplay{{
			Source: input,
			Open: func() (io.ReadCloser, error) {
				return os.Open(input)
			},
		}}, nil
	}
	return nil, fmt.Errorf("unsupported batch input %s: expected directory, .zip, or .rec", input)
}

func discoverDirectoryReplays(root string) ([]batchReplay, error) {
	var out []batchReplay
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !isRecPath(path) {
			return nil
		}
		p := path
		out = append(out, batchReplay{
			Source: p,
			Open: func() (io.ReadCloser, error) {
				return os.Open(p)
			},
		})
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].Source < out[j].Source })
	return out, err
}

func discoverZipReplays(zipPath string) ([]batchReplay, error) {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, err
	}
	defer zr.Close()

	var names []string
	for _, f := range zr.File {
		if f.FileInfo().IsDir() || !isRecPath(f.Name) {
			continue
		}
		names = append(names, f.Name)
	}
	sort.Strings(names)

	out := make([]batchReplay, 0, len(names))
	for _, name := range names {
		entryName := name
		out = append(out, batchReplay{
			Source: zipPath + "::" + entryName,
			Open: func() (io.ReadCloser, error) {
				zr, err := zip.OpenReader(zipPath)
				if err != nil {
					return nil, err
				}
				for _, f := range zr.File {
					if f.Name != entryName {
						continue
					}
					rc, err := f.Open()
					if err != nil {
						zr.Close()
						return nil, err
					}
					return &zipEntryReadCloser{ReadCloser: rc, closer: zr}, nil
				}
				zr.Close()
				return nil, fmt.Errorf("zip entry not found: %s", entryName)
			},
		})
	}
	return out, nil
}

type zipEntryReadCloser struct {
	io.ReadCloser
	closer *zip.ReadCloser
}

func (z *zipEntryReadCloser) Close() error {
	entryErr := z.ReadCloser.Close()
	zipErr := z.closer.Close()
	if entryErr != nil {
		return entryErr
	}
	return zipErr
}

func isRecPath(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".rec")
}

func marshalJSON(v any, pretty bool) ([]byte, error) {
	if pretty {
		return json.MarshalIndent(v, "", "  ")
	}
	return json.Marshal(v)
}

func fillRoundSummary(row *RoundSummary, output FullOutput) {
	row.GameVersion = output.Header.GameVersion
	row.MatchID = output.Header.MatchID
	row.MapName = output.Header.MapName
	row.GameMode = output.Header.GameMode
	row.RoundNumber = output.Header.RoundNumber
	row.PlayerCount = len(output.Header.Players)
	row.Teams = output.Header.Teams
	if output.Analysis != nil {
		row.RoundDuration = output.Analysis.RoundDuration
		for _, ge := range output.Analysis.GameEvents {
			switch ge.Type {
			case "kill":
				row.KillCount++
			case "dbno":
				row.DBNOCount++
			}
		}
		return
	}
	for _, mf := range output.Header.MatchFeedback {
		switch strings.ToLower(mf.Type) {
		case "kill":
			row.KillCount++
		case "dbno":
			row.DBNOCount++
		}
	}
}

func buildMatchSummaries(rounds []RoundSummary) []MatchSummary {
	byKey := make(map[string]*MatchSummary)
	var order []string
	for _, r := range rounds {
		if !r.OK {
			continue
		}
		key := r.MatchID + "|" + r.MapName
		if key == "|" {
			key = r.Source
		}
		ms, ok := byKey[key]
		if !ok {
			ms = &MatchSummary{
				Key:      key,
				MatchID:  r.MatchID,
				MapName:  r.MapName,
				GameMode: r.GameMode,
				Teams:    r.Teams,
			}
			byKey[key] = ms
			order = append(order, key)
		}
		ms.Rounds++
		if r.RoundNumber != 0 {
			ms.RoundNumbers = append(ms.RoundNumbers, r.RoundNumber)
		}
		ms.KillCount += r.KillCount
		ms.DBNOCount += r.DBNOCount
	}
	sort.Strings(order)
	out := make([]MatchSummary, 0, len(order))
	for _, key := range order {
		ms := *byKey[key]
		sort.Ints(ms.RoundNumbers)
		out = append(out, ms)
	}
	return out
}

func sanitizeOutputName(source string) string {
	base := strings.TrimSuffix(source, filepath.Ext(source))
	var b strings.Builder
	lastDash := false
	for _, r := range base {
		keep := unicode.IsLetter(r) || unicode.IsDigit(r)
		if keep {
			b.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	name := strings.Trim(b.String(), "-")
	if name == "" {
		return "round"
	}
	if len(name) > 120 {
		name = name[len(name)-120:]
		name = strings.TrimLeft(name, "-")
	}
	return name
}
