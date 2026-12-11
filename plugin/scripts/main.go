// Command jsonv2diff decodes and encodes real JSON samples with
// encoding/json and encoding/json/v2, using your own Go type, and reports
// every place where the two disagree, with the v1 option that explains it.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

const version = "0.1.0"

const usage = `usage: jsonv2diff [flags] PACKAGE.Type SAMPLE...

Decodes each JSON sample into PACKAGE.Type with encoding/json and with
encoding/json/v2, encodes the decoded value with both, and reports every
difference, with the encoding/json option that explains it.

PACKAGE.Type is ./api.Order, ./.Order for the package in -C, or
example.com/shop/api.Order. Put [] or map[string] in front for a payload
that is a list or map of the type. SAMPLE is a .json file with one value,
a .jsonl or .ndjson file with one value per line, a directory of those,
or - for stdin.

Flags:
  -C DIR             run in DIR, inside the Go module that has the type (default .)
  --only MODE        decode or encode (default both)
  --fail-on LEVEL    exit 1 at or above: error, diff, bytes or never (default diff)
  --format FORMAT    text or json (default text)
  --keep OPTIONS     encoding/json options you will keep passing to the v2
                     calls, comma-separated, such as json.FormatDurationAsNano;
                     v2 is run with them (repeatable)
  --marshal-pointer  encode a pointer to the decoded value, the way
                     json.Marshal(&v) is called, so MarshalJSON methods on
                     pointer receivers run; otherwise the value is encoded,
                     like json.Marshal(v)
  --go PATH          the go command to use (default go); it must be Go 1.27 or newer
  --version          print the version

Exit codes: 0 nothing at or above --fail-on, 1 findings at or above
--fail-on, 2 the input can't be trusted or the flags are wrong (stdout is
empty).
`

type options struct {
	dir            string
	only           string
	failOn         string
	format         string
	goBin          string
	keep           []string
	marshalPointer bool
	args           []string
}

func parseArgs(argv []string) (options, error) {
	o := options{dir: ".", failOn: "diff", format: "text", goBin: "go"}
	var keep string
	valued := map[string]*string{"-C": &o.dir, "--only": &o.only, "--fail-on": &o.failOn, "--format": &o.format, "--go": &o.goBin, "--keep": &keep}
	for i := 0; i < len(argv); i++ {
		a := argv[i]
		if a == "--" {
			o.args = append(o.args, argv[i+1:]...)
			break
		}
		if a == "-" || !strings.HasPrefix(a, "-") {
			o.args = append(o.args, a)
			continue
		}
		name, val, hasVal := strings.Cut(a, "=")
		if strings.HasPrefix(name, "-") && !strings.HasPrefix(name, "--") && name != "-C" {
			name = "-" + name
		}
		if name == "--marshal-pointer" {
			if hasVal {
				return o, fmt.Errorf("flag %s takes no value", name)
			}
			o.marshalPointer = true
			continue
		}
		p, ok := valued[name]
		if !ok {
			return o, fmt.Errorf("unknown flag %s", a)
		}
		if !hasVal {
			if i+1 >= len(argv) {
				return o, fmt.Errorf("flag %s needs a value", a)
			}
			i++
			val = argv[i]
		}
		*p = val
		if name == "--keep" {
			for _, k := range strings.Split(val, ",") {
				k = strings.TrimSpace(k)
				if k == "" {
					continue
				}
				if _, ok := explanations[k]; !ok {
					return o, fmt.Errorf("--keep: unknown option %q; use one of the names in the report's option lines, such as json.FormatDurationAsNano", k)
				}
				o.keep = append(o.keep, k)
			}
			keep = ""
		}
	}
	switch o.only {
	case "", "decode", "encode":
	default:
		return o, fmt.Errorf("--only must be decode or encode, not %q", o.only)
	}
	switch o.failOn {
	case "error", "diff", "bytes", "never":
	default:
		return o, fmt.Errorf("--fail-on must be error, diff, bytes or never, not %q", o.failOn)
	}
	switch o.format {
	case "text", "json":
	default:
		return o, fmt.Errorf("--format must be text or json, not %q", o.format)
	}
	if len(o.args) < 2 {
		return o, errors.New("give a type and at least one sample file")
	}
	return o, nil
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(argv []string, stdin io.Reader, stdout, stderr io.Writer) int {
	for _, a := range argv {
		switch a {
		case "--version", "-version":
			fmt.Fprintln(stdout, "jsonv2diff", version)
			return 0
		case "-h", "-help", "--help":
			fmt.Fprint(stdout, usage)
			return 0
		}
	}
	o, err := parseArgs(argv)
	if err != nil {
		fmt.Fprintf(stderr, "jsonv2diff: %v\n\n%s", err, usage)
		return 2
	}
	fail := func(err error) int {
		fmt.Fprintf(stderr, "jsonv2diff: can't trust the input, nothing was reported: %v\n", err)
		return 2
	}
	t, err := parseTarget(o.args[0])
	if err != nil {
		return fail(err)
	}
	samples, files, err := readSamples(o.args[1:], stdin)
	if err != nil {
		return fail(err)
	}
	mode := o.only
	if mode == "" {
		mode = "both"
	}
	res, err := runHarness(runConfig{GoBin: o.goBin, Dir: o.dir, Mode: mode, Keep: o.keep, MarshalPointer: o.marshalPointer}, t, samples)
	if err != nil {
		return fail(err)
	}
	var refused []string
	for _, s := range res.Results {
		if s.Refuse != "" {
			refused = append(refused, where(s.File, s.Line)+": "+s.Refuse)
		}
	}
	if len(refused) > 0 {
		more := ""
		if len(refused) > 5 {
			more = fmt.Sprintf("\n  and %d more", len(refused)-5)
			refused = refused[:5]
		}
		return fail(fmt.Errorf("%s can't be compared:\n  %s%s", plural(len(refused), "sample", "samples"), strings.Join(refused, "\n  "), more))
	}
	r := buildReport(res, files, mode, o.keep)
	var buf bytes.Buffer
	if o.format == "json" {
		if err := writeJSON(&buf, r); err != nil {
			return fail(err)
		}
	} else {
		writeText(&buf, r)
	}
	stdout.Write(buf.Bytes())
	if failing(r, o.failOn) {
		return 1
	}
	return 0
}
