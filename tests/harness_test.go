package tests

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// probeModule is a module whose type triggers one v1 and v2 difference per
// field. The expected options come from the "Migrating to v2" section of the
// encoding/json documentation in Go 1.27.
var probeModule = map[string]string{
	"p/p.go": `package p

import "time"

type Probe struct {
	Name   string            ` + "`json:\"name\"`" + `
	Hash   [4]byte           ` + "`json:\"hash\"`" + `
	Pair   [2]int            ` + "`json:\"pair\"`" + `
	Count  int64             ` + "`json:\"count,string\"`" + `
	When   time.Time         ` + "`json:\"when\"`" + `
	Blob   []byte            ` + "`json:\"blob,omitempty\"`" + `
	FooBar string            ` + "`json:\"fooBar,case:ignore\"`" + `
	Price  Cents             ` + "`json:\"price\"`" + `
	Labels map[string]string ` + "`json:\"labels,omitempty\"`" + `
	Ptr    *Inner            ` + "`json:\"ptr,omitempty\"`" + `
	Plain  string
}

type Inner struct {
	A string ` + "`json:\"a,omitempty\"`" + `
}

// Cents has a MarshalJSON method on a pointer receiver.
type Cents int64

func (c *Cents) MarshalJSON() ([]byte, error) { return []byte(` + "`\"cents\"`" + `), nil }
`,
	"flags/f.go": `package flags

type F struct {
	On bool ` + "`json:\"on,string\"`" + `
	N  int  ` + "`json:\"n\"`" + `
}
`,
}

func TestEachDifference(t *testing.T) {
	dir := writeModule(t, probeModule)
	cases := []struct {
		name, sample         string
		sev, direction, path string
		v1, v2               string
		options              string
	}{
		{"duplicate names", `{"name":"a","name":"b"}`, "ERROR", "decode", "", "", "", "jsontext.AllowDuplicateNames"},
		{"invalid UTF-8", "{\"name\":\"caf\xe9\"}", "ERROR", "decode", "", "", "", "jsontext.AllowInvalidUTF8"},
		{"byte array as numbers", `{"hash":[1,2,3,4]}`, "ERROR", "decode", "", "", "", "json.FormatByteArrayAsArray,json.FormatBytesWithLegacySemantics"},
		{"byte array encoding", `{"hash":[1,2,3,4]}`, "DIFF", "encode", "$.hash", "[1,2,3,4]", `"AQIDBA=="`, "json.FormatByteArrayAsArray"},
		{"array length", `{"pair":[1,2,3]}`, "ERROR", "decode", "", "", "", "json.UnmarshalArrayFromAnyLength"},
		{"loose RFC 3339", `{"when":"2026-03-01T10:00:00,5Z"}`, "ERROR", "decode", "", "", "", "json.ParseTimeWithLooseRFC3339"},
		{"base64 with a line break", `{"blob":"aGVs\nbG8="}`, "ERROR", "decode", "", "", "", "json.ParseBytesWithLooseRFC4648"},
		{"case-insensitive names", `{"NAME":"a"}`, "DIFF", "decode", ".Name", `"a"`, `""`, "jsonv2.MatchCaseInsensitiveNames"},
		{"untagged field in lower case", `{"plain":"a"}`, "DIFF", "decode", ".Plain", `"a"`, `""`, "jsonv2.MatchCaseInsensitiveNames"},
		{"underscores under case:ignore", `{"foo_bar":"x","name":"n"}`, "DIFF", "decode", ".FooBar", `""`, `"x"`, "json.MatchCaseSensitiveDelimiter"},
		{"pointer-receiver MarshalJSON", `{"price":5}`, "DIFF", "encode", "$.price", "5", `"cents"`, "json.CallMethodsWithLegacySemantics"},
		{"omitempty on a pointer to an empty struct", `{"ptr":{},"name":"n"}`, "DIFF", "encode", "$.ptr", "{}", "(absent)", "json.OmitEmptyWithLegacySemantics"},
		{"nil map without omitempty is not reported", `{"name":"n"}`, "", "", "", "", "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := filepath.Join(t.TempDir(), "s.json")
			os.WriteFile(f, []byte(c.sample), 0o644)
			r := runIn(t, dir, "", "--format", "json", "--fail-on", "never", "./p.Probe", f)
			needV2(t, r)
			if r.code != 0 {
				t.Fatalf("exit %d: %s", r.code, r.stderr)
			}
			rep := parseReport(t, r)
			if c.sev == "" {
				for _, f := range rep.Findings {
					if f.Path == "$.labels" || f.Path == "$.blob" || f.Path == "$.ptr" {
						t.Errorf("omitempty on a nil map, slice or pointer behaves the same in v1 and v2: %+v", f)
					}
				}
				return
			}
			got := find(rep, c.sev, c.direction, c.path)
			if len(got) != 1 {
				t.Fatalf("no %s %s %s finding in %+v", c.sev, c.direction, c.path, rep.Findings)
			}
			if strings.Join(got[0].Options, ",") != c.options || (c.v1 != "" && (got[0].V1 != c.v1 || got[0].V2 != c.v2)) {
				t.Errorf("got %+v", got[0])
			}
		})
	}
}

