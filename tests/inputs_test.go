package tests

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const goodSample = "examples/shop/samples/create-order.json"

// badSamples are files that must never produce a report. The ones marked
// harness reach the generated program, which must refuse them too.
var badSamples = []struct {
	name, data, want string
	harness          bool
}{
	{"empty.json", "", "file is empty", false},
	{"blank.json", "\n \n", "file is empty", false},
	{"garbage.json", "garbage here\n", "looks like command output", false},
	{"html.json", "<html><body>502 Bad Gateway</body></html>\n", "looks like command output", false},
	{"curl-error.json", "curl: (6) Could not resolve host: api.example.com\n", "looks like command output", false},
	{"cut.json", `{"id": "ord_1", "customer": {"ID": 4`, "cut off", false},
	{"two-values.json", "{\"id\":\"a\"}\n{\"id\":\"b\"}\n", ".jsonl", false},
	{"bom.json", "\xef\xbb\xbf{\"id\":\"a\"}\n", "byte order mark", false},
	{"cut.jsonl", "{\"id\":\"a\",\"hold_for\":0}\n{\"id\":\"b\",\"ho", "no line break", false},
	{"cut-mid.jsonl", "{\"id\":\"a\",\"hold_for\":0}\n{\"id\":\"b\",\"ho\n", "cut off", false},
	{"empty.jsonl", "\n", "file is empty", false},
	{"null.json", "null\n", "without setting a single non-zero value", true},
	{"empty-object.json", "{}\n", "without setting a single non-zero value", true},
	{"empty-array.json", "[]\n", "can't decode it", true},
	{"number.json", "42\n", "can't decode it", true},
	{"other-type.json", `{"login":"someone","id":1,"site_admin":false}`, "can't decode it", true},
	{"unknown-keys.json", `{"foo":1,"bar":"x"}`, "without setting a single non-zero value", true},
	{"go-test-events.jsonl", "{\"Time\":\"2026-01-01T00:00:00Z\",\"Action\":\"fail\",\"Package\":\"x\"}\n", "without setting a single non-zero value", true},
}

func writeBad(t *testing.T, dir, name, data string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestBadSamples(t *testing.T) {
	dir := t.TempDir()
	for _, b := range badSamples {
		p := writeBad(t, dir, b.name, b.data)
		levels := []string{"error", "diff", "bytes", "never"}
		formats := []string{"text", "json"}
		if b.harness {
			// These reach the generated program; one level and format
			// alone and next to a good sample keep the test fast, and the
			// loop below covers the rest.
			levels, formats = []string{"never"}, []string{"json"}
		}
		for _, level := range levels {
			for _, format := range formats {
				for _, args := range [][]string{{p}, {goodSample, p}, {p, goodSample}} {
					all := append([]string{"--fail-on", level, "--format", format, shopType}, args...)
					r := runTool(t, all...)
					if b.harness {
						needV2(t, r)
					}
					t.Run(b.name, func(t *testing.T) { mustRefuse(t, r, b.want) })
				}
			}
		}
	}
	// Every level and format for one sample the harness refuses.
	p := writeBad(t, dir, "x-null.json", "null\n")
	for _, level := range []string{"error", "diff", "bytes", "never"} {
		for _, format := range []string{"text", "json"} {
			r := runTool(t, "--fail-on", level, "--format", format, shopType, goodSample, p)
			needV2(t, r)
			mustRefuse(t, r, "without setting a single non-zero value")
		}
	}
}

// TestRealFailureOutput feeds the tool what real failed commands print:
// go build on a broken package, go test with a failing test (plain and
// -json), and a program that panics.
func TestRealFailureOutput(t *testing.T) {
	mod := writeModule(t, map[string]string{
		"broken/b.go":       "package broken\n\nfunc F() int { return \"x\" }\n",
		"failing/f.go":      "package failing\n",
		"failing/f_test.go": "package failing\n\nimport \"testing\"\n\nfunc TestFails(t *testing.T) { t.Fatal(\"boom\") }\n",
		"crash/main.go":     "package main\n\nfunc main() { var m map[string]int; m[\"a\"] = 1 }\n",
	})
	outDir := t.TempDir()
	capture := func(name string, args ...string) string {
		cmd := exec.Command("go", args...)
		cmd.Dir = mod
		out, err := cmd.CombinedOutput()
		if err == nil {
			t.Fatalf("go %v was supposed to fail:\n%s", args, out)
		}
		return writeBad(t, outDir, name, string(out))
	}
	files := []string{
		capture("build.json", "build", "./broken"),
		capture("test.json", "test", "./failing"),
		capture("test-json.json", "test", "-json", "./failing"),
		capture("panic.json", "run", "./crash"),
		// Valid JSON lines: only the generated program can refuse these.
		capture("test-json.jsonl", "test", "-json", "./failing"),
	}
	for _, f := range files {
		for _, level := range []string{"diff", "never"} {
			r := runTool(t, "--fail-on", level, shopType, goodSample, f)
			if strings.HasSuffix(f, ".jsonl") {
				needV2(t, r)
			}
			mustRefuse(t, r, filepath.Base(f))
		}
	}
}

func TestBadTypes(t *testing.T) {
	mod := writeModule(t, map[string]string{
		"broken/b.go": "package broken\n\ntype X struct{ A int \n",
		"cmd/m.go":    "package main\n\ntype M struct{ A int }\n\nfunc main() {}\n",
		"panicky/p.go": `package panicky

type P struct{ N Num }

type Num int

func (n *Num) UnmarshalJSON(b []byte) error {
	if string(b) == "13" {
		panic("unlucky")
	}
	*n = 1
	return nil
}
`,
	})
	sample := writeBad(t, t.TempDir(), "a.json", `{"A":1,"N":13}`)
	cases := []struct {
		dir  string
		args []string
		want string
	}{
		{"..", []string{"foo", goodSample}, "write it as PACKAGE.Type"},
		{"..", []string{"", goodSample}, "write it as PACKAGE.Type"},
		{"..", []string{"./nonexistent.X", goodSample}, "package ./nonexistent"},
		{"..", []string{"--go", "/nonexistent/go", shopType, goodSample}, "/nonexistent/go"},
		{"..", []string{"--fail-on", "warn", shopType, goodSample}, "--fail-on must be"},
		{"..", []string{"--marshal-pointer=true", shopType, goodSample}, "takes no value"},
		{"..", []string{shopType}, "give a type and at least one sample"},
		{"..", []string{shopType, "/nonexistent/sample.json"}, "no such file"},
		{"..", []string{shopType, "examples/shop/fixed"}, "has no .json"},
		{mod, []string{"./cmd.M", sample}, "main package"},
		{t.TempDir(), []string{"./x.Y", sample}, "not inside a Go module"},
		// These need Go 1.27 to get past the toolchain check.
		{"..", []string{"./examples/shop.order", goodSample}, "undefined: shop.order"},
		{"..", []string{"./examples/shop.Missing", goodSample}, "undefined: shop.Missing"},
		{mod, []string{"./panicky.P", sample}, "panicked on it: unlucky"},
		{mod, []string{"./broken.X", sample}, "syntax error"},
	}
	for _, c := range cases {
		r := runIn(t, c.dir, "", c.args...)
		if strings.Contains(c.want, "panicked") || strings.Contains(c.want, "undefined") || strings.Contains(c.want, "syntax") {
			needV2(t, r)
		}
		t.Run(c.want, func(t *testing.T) { mustRefuse(t, r, c.want) })
	}
}
