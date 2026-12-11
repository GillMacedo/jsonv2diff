package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

//go:embed harness.txt
var harnessSource string

// target is the Go type to check, split from the command line.
type target struct {
	Pkg    string // as given: ./api, example.com/m/api
	Prefix string // [] and map[string] prefixes
	Name   string // the type name
}

var posRE = regexp.MustCompile(`^[0-9]+:[0-9]+: `)

var typeRE = regexp.MustCompile(`^((?:\[\]|map\[string\]|\*)*)(.+)\.([A-Za-z_][A-Za-z0-9_]*)$`)

func parseTarget(s string) (target, error) {
	m := typeRE.FindStringSubmatch(s)
	if m == nil || m[2] == "" {
		return target{}, fmt.Errorf("type %q: write it as PACKAGE.Type, such as ./api.Order, ./.Order for the package in -C, or example.com/shop/api.Order, optionally with [] or map[string] in front", s)
	}
	return target{Prefix: m[1], Pkg: m[2], Name: m[3]}, nil
}

// harnessResult is what the generated program writes.
type harnessResult struct {
	GoVersion string
	Type      string
	Fields    []string
	Set       []string
	Results   []sampleResult
}

type sampleResult struct {
	File   string
	Line   int
	Refuse string
	Decode *side
	Encode *side
}

type side struct {
	V2Err       string
	ErrOptions  []string
	Together    bool
	Unexplained bool
	Diffs       []diff
	BytesOnly   []string
}

type diff struct {
	Path    string
	V1      string
	V2      string
	Options []string
}

// inputError means the input can't be trusted; the run exits 2.
type inputError struct{ msg string }

func (e inputError) Error() string { return e.msg }

func refuse(format string, a ...any) error { return inputError{fmt.Sprintf(format, a...)} }

type runConfig struct {
	GoBin          string
	Dir            string
	Mode           string
	Keep           []string
	MarshalPointer bool
}

func goCmd(cfg runConfig, dir string, args ...string) ([]byte, error) {
	cmd := exec.Command(cfg.GoBin, args...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return out, errors.New(msg)
	}
	return out, nil
}

func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	if len(lines) > n {
		lines = append([]string{"..."}, lines[len(lines)-n:]...)
	}
	return strings.Join(lines, "\n  ")
}

