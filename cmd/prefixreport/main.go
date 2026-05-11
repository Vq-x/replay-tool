// prefixreport scans replay files and reports empirical SPAWN entity ID prefixes.
package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/csv"
	"encoding/json"
	"errors"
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

const defaultLimit = 200

type report struct {
	Limit    int       `json:"limit"`
	Scanned  int       `json:"scanned"`
	Skipped  int       `json:"skipped"`
	Groups   []group   `json:"groups"`
	Warnings []warning `json:"warnings,omitempty"`
}

type group struct {
	Source         string         `json:"source"`
	Version        string         `json:"version"`
	CodeVersion    int            `json:"codeVersion"`
	Round          int            `json:"round"`
	FileCount      int            `json:"fileCount"`
	SpawnCount     int            `json:"spawnCount"`
	DominantPrefix prefixCount    `json:"dominantPrefix"`
	Secondary      []prefixCount  `json:"secondaryPrefixes,omitempty"`
	Counts         map[string]int `json:"counts"`
	Warnings       []string       `json:"warnings,omitempty"`
}

type prefixCount struct {
	Prefix string `json:"prefix"`
	Count  int    `json:"count"`
}

type warning struct {
	Source string `json:"source"`
	Error  string `json:"error"`
}

type inputFile struct {
	Source string
	Open   func() (io.ReadCloser, error)
}

type fileSummary struct {
	Source      string
	Version     string
	CodeVersion int
	Round       int
	Counts      map[string]int
	SpawnCount  int
	Warnings    []string
}

func main() {
	zerolog.SetGlobalLevel(zerolog.Disabled)

	format := flag.String("format", "json", "output format: json or csv")
	limit := flag.Int("limit", defaultLimit, "maximum number of .rec files to scan")
	flag.Parse()

	if flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "Usage: prefixreport [-format json|csv] [-limit N] <file.rec|replay.zip|dir> [...]")
		os.Exit(2)
	}
	if *limit < 1 {
		fmt.Fprintln(os.Stderr, "limit must be >= 1")
		os.Exit(2)
	}

	files, discoveryWarnings := discover(flag.Args(), *limit)
	rep := report{Limit: *limit, Warnings: discoveryWarnings}
	for _, w := range discoveryWarnings {
		if w.Source != "" {
			rep.Skipped++
		}
	}
	grouped := make(map[string]*group)
	for _, f := range files {
		s, err := scanFile(f)
		if err != nil {
			rep.Warnings = append(rep.Warnings, warning{Source: f.Source, Error: err.Error()})
			rep.Skipped++
			continue
		}
		rep.Scanned++
		key := strings.Join([]string{s.Source, s.Version, fmt.Sprint(s.CodeVersion), fmt.Sprint(s.Round)}, "\x00")
		g := grouped[key]
		if g == nil {
			g = &group{Source: s.Source, Version: s.Version, CodeVersion: s.CodeVersion, Round: s.Round, Counts: make(map[string]int)}
			grouped[key] = g
		}
		g.FileCount++
		g.SpawnCount += s.SpawnCount
		for p, c := range s.Counts {
			g.Counts[p] += c
		}
		g.Warnings = append(g.Warnings, s.Warnings...)
	}

	for _, g := range grouped {
		finalizeGroup(g)
		rep.Groups = append(rep.Groups, *g)
	}
	sort.Slice(rep.Groups, func(i, j int) bool {
		if rep.Groups[i].Source != rep.Groups[j].Source {
			return rep.Groups[i].Source < rep.Groups[j].Source
		}
		if rep.Groups[i].Round != rep.Groups[j].Round {
			return rep.Groups[i].Round < rep.Groups[j].Round
		}
		return rep.Groups[i].Version < rep.Groups[j].Version
	})

	switch strings.ToLower(*format) {
	case "json":
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(rep); err != nil {
			fatal(err)
		}
	case "csv":
		if err := writeCSV(os.Stdout, rep.Groups); err != nil {
			fatal(err)
		}
	default:
		fmt.Fprintln(os.Stderr, "format must be json or csv")
		os.Exit(2)
	}
}

func discover(paths []string, limit int) ([]inputFile, []warning) {
	var out []inputFile
	var warnings []warning
	add := func(f inputFile) bool {
		if len(out) >= limit {
			return false
		}
		out = append(out, f)
		return len(out) < limit
	}

	for _, path := range paths {
		if len(out) >= limit {
			warnings = append(warnings, warning{Source: path, Error: "limit reached before scanning this input"})
			continue
		}
		info, err := os.Stat(path)
		if err != nil {
			warnings = append(warnings, warning{Source: path, Error: err.Error()})
			continue
		}
		if info.IsDir() {
			filepath.WalkDir(path, func(p string, d os.DirEntry, err error) error {
				if err != nil {
					warnings = append(warnings, warning{Source: p, Error: err.Error()})
					return nil
				}
				if d.IsDir() {
					return nil
				}
				if isRec(p) {
					if !add(fileInput(p)) {
						return filepath.SkipAll
					}
				} else if isZip(p) {
					if !addZipInputs(p, &out, &warnings, limit) {
						return filepath.SkipAll
					}
				}
				return nil
			})
			continue
		}
		if isRec(path) {
			add(fileInput(path))
		} else if isZip(path) {
			addZipInputs(path, &out, &warnings, limit)
		} else {
			warnings = append(warnings, warning{Source: path, Error: "unsupported input (expected .rec, .zip, or directory)"})
		}
	}
	if len(out) >= limit {
		warnings = append(warnings, warning{Source: "", Error: fmt.Sprintf("scan limit reached (%d files)", limit)})
	}
	return out, warnings
}

