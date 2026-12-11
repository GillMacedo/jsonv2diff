// Package tests runs jsonv2diff as a binary, the way the skill does, on the
// examples, on real Go tool output, on types built to trigger each v1 and v2
// difference, and on input it must refuse.
package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var (
	bin   string
	hasV2 bool // the go command in PATH has encoding/json/v2
)

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "jsonv2diff-tests")
	if err != nil {
		panic(err)
	}
	bin = filepath.Join(dir, "jsonv2diff")
	cmd := exec.Command("go", "build", "-o", bin, "./plugin/scripts")
	cmd.Dir = ".."
	if out, err := cmd.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "building jsonv2diff: %v\n%s", err, out)
		os.Exit(1)
	}
	// jsonv2diff needs Go 1.27 for the program it generates. With an older
	// toolchain every run must refuse, and the tests check that instead.
	hasV2 = exec.Command("go", "list", "encoding/json/v2").Run() == nil
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

type result struct {
	code           int
	stdout, stderr string
}

// runTool runs jsonv2diff from the repository root.
func runTool(t *testing.T, args ...string) result {
	t.Helper()
	return runIn(t, "..", "", args...)
}

func runIn(t *testing.T, dir, stdin string, args ...string) result {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader(stdin)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatal(err)
	}
	return result{code, out.String(), errb.String()}
}

// needV2 skips the rest of a test that needs Go 1.27, after checking that
// the tool refuses with exit 2 instead of reporting anything.
func needV2(t *testing.T, r result) {
	t.Helper()
	if hasV2 {
		return
	}
	if r.code != 2 || r.stdout != "" || !strings.Contains(r.stderr, "has no encoding/json/v2") {
		t.Fatalf("without encoding/json/v2 the tool must refuse: exit %d\nstdout:\n%s\nstderr:\n%s", r.code, r.stdout, r.stderr)
	}
	t.Skip("the go command has no encoding/json/v2; checked that the tool refuses")
}

// mustRefuse checks the contract for input that can't be trusted.
func mustRefuse(t *testing.T, r result, want string) {
	t.Helper()
	if r.code != 2 {
		t.Errorf("exit %d, want 2\nstdout:\n%s\nstderr:\n%s", r.code, r.stdout, r.stderr)
	}
	if r.stdout != "" {
		t.Errorf("stdout must be empty when refusing, got:\n%s", r.stdout)
	}
	if !strings.Contains(r.stderr, "nothing was reported") && !strings.Contains(r.stderr, "usage:") {
		t.Errorf("stderr doesn't say nothing was reported:\n%s", r.stderr)
	}
	if want != "" && !strings.Contains(r.stderr, want) {
		t.Errorf("stderr lacks %q:\n%s", want, r.stderr)
	}
}

type jsonFinding struct {
	Severity, Direction, Path, Error, V1, V2, First string
	Options                                         []string
	Unexplained                                     bool
	Samples, Places                                 int
	Cause, Fix                                      []string
}

type jsonReport struct {
	Version, Type, GoVersion, Checked string
	Kept, NeverSet                    []string
	Files, Samples                    int
	FieldsTotal, FieldsSet            int
	Findings                          []jsonFinding
	Errors, Diffs, BytesOnly          int
}

func parseReport(t *testing.T, r result) jsonReport {
	t.Helper()
	var rep jsonReport
	dec := json.NewDecoder(strings.NewReader(r.stdout))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&rep); err != nil {
		t.Fatalf("JSON output doesn't parse: %v\n%s\nstderr:\n%s", err, r.stdout, r.stderr)
	}
	return rep
}

// find returns the findings with the given severity, direction and path.
func find(rep jsonReport, sev, dir, path string) []jsonFinding {
	var out []jsonFinding
	for _, f := range rep.Findings {
		if f.Severity == sev && f.Direction == dir && f.Path == path {
			out = append(out, f)
		}
	}
	return out
}

// writeModule creates a Go module in a temporary directory.
func writeModule(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	files["go.mod"] = "module example.com/probe\n\ngo 1.22\n"
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}
