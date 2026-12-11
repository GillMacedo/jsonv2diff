package tests

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCutFiles cuts sample files at every byte, the way a download or a
// redirect that stops early leaves them, and checks that no cut gives a
// report unless it is still a complete JSON value: a .json file cut before
// its closing brace and a .jsonl file cut mid-line must be refused.
func TestCutFiles(t *testing.T) {
	dir := t.TempDir()
	for _, src := range []string{goodSample, "examples/shop/samples/webhooks.jsonl"} {
		data, err := os.ReadFile(filepath.Join("..", src))
		if err != nil {
			t.Fatal(err)
		}
		end := strings.LastIndexAny(string(data), "}]") + 1
		lines := strings.HasSuffix(src, ".jsonl")
		reported := 0
		for n := 1; n < len(data); n++ {
			p := filepath.Join(dir, "cut"+filepath.Ext(src))
			if err := os.WriteFile(p, data[:n], 0o644); err != nil {
				t.Fatal(err)
			}
			r := runTool(t, "--fail-on", "never", "--format", "json", shopType, p)
			if r.code == 2 {
				if r.stdout != "" {
					t.Fatalf("cut at %d: refused but wrote stdout", n)
				}
				continue
			}
			needV2(t, r)
			reported++
			atLineEnd := data[n-1] == '\n'
			if !lines && n < end || lines && !atLineEnd {
				t.Errorf("%s cut at byte %d of %d was reported:\n%s", src, n, len(data), r.stdout)
				continue
			}
			rep := parseReport(t, r)
			if lines && rep.Samples != strings.Count(string(data[:n]), "\n") {
				t.Errorf("%s cut at byte %d: %d samples in the header, %d lines in the file", src, n, rep.Samples, strings.Count(string(data[:n]), "\n"))
			}
		}
		t.Logf("%s: %d of %d cuts still read as complete input", src, reported, len(data)-1)
	}
}

// TestCutReal cuts the real go list output at every 50th byte.
func TestCutReal(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", golistSample))
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "cut.json")
	for n := 1; n < len(data)-2; n += 50 {
		os.WriteFile(p, data[:n], 0o644)
		r := runTool(t, "--fail-on", "never", "go/build.Package", p)
		mustRefuse(t, r, "cut off")
	}
}
