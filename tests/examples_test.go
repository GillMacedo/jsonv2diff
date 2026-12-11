package tests

import (
	"strings"
	"testing"
)

const (
	shopType   = "./examples/shop.Order"
	fixedType  = "./examples/shop/fixed.Order"
	shopDir    = "examples/shop/samples"
	fixedKeeps = "json.FormatDurationAsNano,jsonv2.Deterministic,jsontext.EscapeForHTML"
)

func TestShopFindings(t *testing.T) {
	r := runTool(t, "--format", "json", shopType, shopDir)
	needV2(t, r)
	if r.code != 1 {
		t.Fatalf("exit %d, want 1\n%s", r.code, r.stderr)
	}
	rep := parseReport(t, r)
	if rep.Samples != 3 || rep.Files != 2 || rep.Errors != 2 || rep.Diffs != 6 || rep.BytesOnly != 1 {
		t.Fatalf("counts: %+v", rep)
	}
	checks := []struct {
		sev, dir, path, v1, v2, option string
		samples                        int
	}{
		{"ERROR", "decode", "", "", "", "json.FormatDurationAsNano", 3},
		{"ERROR", "encode", "", "", "", "json.FormatDurationAsNano", 3},
		{"DIFF", "decode", ".Customer.ID", "42", "0", "jsonv2.MatchCaseInsensitiveNames", 1},
		{"DIFF", "decode", ".Customer.Email", `"buyer@example.com"`, `""`, "jsonv2.MatchCaseInsensitiveNames", 1},
		{"DIFF", "encode", "$.coupons", "null", "[]", "jsonv2.FormatNilSliceAsNull", 2},
		{"DIFF", "encode", "$.metadata", "null", "{}", "jsonv2.FormatNilMapAsNull", 2},
		{"DIFF", "encode", "$.gift", "(absent)", "false", "json.OmitEmptyWithLegacySemantics", 2},
		{"DIFF", "encode", "$.items[*].quantity", "(absent)", "0", "json.OmitEmptyWithLegacySemantics", 1},
	}
	for _, c := range checks {
		got := find(rep, c.sev, c.dir, c.path)
		if len(got) != 1 {
			t.Errorf("%s %s %s: found %d findings", c.sev, c.dir, c.path, len(got))
			continue
		}
		f := got[0]
		if f.V1 != c.v1 || f.V2 != c.v2 || strings.Join(f.Options, ",") != c.option || f.Samples != c.samples {
			t.Errorf("%s %s %s: got %+v", c.sev, c.dir, c.path, f)
		}
		if len(f.Cause) != 1 || len(f.Fix) != 1 {
			t.Errorf("%s %s %s: missing cause or fix", c.sev, c.dir, c.path)
		}
	}
	bytesOnly := find(rep, "BYTES", "encode", "")
	if len(bytesOnly) != 1 || strings.Join(bytesOnly[0].Options, ",") != "jsonv2.Deterministic,jsontext.EscapeForHTML" {
		t.Errorf("bytes-only finding: %+v", bytesOnly)
	}
}

// TestShopBytesStable repeats the run whose BYTES finding depends on v2's
// random map order, so a lucky order can't hide jsonv2.Deterministic.
func TestShopBytesStable(t *testing.T) {
	for i := 0; i < 5; i++ {
		r := runTool(t, "--format", "json", "--only", "encode", shopType, "examples/shop/samples/webhooks.jsonl")
		needV2(t, r)
		rep := parseReport(t, r)
		b := find(rep, "BYTES", "encode", "")
		if len(b) != 1 || strings.Join(b[0].Options, ",") != "jsonv2.Deterministic,jsontext.EscapeForHTML" {
			t.Fatalf("run %d: %+v", i, b)
		}
	}
}

