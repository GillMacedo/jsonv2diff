package main

import (
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
)

// Severity of a finding, from worst to mildest.
const (
	sevError = "ERROR" // v2 fails where v1 works
	sevDiff  = "DIFF"  // v2 gives a different value
	sevBytes = "BYTES" // same JSON, different bytes
)

var sevRank = map[string]int{sevError: 3, sevDiff: 2, sevBytes: 1}

type finding struct {
	Severity    string   `json:"severity"`
	Direction   string   `json:"direction"`
	Path        string   `json:"path,omitempty"`
	Error       string   `json:"error,omitempty"`
	V1          string   `json:"v1,omitempty"`
	V2          string   `json:"v2,omitempty"`
	Options     []string `json:"options"`
	Together    bool     `json:"together,omitempty"`
	Unexplained bool     `json:"unexplained,omitempty"`
	First       string   `json:"first"`
	Samples     int      `json:"samples"`
	Places      int      `json:"places"`
	Cause       []string `json:"cause,omitempty"`
	Fix         []string `json:"fix,omitempty"`
	key         string
	order       int
	lastSample  int
}

type report struct {
	Version     string    `json:"version"`
	Type        string    `json:"type"`
	GoVersion   string    `json:"goVersion"`
	Checked     string    `json:"checked"`
	Kept        []string  `json:"kept"`
	Files       int       `json:"files"`
	Samples     int       `json:"samples"`
	FieldsTotal int       `json:"fieldsTotal"`
	FieldsSet   int       `json:"fieldsSet"`
	NeverSet    []string  `json:"neverSet"`
	Findings    []finding `json:"findings"`
	Errors      int       `json:"errors"`
	Diffs       int       `json:"diffs"`
	BytesOnly   int       `json:"bytesOnly"`
}

var indexRE = regexp.MustCompile(`\[[0-9]+\]`)

func normPath(p string) string { return indexRE.ReplaceAllString(p, "[*]") }

// where names a sample: the file, plus the line for .jsonl files.
func where(file string, line int) string {
	if line == 0 {
		return file
	}
	return fmt.Sprintf("%s:%d", file, line)
}

func buildReport(res *harnessResult, files int, mode string, keep []string) report {
	r := report{
		Version:   version,
		Type:      res.Type,
		GoVersion: res.GoVersion,
		Files:     files,
		Samples:   len(res.Results),
		NeverSet:  []string{},
		Kept:      append([]string{}, keep...),
		Findings:  []finding{},
	}
	switch mode {
	case "decode":
		r.Checked = "decoded each sample with encoding/json and encoding/json/v2"
	case "encode":
		r.Checked = "decoded each sample with encoding/json, then encoded it with encoding/json and encoding/json/v2"
	default:
		r.Checked = "decoded each sample with encoding/json and encoding/json/v2, and encoded the decoded value with both"
	}
	set := map[string]bool{}
	for _, s := range res.Set {
		set[s] = true
	}
	r.FieldsTotal = len(res.Fields)
	for _, f := range res.Fields {
		if set[f] {
			r.FieldsSet++
		} else {
			r.NeverSet = append(r.NeverSet, f)
		}
	}
	byKey := map[string]*finding{}
	add := func(f finding, where string, sample int) {
		f.Path = normPath(f.Path)
		f.key = strings.Join([]string{f.Severity, f.Direction, f.Path, strings.Join(f.Options, "+"), fmt.Sprint(f.Together, f.Unexplained)}, "|")
		if g, ok := byKey[f.key]; ok {
			g.Places++
			if g.lastSample != sample {
				g.lastSample = sample
				g.Samples++
			}
			return
		}
		f.First = where
		f.Samples = 1
		f.Places = 1
		f.lastSample = sample
		f.order = len(byKey)
		if f.Options == nil {
			f.Options = []string{}
		}
		f.Cause, f.Fix = explain(f.Options)
		byKey[f.key] = &f
	}
	for i, s := range res.Results {
		where := where(s.File, s.Line)
		for _, sd := range []struct {
			dir string
			s   *side
		}{{"decode", s.Decode}, {"encode", s.Encode}} {
			if sd.s == nil {
				continue
			}
			if sd.s.V2Err != "" {
				add(finding{Severity: sevError, Direction: sd.dir, Error: sd.s.V2Err, Options: sd.s.ErrOptions, Together: sd.s.Together, Unexplained: sd.s.Unexplained}, where, i)
			}
			for _, d := range sd.s.Diffs {
				add(finding{Severity: sevDiff, Direction: sd.dir, Path: d.Path, V1: d.V1, V2: d.V2, Options: d.Options, Unexplained: len(d.Options) == 0}, where, i)
			}
			if len(sd.s.BytesOnly) > 0 {
				opts := sd.s.BytesOnly
				unexpl := len(opts) == 1 && opts[0] == "unexplained"
				if unexpl {
					opts = nil
				}
				add(finding{Severity: sevBytes, Direction: sd.dir, Options: opts, Unexplained: unexpl}, where, i)
			}
		}
	}
	for _, f := range byKey {
		r.Findings = append(r.Findings, *f)
		switch f.Severity {
		case sevError:
			r.Errors++
		case sevDiff:
			r.Diffs++
		case sevBytes:
			r.BytesOnly++
		}
	}
	sort.SliceStable(r.Findings, func(i, j int) bool {
		a, b := r.Findings[i], r.Findings[j]
		if sevRank[a.Severity] != sevRank[b.Severity] {
			return sevRank[a.Severity] > sevRank[b.Severity]
		}
		if a.Direction != b.Direction {
			return a.Direction < b.Direction
		}
		return a.order < b.order
	})
	return r
}

