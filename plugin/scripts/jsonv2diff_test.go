package main

import (
	"bytes"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestParseTarget(t *testing.T) {
	cases := []struct {
		in                string
		pkg, prefix, name string
		bad               bool
	}{
		{in: "./api.Order", pkg: "./api", name: "Order"},
		{in: "./.Order", pkg: "./", name: "Order"},
		{in: "example.com/shop/api.Order", pkg: "example.com/shop/api", name: "Order"},
		{in: "[]example.com/shop/api.Order", pkg: "example.com/shop/api", prefix: "[]", name: "Order"},
		{in: "map[string][]./api.Item", pkg: "./api", prefix: "map[string][]", name: "Item"},
		{in: "runtime/debug.BuildInfo", pkg: "runtime/debug", name: "BuildInfo"},
		{in: "gopkg.in/yaml.v3.Node", pkg: "gopkg.in/yaml.v3", name: "Node"},
		{in: "Order", bad: true},
		{in: "", bad: true},
		{in: ".Order", bad: true},
		{in: "./api.", bad: true},
		{in: "./api.Order-1", bad: true},
	}
	for _, c := range cases {
		got, err := parseTarget(c.in)
		if c.bad {
			if err == nil {
				t.Errorf("%q: want an error, got %+v", c.in, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("%q: %v", c.in, err)
			continue
		}
		if got.Pkg != c.pkg || got.Prefix != c.prefix || got.Name != c.name {
			t.Errorf("%q: got %+v", c.in, got)
		}
	}
}

func TestParseArgs(t *testing.T) {
	o, err := parseArgs([]string{"./api.Order", "a.json", "--fail-on", "never", "--keep=json.FormatDurationAsNano,jsonv2.Deterministic", "-C", "dir", "b.jsonl", "--keep", "jsontext.EscapeForHTML", "--marshal-pointer"})
	if err != nil {
		t.Fatal(err)
	}
	if o.failOn != "never" || o.dir != "dir" || strings.Join(o.args, " ") != "./api.Order a.json b.jsonl" {
		t.Errorf("got %+v", o)
	}
	if !o.marshalPointer {
		t.Error("marshalPointer: got false, want true")
	}
	if strings.Join(o.keep, ",") != "json.FormatDurationAsNano,jsonv2.Deterministic,jsontext.EscapeForHTML" {
		t.Errorf("keep: %v", o.keep)
	}
	for _, bad := range [][]string{
		{"./api.Order"},
		{"./api.Order", "a.json", "--fail-on", "warn"},
		{"./api.Order", "a.json", "--format", "yaml"},
		{"./api.Order", "a.json", "--only", "both"},
		{"./api.Order", "a.json", "--keep", "json.NoSuchOption"},
		{"./api.Order", "a.json", "--color"},
		{"./api.Order", "a.json", "--fail-on"},
		{"./api.Order", "a.json", "--marshal-pointer=true"},
	} {
		if _, err := parseArgs(bad); err == nil {
			t.Errorf("%v: want an error", bad)
		}
	}
}

func TestSplitFile(t *testing.T) {
	good := []struct {
		name, data string
		n          int
	}{
		{"a.json", `{"a":1}`, 1},
		{"a.json", "{\"a\":1}\n", 1},
		{"a.json", "[1,2]\n", 1},
		{"a.jsonl", "{\"a\":1}\n{\"a\":2}\n", 2},
		{"a.ndjson", "{\"a\":1}\n\n{\"a\":2}\n", 2},
	}
	for _, g := range good {
		s, err := splitFile(g.name, []byte(g.data))
		if err != nil || len(s) != g.n {
			t.Errorf("%s %q: got %d samples, %v", g.name, g.data, len(s), err)
		}
	}
	bad := []struct {
		name, data, want string
	}{
		{"a.json", "", "empty"},
		{"a.json", " \n\t\n", "empty"},
		{"a.json", "go: build failed\n", "looks like command output"},
		{"a.json", "<html>502</html>\n", "looks like command output"},
		{"a.json", `{"a": [1, 2`, "cut off"},
		{"a.json", "{\"a\":1}\n{\"a\":2}\n", ".jsonl"},
		{"a.json", "\xef\xbb\xbf{\"a\":1}", "byte order mark"},
		{"a.jsonl", "{\"a\":1}\n{\"a\":", "no line break"},
		{"a.jsonl", "{\"a\":1}\n{\"a\":\n", "cut off"},
		{"a.jsonl", "\n\n", "empty"},
		{"a.jsonl", "panic: runtime error\n", "looks like command output"},
	}
	for _, b := range bad {
		_, err := splitFile(b.name, []byte(b.data))
		if err == nil || !strings.Contains(err.Error(), b.want) {
			t.Errorf("%s %q: want an error with %q, got %v", b.name, b.data, b.want, err)
		}
	}
}

func TestReadSamplesDirectory(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(dir+"/b.json", []byte(`{"a":1}`), 0o644)
	os.WriteFile(dir+"/a.jsonl", []byte("{\"a\":1}\n{\"a\":2}\n"), 0o644)
	os.WriteFile(dir+"/notes.txt", []byte("not a sample"), 0o644)
	os.Mkdir(dir+"/.git", 0o755)
	os.WriteFile(dir+"/.git/x.json", []byte("garbage"), 0o644)
	s, files, err := readSamples([]string{dir}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if files != 2 || len(s) != 3 || !strings.HasSuffix(s[0].File, "a.jsonl") {
		t.Errorf("got %d files, %d samples: %+v", files, len(s), s)
	}
	empty := t.TempDir()
	if _, _, err := readSamples([]string{empty}, nil); err == nil {
		t.Error("a directory with no samples must be refused")
	}
	s, _, err = readSamples([]string{"-"}, strings.NewReader(`{"a":1}`))
	if err != nil || len(s) != 1 || s[0].File != "stdin" {
		t.Errorf("stdin: %+v %v", s, err)
	}
	if _, _, err := readSamples([]string{"-"}, strings.NewReader("")); err == nil {
		t.Error("empty stdin must be refused")
	}
}

// TestExplanationsCoverHarness checks that every option the harness tries
// has an explanation, and that there are no explanations for options it
// doesn't try. Both lists follow encoding/json.DefaultOptionsV1.
func TestExplanationsCoverHarness(t *testing.T) {
	re := regexp.MustCompile(`(?m)^\t\{"((?:json|jsonv2|jsontext)\.[A-Za-z0-9]+)", `)
	var names []string
	for _, m := range re.FindAllStringSubmatch(harnessSource, -1) {
		names = append(names, m[1])
	}
	if len(names) != 21 {
		t.Fatalf("harness lists %d options, DefaultOptionsV1 has 21", len(names))
	}
	var keys []string
	for k := range explanations {
		keys = append(keys, k)
	}
	sort.Strings(names)
	sort.Strings(keys)
	if strings.Join(names, ",") != strings.Join(keys, ",") {
		t.Errorf("harness options and explanations differ:\n%v\n%v", names, keys)
	}
	for k, e := range explanations {
		if e.Cause == "" || e.Fix == "" {
			t.Errorf("%s: empty explanation", k)
		}
		if strings.Contains(e.Fix, "format:") && !strings.Contains(e.Fix, "rejects the format") {
			t.Errorf("%s: Go 1.27 rejects the format tag option, so a fix can't recommend it: %s", k, e.Fix)
		}
	}
}

func sampleResultWith(file string, line int, dec, enc *side) sampleResult {
	return sampleResult{File: file, Line: line, Decode: dec, Encode: enc}
}

func TestBuildReportGroups(t *testing.T) {
	nilSlice := diff{Path: "$[0].tags", V1: "null", V2: "[]", Options: []string{"jsonv2.FormatNilSliceAsNull"}}
	nilSlice2 := nilSlice
	nilSlice2.Path = "$[1].tags"
	res := &harnessResult{
		Type:   "[]shop.Order",
		Fields: []string{"[*].ID", "[*].Tags"},
		Set:    []string{"[*].ID"},
		Results: []sampleResult{
			sampleResultWith("a.jsonl", 1, &side{}, &side{Diffs: []diff{nilSlice, nilSlice2}}),
			sampleResultWith("a.jsonl", 2, &side{V2Err: "no default representation", ErrOptions: []string{"json.FormatDurationAsNano"}}, &side{Diffs: []diff{nilSlice}}),
			sampleResultWith("b.json", 0, &side{}, &side{BytesOnly: []string{"jsonv2.Deterministic"}}),
			sampleResultWith("c.json", 0, &side{Diffs: []diff{{Path: ".X", V1: "1", V2: "2"}}}, &side{}),
		},
	}
	r := buildReport(res, 3, "both", nil)
	if r.Errors != 1 || r.Diffs != 2 || r.BytesOnly != 1 {
		t.Fatalf("counts: %d errors, %d diffs, %d bytes", r.Errors, r.Diffs, r.BytesOnly)
	}
	if r.FieldsSet != 1 || len(r.NeverSet) != 1 || r.NeverSet[0] != "[*].Tags" {
		t.Errorf("coverage: %d %v", r.FieldsSet, r.NeverSet)
	}
	first := r.Findings[0]
	if first.Severity != sevError || first.First != "a.jsonl:2" {
		t.Errorf("errors come first: %+v", first)
	}
	var tags *finding
	for i := range r.Findings {
		if r.Findings[i].Path == "$[*].tags" {
			tags = &r.Findings[i]
		}
	}
	if tags == nil || tags.Samples != 2 || tags.Places != 3 || tags.First != "a.jsonl:1" {
		t.Fatalf("nil-slice group: %+v", tags)
	}
	var unexplained bool
	for _, f := range r.Findings {
		if f.Path == ".X" {
			unexplained = f.Unexplained
		}
	}
	if !unexplained {
		t.Error("a difference no option explains must be marked unexplained")
	}
	for level, want := range map[string]bool{"error": true, "diff": true, "bytes": true, "never": false} {
		if got := failing(r, level); got != want {
			t.Errorf("--fail-on %s: got %v", level, got)
		}
	}
	var buf bytes.Buffer
	writeText(&buf, r)
	for _, want := range []string{
		"jsonv2diff " + version + ": []shop.Order, 4 samples from 3 files",
		"1 of 2 fields had a value in at least one sample; no sample sets [*].Tags",
		"ERROR decode  (in 1 of 4 samples, first in a.jsonl:2)",
		"DIFF encode $[*].tags  (3 places in 2 of 4 samples, first in a.jsonl:1)",
		"BYTES encode  (in 1 of 4 samples, first in b.json)",
		"no single v1 option explains it",
		"1 error, 2 differences, 1 bytes-only difference",
	} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("text output lacks %q:\n%s", want, buf.String())
		}
	}
}

func TestBuildReportClean(t *testing.T) {
	res := &harnessResult{Type: "shop.Order", Results: []sampleResult{sampleResultWith("a.json", 0, &side{}, &side{})}}
	r := buildReport(res, 1, "both", []string{"json.FormatDurationAsNano"})
	for _, level := range []string{"error", "diff", "bytes", "never"} {
		if failing(r, level) {
			t.Errorf("--fail-on %s fails a clean report", level)
		}
	}
	var buf bytes.Buffer
	writeText(&buf, r)
	if !strings.Contains(buf.String(), "No differences between encoding/json and encoding/json/v2 in 1 sample.") ||
		!strings.Contains(buf.String(), "v2 runs with these v1 options kept: json.FormatDurationAsNano") {
		t.Errorf("clean output:\n%s", buf.String())
	}
}

func TestFailingOnlyErrors(t *testing.T) {
	r := report{Findings: []finding{{Severity: sevBytes}, {Severity: sevDiff}}}
	if failing(r, "error") {
		t.Error("--fail-on error must ignore DIFF and BYTES")
	}
	if !failing(r, "diff") || !failing(r, "bytes") {
		t.Error("--fail-on diff and bytes must fail on DIFF")
	}
	r = report{Findings: []finding{{Severity: sevBytes}}}
	if failing(r, "diff") || !failing(r, "bytes") {
		t.Error("BYTES fails only under --fail-on bytes")
	}
}
