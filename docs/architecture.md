# Architecture

jsonv2diff is one Go program in `plugin/scripts`, built from the `.go` files alone so the installed plugin needs no module. It builds with Go 1.22. The comparison itself runs in a second program, generated from `harness.txt`, which needs Go 1.27 because it imports `encoding/json/v2`.

## Flow
1. **Read the samples** (`samples.go`). `readSamples` expands directories into `.json`, `.jsonl` and `.ndjson` files. `splitFile` refuses empty files, `.json` files that aren't exactly one JSON value (`encoding/json.Valid`), and `.jsonl` files without a final line break or with a line that isn't JSON. `invalidReason` names the likely cause: command output, a cut-off file, several values in a `.json` file, or a byte order mark.
2. **Find the type** (`run.go`). `go env GOMOD` finds the module root. `go list -e -json` resolves the package, refuses `main` packages and reports package errors. `go list encoding/json/v2` checks the toolchain.
3. **Build the harness** (`run.go`, `harness.txt`). The harness source gets the import path and the type, is written to a temporary directory, and is mapped into a new directory at the module root with a `go build -overlay` file, so it can import internal packages and the module's dependencies without anything being written into the module.
4. **Compare** (`harness.txt`). For each sample: refuse it if `encoding/json` can't decode it into the type, decodes it without setting a single non-zero value, can't encode it again, or panics. Then decode with v2 and compare the two Go values (`walk`); encode the v1 value (or a pointer to it, with `--marshal-pointer`) with v1 and v2 and compare the outputs as JSON trees (`jsonDiff`), then as bytes (`bytesCause`). When v2 returns an error, `fixErrors` finds the legacy options that each remove it and keeps going with the first. `attribute` reruns v2 with each legacy option added and records which ones remove each difference. The result goes to a JSON file the CLI reads back; any unknown field, missing result or early exit is a refusal.
5. **Report** (`report.go`, `explain.go`). Findings are grouped by severity, direction, path with indices as `[*]`, and options, counted per sample and per place, and sorted errors first. Each option has a cause and a fix. Text or JSON goes to stdout; exit 1 when a finding reaches `--fail-on`. Any refusal exits 2 with only a message on stderr.

## Go behavior it follows
From Go 1.27.4:
- `encoding/json/v2_options.go`: the "Migrating to v2" list of differences, `DefaultOptionsV1` and the 21 options it sets, and the documentation of each legacy option.
- `encoding/json/v2/doc.go`: struct tag options `omitzero`, `omitempty`, `string`, `case` and `embed`.
- `encoding/json/v2/fields.go`: the `format` tag option is parsed but always reported as unsupported, in v1 and v2, so no fix suggests it.
- `jsontext/options.go`: `AllowDuplicateNames`, `AllowInvalidUTF8`, `EscapeForHTML`, `EscapeForJS` and `PreserveRawStrings`.

## Decisions
See `docs/decisions/`.