func plural(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, one)
	}
	return fmt.Sprintf("%d %s", n, many)
}

func writeText(w io.Writer, r report) {
	fmt.Fprintf(w, "jsonv2diff %s: %s, %s from %s\n", r.Version, r.Type,
		plural(r.Samples, "sample", "samples"), plural(r.Files, "file", "files"))
	fmt.Fprintf(w, "%s\n", r.Checked)
	if len(r.Kept) > 0 {
		fmt.Fprintf(w, "v2 runs with these v1 options kept: %s\n", strings.Join(r.Kept, ", "))
	}
	if r.FieldsTotal > 0 {
		fmt.Fprintf(w, "%d of %d fields had a value in at least one sample", r.FieldsSet, r.FieldsTotal)
		if len(r.NeverSet) > 0 {
			shown := r.NeverSet
			more := ""
			if len(shown) > 8 {
				more = fmt.Sprintf(" and %d more", len(shown)-8)
				shown = shown[:8]
			}
			fmt.Fprintf(w, "; no sample sets %s%s, so their decoding wasn't compared", strings.Join(shown, ", "), more)
		}
		fmt.Fprintln(w)
	}
	fmt.Fprintln(w)
	if len(r.Findings) == 0 {
		fmt.Fprintf(w, "No differences between encoding/json and encoding/json/v2 in %s.\n", plural(r.Samples, "sample", "samples"))
		return
	}
	for _, f := range r.Findings {
		head := f.Severity + " " + f.Direction
		if f.Path != "" {
			head += " " + f.Path
		}
		count := fmt.Sprintf("in %d of %d samples", f.Samples, r.Samples)
		if f.Places > f.Samples {
			count = fmt.Sprintf("%d places in %d of %d samples", f.Places, f.Samples, r.Samples)
		}
		fmt.Fprintf(w, "%s  (%s, first in %s)\n", head, count, f.First)
		switch f.Severity {
		case sevError:
			fmt.Fprintf(w, "  v1 works, v2 fails: %s\n", f.Error)
		case sevDiff:
			fmt.Fprintf(w, "  v1: %s\n  v2: %s\n", f.V1, f.V2)
		case sevBytes:
			fmt.Fprintf(w, "  same JSON, different bytes\n")
		}
		if f.Unexplained || len(f.Options) == 0 {
			if f.Severity == sevError && len(f.Options) > 0 {
				fmt.Fprintf(w, "  options tried: %s, and the error remains\n", strings.Join(f.Options, ", "))
			} else {
				fmt.Fprintf(w, "  no single v1 option explains it; compare the two results by hand\n")
			}
		} else if len(f.Options) > 1 && (f.Together || f.Severity == sevBytes) {
			fmt.Fprintf(w, "  options, together: %s\n", strings.Join(f.Options, ", "))
		} else {
			fmt.Fprintf(w, "  option: %s\n", strings.Join(f.Options, ", or "))
		}
		for _, c := range f.Cause {
			fmt.Fprintf(w, "  why: %s\n", c)
		}
		for _, x := range f.Fix {
			fmt.Fprintf(w, "  fix: %s\n", x)
		}
		fmt.Fprintln(w)
	}
	counts := map[string]int{}
	var names []string
	for _, f := range r.Findings {
		for _, o := range f.Options {
			if counts[o] == 0 {
				names = append(names, o)
			}
			counts[o]++
		}
	}
	if len(names) > 1 {
		sort.SliceStable(names, func(i, j int) bool { return counts[names[i]] > counts[names[j]] })
		var parts []string
		for _, n := range names {
			parts = append(parts, fmt.Sprintf("%s (%d)", n, counts[n]))
		}
		fmt.Fprintf(w, "options behind these findings: %s\n", strings.Join(parts, ", "))
		fmt.Fprintf(w, "rerun with --keep OPTION to see what is left once you keep an option\n")
	}
	fmt.Fprintf(w, "%s, %s, %s\n", plural(r.Errors, "error", "errors"), plural(r.Diffs, "difference", "differences"), plural(r.BytesOnly, "bytes-only difference", "bytes-only differences"))
}

func writeJSON(w io.Writer, r report) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}

// failing reports whether the findings reach the --fail-on level.
func failing(r report, failOn string) bool {
	min := map[string]int{"error": 3, "diff": 2, "bytes": 1, "never": 99}[failOn]
	for _, f := range r.Findings {
		if sevRank[f.Severity] >= min {
			return true
		}
	}
	return false
}
