package tests

import (
	"strings"
	"testing"
)

const (
	// go version -m -json of govulncheck v1.1.4, built with Go 1.27.4.
	buildInfoSample = "tests/testdata/real/govulncheck-buildinfo.json"
	// go list -json net/http, Go 1.27.4.
	golistSample = "tests/testdata/real/golist-net-http.json"
)

// TestRealBuildInfo is a healthy case: real go version -m -json output in
// the standard library's own type. It must stay quiet at every level.
func TestRealBuildInfo(t *testing.T) {
	for _, level := range []string{"error", "diff", "bytes"} {
		r := runTool(t, "--format", "json", "--fail-on", level, "runtime/debug.BuildInfo", buildInfoSample)
		needV2(t, r)
		if r.code != 0 {
			t.Fatalf("--fail-on %s: exit %d\n%s%s", level, r.code, r.stdout, r.stderr)
		}
		rep := parseReport(t, r)
		if len(rep.Findings) != 0 || rep.FieldsSet < 12 {
			t.Errorf("report: %+v", rep)
		}
	}
}

// TestRealGoList decodes real go list -json output into go/build.Package.
// Every difference is a nil slice or map that v2 writes as [] or {}.
func TestRealGoList(t *testing.T) {
	r := runTool(t, "--format", "json", "go/build.Package", golistSample)
	needV2(t, r)
	if r.code != 1 {
		t.Fatalf("exit %d: %s", r.code, r.stderr)
	}
	rep := parseReport(t, r)
	if rep.Errors != 0 || rep.Diffs < 20 || rep.BytesOnly != 0 {
		t.Fatalf("counts: %d errors, %d diffs, %d bytes", rep.Errors, rep.Diffs, rep.BytesOnly)
	}
	for _, f := range rep.Findings {
		if f.Direction != "encode" || len(f.Options) != 1 {
			t.Errorf("unexpected finding %+v", f)
			continue
		}
		switch f.Options[0] {
		case "jsonv2.FormatNilSliceAsNull":
			if f.V1 != "null" || f.V2 != "[]" {
				t.Errorf("%+v", f)
			}
		case "jsonv2.FormatNilMapAsNull":
			if f.V1 != "null" || f.V2 != "{}" {
				t.Errorf("%+v", f)
			}
		default:
			t.Errorf("unexpected option in %+v", f)
		}
	}
	for _, path := range []string{"$.CgoFiles", "$.TestImportPos"} {
		if len(find(rep, "DIFF", "encode", path)) != 1 {
			t.Errorf("no finding for %s", path)
		}
	}
	keep := "jsonv2.FormatNilSliceAsNull,jsonv2.FormatNilMapAsNull"
	r = runTool(t, "--keep", keep, "go/build.Package", golistSample)
	if r.code != 0 || !strings.Contains(r.stdout, "No differences") {
		t.Errorf("with %s kept: exit %d\n%s%s", keep, r.code, r.stdout, r.stderr)
	}
}
