package tests

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestReadme runs every "$ " line in the README's indented code blocks from
// the repository root and compares its output with the lines that follow.
func TestReadme(t *testing.T) {
	data, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(data), "\n")
	found := 0
	for i := 0; i < len(lines); i++ {
		if !strings.HasPrefix(lines[i], "    $ ") {
			continue
		}
		cmdline := strings.TrimPrefix(lines[i], "    $ ")
		var want []string
		for j := i + 1; j < len(lines); j++ {
			l := lines[j]
			if l == "" && j+1 < len(lines) && strings.HasPrefix(lines[j+1], "    ") && !strings.HasPrefix(lines[j+1], "    $ ") {
				want = append(want, "")
				continue
			}
			if !strings.HasPrefix(l, "    ") || strings.HasPrefix(l, "    $ ") {
				break
			}
			want = append(want, strings.TrimPrefix(l, "    "))
		}
		found++
		if !strings.HasPrefix(cmdline, "go run ./plugin/scripts ") {
			t.Errorf("README command doesn't start with go run ./plugin/scripts: %s", cmdline)
			continue
		}
		args := strings.Fields(strings.TrimPrefix(cmdline, "go run ./plugin/scripts "))
		r := runTool(t, args...)
		needV2(t, r)
		if r.code != 0 {
			t.Errorf("%s: exit %d\n%s", cmdline, r.code, r.stderr)
		}
		if got := strings.TrimRight(r.stdout, "\n"); got != strings.TrimRight(strings.Join(want, "\n"), "\n") {
			t.Errorf("%s: README output differs.\n--- got\n%s\n--- README\n%s", cmdline, got, strings.Join(want, "\n"))
		}
	}
	if found < 3 {
		t.Errorf("found %d commands in the README, expected at least 3", found)
	}
}

// TestReadmeRefusal runs the refusal example from the README.
func TestReadmeRefusal(t *testing.T) {
	data, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatal(err)
	}
	const want = `jsonv2diff: can't trust the input, nothing was reported: order.json: not valid JSON (invalid character 'c' looking for beginning of value); it starts with "curl: (6) Could not resolve host: api.example.com", which looks like command output, a log or an error page, not a payload`
	if !strings.Contains(string(data), "    "+want+"\n") {
		t.Fatal("the README's refusal message changed; update this test")
	}
	dir := t.TempDir()
	os.WriteFile(dir+"/order.json", []byte("curl: (6) Could not resolve host: api.example.com\n"), 0o644)
	cmd := exec.Command(bin, "-C", "../..", "./examples/shop.Order", "order.json")
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 2 || strings.TrimSpace(string(out)) != want {
		t.Errorf("got %v:\n%s", err, out)
	}
}