// runHarness builds the generated program inside the module of cfg.Dir with
// an overlay, so nothing is written to the module, and runs it on samples.
func runHarness(cfg runConfig, t target, samples []sample) (*harnessResult, error) {
	dir, err := filepath.Abs(cfg.Dir)
	if err != nil {
		return nil, err
	}
	gomod, err := goCmd(cfg, dir, "env", "GOMOD")
	if err != nil {
		return nil, refuse("can't run %s env GOMOD in %s: %v", cfg.GoBin, dir, err)
	}
	mod := strings.TrimSpace(string(gomod))
	if mod == "" || mod == os.DevNull {
		return nil, refuse("%s is not inside a Go module (no go.mod found), so the type can't be imported; use -C to point at the module", dir)
	}
	root := filepath.Dir(mod)

	out, err := goCmd(cfg, dir, "list", "-e", "-json=ImportPath,Name,Error", t.Pkg)
	if err != nil {
		return nil, refuse("go list %s failed: %v", t.Pkg, lastLines(err.Error(), 6))
	}
	var pkg struct {
		ImportPath string
		Name       string
		Error      *struct{ Err string }
	}
	dec := json.NewDecoder(bytes.NewReader(out))
	if err := dec.Decode(&pkg); err != nil {
		return nil, refuse("go list %s gave unreadable output: %v", t.Pkg, err)
	}
	if dec.More() {
		return nil, refuse("%s names more than one package; name exactly one", t.Pkg)
	}
	if pkg.Error != nil {
		return nil, refuse("package %s: %s", t.Pkg, lastLines(pkg.Error.Err, 6))
	}
	if pkg.Name == "main" {
		return nil, refuse("package %s is a main package, which Go can't import; move the type to a non-main package or check a type from one", pkg.ImportPath)
	}
	importPath := pkg.ImportPath

	if _, err := goCmd(cfg, dir, "list", "encoding/json/v2"); err != nil {
		v, _ := goCmd(cfg, dir, "env", "GOVERSION")
		return nil, refuse("this Go toolchain (%s) has no encoding/json/v2: run jsonv2diff with Go 1.27 or newer (GOTOOLCHAIN=go1.27.0 works too)", strings.TrimSpace(string(v)))
	}

	tmp, err := os.MkdirTemp("", "jsonv2diff-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)

	src := strings.NewReplacer(
		"JSONV2DIFF_IMPORT", importPath,
		"JSONV2DIFF_TYPE", t.Prefix+"target."+t.Name,
	).Replace(harnessSource)
	srcFile := filepath.Join(tmp, "main.go")
	if err := os.WriteFile(srcFile, []byte(src), 0o600); err != nil {
		return nil, err
	}
	var hdir string
	for i := 0; ; i++ {
		hdir = filepath.Join(root, fmt.Sprintf("_jsonv2diff_harness%d", os.Getpid()+i))
		if _, err := os.Stat(hdir); os.IsNotExist(err) {
			break
		}
	}
	overlay, _ := json.Marshal(map[string]map[string]string{"Replace": {filepath.Join(hdir, "main.go"): srcFile}})
	ovFile := filepath.Join(tmp, "overlay.json")
	if err := os.WriteFile(ovFile, overlay, 0o600); err != nil {
		return nil, err
	}
	bin := filepath.Join(tmp, "harness")
	if _, err := goCmd(cfg, root, "build", "-overlay", ovFile, "-o", bin, "./"+filepath.Base(hdir)); err != nil {
		var keepLines []string
		for _, l := range strings.Split(err.Error(), "\n") {
			if strings.Contains(l, filepath.Base(hdir)) && strings.HasPrefix(l, "#") {
				continue
			}
			if i := strings.Index(l, srcFile+":"); i >= 0 {
				l = posRE.ReplaceAllString(strings.TrimSpace(l[i+len(srcFile)+1:]), "")
				l = strings.ReplaceAll(l, "target.", pkg.Name+".")
			}
			keepLines = append(keepLines, l)
		}
		msg := strings.Join(keepLines, "\n")
		return nil, refuse("can't build a program that uses %s%s.%s: %s", t.Prefix, importPath, t.Name, lastLines(msg, 8))
	}

	manifest, err := json.Marshal(samples)
	if err != nil {
		return nil, err
	}
	mfile := filepath.Join(tmp, "samples.json")
	if err := os.WriteFile(mfile, manifest, 0o600); err != nil {
		return nil, err
	}
	rfile := filepath.Join(tmp, "result.json")
	encode := "value"
	if cfg.MarshalPointer {
		encode = "pointer"
	}
	cmd := exec.Command(bin, mfile, rfile, cfg.Mode, strings.Join(cfg.Keep, ","), encode)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	cmd.Stdout = &stderr
	if err := cmd.Run(); err != nil {
		return nil, refuse("the check program stopped before it finished (%v), so nothing is reported; this usually means a MarshalJSON or UnmarshalJSON method panicked:\n  %s", err, lastLines(stderr.String(), 12))
	}
	raw, err := os.ReadFile(rfile)
	if err != nil {
		return nil, refuse("the check program wrote no result: %v", err)
	}
	var res harnessResult
	rdec := json.NewDecoder(bytes.NewReader(raw))
	rdec.DisallowUnknownFields()
	if err := rdec.Decode(&res); err != nil {
		return nil, refuse("the check program's result is unreadable: %v", err)
	}
	if len(res.Results) != len(samples) {
		return nil, refuse("the check program returned %d results for %d samples", len(res.Results), len(samples))
	}
	return &res, nil
}