// TestMarshalPointer: with --marshal-pointer the v1 side encodes a pointer
// to the decoded value, the way code that calls json.Marshal(&v) does, so it
// runs the Cents MarshalJSON method and the pointer-receiver finding goes
// away.
func TestMarshalPointer(t *testing.T) {
	dir := writeModule(t, probeModule)
	f := filepath.Join(t.TempDir(), "s.json")
	os.WriteFile(f, []byte(`{"price":5}`), 0o644)
	r := runIn(t, dir, "", "--format", "json", "--fail-on", "never", "./p.Probe", f)
	needV2(t, r)
	if got := find(parseReport(t, r), "DIFF", "encode", "$.price"); len(got) != 1 || got[0].V1 != "5" || got[0].V2 != `"cents"` {
		t.Fatalf("value encoding: %+v", got)
	}
	r = runIn(t, dir, "", "--format", "json", "--fail-on", "never", "--marshal-pointer", "./p.Probe", f)
	needV2(t, r)
	if r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.stderr)
	}
	if got := find(parseReport(t, r), "DIFF", "encode", "$.price"); len(got) != 0 {
		t.Errorf("pointer encoding still reports %+v", got)
	}
}

// TestErrorAlternatives: a string tag option on a bool fails under v2 when
// encoding, and two v1 options each make that error go away.
func TestErrorAlternatives(t *testing.T) {
	dir := writeModule(t, probeModule)
	f := filepath.Join(t.TempDir(), "s.json")
	os.WriteFile(f, []byte(`{"on":"true","n":1}`), 0o644)
	r := runIn(t, dir, "", "--format", "json", "--fail-on", "never", "./flags.F", f)
	needV2(t, r)
	rep := parseReport(t, r)
	enc := find(rep, "ERROR", "encode", "")
	if len(enc) != 1 || strings.Join(enc[0].Options, ",") != "json.ReportErrorsWithLegacySemantics,json.StringifyWithLegacySemantics" {
		t.Fatalf("encode error: %+v", enc)
	}
	dec := find(rep, "ERROR", "decode", "")
	if len(dec) != 1 || strings.Join(dec[0].Options, ",") != "json.StringifyWithLegacySemantics" {
		t.Fatalf("decode error: %+v", dec)
	}
	// With the first alternative applied, the bool loses its quotes.
	d := find(rep, "DIFF", "encode", "$.on")
	if len(d) != 1 || d[0].V1 != `"true"` || d[0].V2 != "true" {
		t.Fatalf("diff behind the error: %+v", d)
	}
	r = runIn(t, dir, "", "--format", "json", "--keep", "json.StringifyWithLegacySemantics", "./flags.F", f)
	if r.code != 0 || len(parseReport(t, r).Findings) != 0 {
		t.Errorf("keeping the option must leave nothing: exit %d\n%s%s", r.code, r.stdout, r.stderr)
	}
}

// TestNothingWrittenToModule checks that the harness lives only in the
// overlay and the temporary directory.
func TestNothingWrittenToModule(t *testing.T) {
	dir := writeModule(t, probeModule)
	before := listTree(t, dir)
	f := filepath.Join(t.TempDir(), "s.json")
	os.WriteFile(f, []byte(`{"name":"n"}`), 0o644)
	r := runIn(t, dir, "", "--fail-on", "never", "./p.Probe", f)
	needV2(t, r)
	if after := listTree(t, dir); after != before {
		t.Errorf("the module changed:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

func listTree(t *testing.T, dir string) string {
	t.Helper()
	var out []string
	filepath.Walk(dir, func(p string, info os.FileInfo, err error) error {
		if err == nil {
			rel, _ := filepath.Rel(dir, p)
			out = append(out, rel)
		}
		return nil
	})
	return strings.Join(out, "\n")
}