func fileInput(path string) inputFile {
	return inputFile{Source: path, Open: func() (io.ReadCloser, error) { return os.Open(path) }}
}

func addZipInputs(path string, out *[]inputFile, warnings *[]warning, limit int) bool {
	zr, err := zip.OpenReader(path)
	if err != nil {
		*warnings = append(*warnings, warning{Source: path, Error: err.Error()})
		return true
	}
	defer zr.Close()
	for _, zf := range zr.File {
		if len(*out) >= limit {
			return false
		}
		if zf.FileInfo().IsDir() || !isRec(zf.Name) {
			continue
		}
		zipPath, entry := path, zf.Name
		*out = append(*out, inputFile{
			Source: zipPath + "!" + entry,
			Open: func() (io.ReadCloser, error) {
				zr, err := zip.OpenReader(zipPath)
				if err != nil {
					return nil, err
				}
				for _, candidate := range zr.File {
					if candidate.Name == entry {
						rc, err := candidate.Open()
						if err != nil {
							zr.Close()
							return nil, err
						}
						return &zipEntryReadCloser{ReadCloser: rc, closer: zr.Close}, nil
					}
				}
				zr.Close()
				return nil, os.ErrNotExist
			},
		})
	}
	return len(*out) < limit
}

type zipEntryReadCloser struct {
	io.ReadCloser
	closer func() error
}

func (z *zipEntryReadCloser) Close() error {
	err1 := z.ReadCloser.Close()
	err2 := z.closer()
	if err1 != nil {
		return err1
	}
	return err2
}

func scanFile(f inputFile) (fileSummary, error) {
	rc, err := f.Open()
	if err != nil {
		return fileSummary{}, err
	}
	defer rc.Close()
	r, err := dissect.NewReader(rc)
	if err != nil {
		return fileSummary{}, err
	}
	var buf bytes.Buffer
	if _, err := r.Write(&buf); err != nil {
		return fileSummary{}, err
	}
	counts, total := scanSpawnPrefixes(buf.Bytes())
	s := fileSummary{
		Source:      groupSource(f.Source),
		Version:     r.Header.GameVersion,
		CodeVersion: r.Header.CodeVersion,
		Round:       r.Header.RoundNumber,
		Counts:      counts,
		SpawnCount:  total,
	}
	if total == 0 {
		s.Warnings = append(s.Warnings, "no SPAWN records found")
	}
	if len(counts) > 1 {
		s.Warnings = append(s.Warnings, "multiple SPAWN entity prefixes observed; report is empirical only")
	}
	return s, nil
}

func scanSpawnPrefixes(data []byte) (map[string]int, int) {
	counts := make(map[string]int)
	spawnArchetype := [4]byte{0x61, 0x73, 0x85, 0xFE}
	for i := 12; i+8 <= len(data); i++ {
		if data[i] != spawnArchetype[0] || data[i+1] != spawnArchetype[1] || data[i+2] != spawnArchetype[2] || data[i+3] != spawnArchetype[3] {
			continue
		}
		entityID := binary.LittleEndian.Uint32(data[i-12 : i-8])
		prefix := fmt.Sprintf("0x%04X", entityID>>16)
		counts[prefix]++
	}
	total := 0
	for _, c := range counts {
		total += c
	}
	return counts, total
}

func finalizeGroup(g *group) {
	pairs := make([]prefixCount, 0, len(g.Counts))
	for p, c := range g.Counts {
		pairs = append(pairs, prefixCount{Prefix: p, Count: c})
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].Count != pairs[j].Count {
			return pairs[i].Count > pairs[j].Count
		}
		return pairs[i].Prefix < pairs[j].Prefix
	})
	if len(pairs) > 0 {
		g.DominantPrefix = pairs[0]
		g.Secondary = pairs[1:]
	} else {
		g.Warnings = append(g.Warnings, "no dominant prefix")
	}
	g.Warnings = uniqueStrings(g.Warnings)
}

func writeCSV(w io.Writer, groups []group) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"source", "version", "codeVersion", "round", "fileCount", "spawnCount", "dominantPrefix", "dominantCount", "secondaryPrefixes", "warnings"}); err != nil {
		return err
	}
	for _, g := range groups {
		secondary := make([]string, 0, len(g.Secondary))
		for _, pc := range g.Secondary {
			secondary = append(secondary, fmt.Sprintf("%s:%d", pc.Prefix, pc.Count))
		}
		row := []string{g.Source, g.Version, fmt.Sprint(g.CodeVersion), fmt.Sprint(g.Round), fmt.Sprint(g.FileCount), fmt.Sprint(g.SpawnCount), g.DominantPrefix.Prefix, fmt.Sprint(g.DominantPrefix.Count), strings.Join(secondary, ";"), strings.Join(g.Warnings, ";")}
		if err := cw.Write(row); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

func groupSource(source string) string {
	if idx := strings.Index(source, "!"); idx >= 0 {
		return source[:idx]
	}
	return source
}

func isRec(path string) bool { return strings.EqualFold(filepath.Ext(path), ".rec") }
func isZip(path string) bool { return strings.EqualFold(filepath.Ext(path), ".zip") }

func uniqueStrings(in []string) []string {
	seen := make(map[string]bool)
	out := in[:0]
	for _, s := range in {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

func fatal(err error) {
	if errors.Is(err, flag.ErrHelp) {
		os.Exit(2)
	}
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