func TestFixedIsQuiet(t *testing.T) {
	for _, format := range []string{"text", "json"} {
		for _, level := range []string{"error", "diff", "bytes", "never"} {
			r := runTool(t, "--format", format, "--fail-on", level, "--keep", fixedKeeps, fixedType, shopDir)
			needV2(t, r)
			if r.code != 0 {
				t.Fatalf("%s %s: exit %d\n%s%s", format, level, r.code, r.stdout, r.stderr)
			}
			if format == "text" && !strings.Contains(r.stdout, "No differences between encoding/json and encoding/json/v2 in 3 samples.") {
				t.Errorf("text output:\n%s", r.stdout)
			}
			if format == "json" {
				rep := parseReport(t, r)
				if len(rep.Findings) != 0 || rep.Samples != 3 || rep.FieldsSet != rep.FieldsTotal || len(rep.Kept) != 3 {
					t.Errorf("json report: %+v", rep)
				}
			}
		}
	}
}

// TestFixedWithoutKeep shows that --keep is what makes the fixed type quiet:
// without it, time.Duration still fails under v2 defaults.
func TestFixedWithoutKeep(t *testing.T) {
	r := runTool(t, "--format", "json", fixedType, shopDir)
	needV2(t, r)
	rep := parseReport(t, r)
	if r.code != 1 || rep.Errors != 2 || rep.Diffs != 0 || rep.BytesOnly != 1 {
		t.Errorf("exit %d, report %+v", r.code, rep)
	}
}

func TestExitCodes(t *testing.T) {
	cases := []struct {
		args []string
		want int
	}{
		{[]string{shopType, shopDir}, 1},
		{[]string{"--fail-on", "error", shopType, shopDir}, 1},
		{[]string{"--fail-on", "bytes", shopType, shopDir}, 1},
		{[]string{"--fail-on", "never", shopType, shopDir}, 0},
		// Only BYTES findings are left with these options kept.
		{[]string{"--keep", "json.FormatDurationAsNano", "--fail-on", "diff", fixedType, shopDir}, 0},
		{[]string{"--keep", "json.FormatDurationAsNano", "--fail-on", "bytes", fixedType, shopDir}, 1},
		{[]string{"--keep", "json.FormatDurationAsNano", "--fail-on", "error", fixedType, shopDir}, 0},
		// Only DIFF findings are left once Duration errors are explained.
		{[]string{"--keep", "json.FormatDurationAsNano", "--fail-on", "error", shopType, shopDir}, 0},
		{[]string{"--keep", "json.FormatDurationAsNano", "--fail-on", "diff", shopType, shopDir}, 1},
	}
	for _, c := range cases {
		r := runTool(t, c.args...)
		needV2(t, r)
		if r.code != c.want {
			t.Errorf("%v: exit %d, want %d\n%s", c.args, r.code, c.want, r.stderr)
		}
		if r.stdout == "" {
			t.Errorf("%v: no report on stdout", c.args)
		}
	}
}

func TestOnlyFlag(t *testing.T) {
	r := runTool(t, "--format", "json", "--only", "decode", shopType, shopDir)
	needV2(t, r)
	rep := parseReport(t, r)
	for _, f := range rep.Findings {
		if f.Direction != "decode" {
			t.Errorf("--only decode reported %+v", f)
		}
	}
	r = runTool(t, "--format", "json", "--only", "encode", shopType, shopDir)
	rep = parseReport(t, r)
	for _, f := range rep.Findings {
		if f.Direction != "encode" {
			t.Errorf("--only encode reported %+v", f)
		}
	}
}

func TestStdinAndFlagsAfterArgs(t *testing.T) {
	r := runIn(t, "..", `{"id":"x","customer":{"ID":1},"hold_for":0,"created_at":"2026-03-01T10:00:00Z"}`,
		shopType, "-", "--format", "json", "--fail-on", "never")
	needV2(t, r)
	if r.code != 0 {
		t.Fatalf("exit %d: %s", r.code, r.stderr)
	}
	rep := parseReport(t, r)
	if rep.Samples != 1 || len(find(rep, "ERROR", "decode", "")) != 1 {
		t.Errorf("report: %+v", rep)
	}
	if rep.Findings[0].First != "stdin" {
		t.Errorf("sample name: %q", rep.Findings[0].First)
	}
}
