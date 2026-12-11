---
name: checking-json-v2-migration
description: Checks what changes when Go code moves from encoding/json to encoding/json/v2 (Go 1.27). Decodes real JSON payloads (request bodies, webhook recordings, fixtures, golden files, .jsonl logs) into the project's own Go type with both versions, encodes the result with both, and reports each field that differs, each payload v2 rejects, and the encoding/json option (from DefaultOptionsV1) that explains it. Use when planning or reviewing a switch to encoding/json/v2, when a field stops decoding or a client gets [] instead of null, false or 0 where a field used to be omitted, a missing {} member, or an error such as "no default representation" for time.Duration, "duplicate object member name" or "invalid UTF-8", and when deciding which v1 options to keep passing to v2 calls.
---

# Checking a move to encoding/json/v2

jsonv2diff builds a small program inside the user's Go module (with `go build -overlay`, so it writes nothing there), decodes each JSON sample into the given type with `encoding/json` and `encoding/json/v2`, encodes the decoded value with both, and names the `DefaultOptionsV1` option behind every difference. It reads files only and makes no network calls. It needs Go 1.27 or newer in the user's environment, because the generated program imports `encoding/json/v2`.

## Get the inputs

1. **The type.** The Go type the code decodes into or encodes from, written `PACKAGE.Type`: `./api.Order`, `./.Order` for the package in the current directory, or `example.com/shop/api.Order`. If the payload is a list or a map of the type, put `[]` or `map[string]` in front. Find it by reading the handler, client or config loader that calls `json.Unmarshal`, `json.NewDecoder(...).Decode` or `json.Marshal`. Types in a `main` package can't be imported; say so instead of moving code.
2. **Real samples.** JSON the code actually receives or sends: `testdata` fixtures, golden files, recorded webhook bodies, `.jsonl` request logs. Ask the user for recordings when the repository has none. Don't invent payloads: a sample you wrote yourself only tests what you already assumed. One value per `.json` file; one value per line in `.jsonl` or `.ndjson`.
3. **Options already chosen.** If the user plans to keep some v1 options on the v2 calls (for example `json.FormatDurationAsNano`), pass them with `--keep`.

## Run it

Build it once, then run it from the user's module:

    go build -o "${TMPDIR:-/tmp}/jsonv2diff" $(ls "${CLAUDE_PLUGIN_ROOT}"/scripts/*.go | grep -v _test.go)
    "${TMPDIR:-/tmp}/jsonv2diff" ./api.Order testdata/orders

Add `-C DIR` to run in another directory of the module, `--format json` for machine-readable output, `--only decode` or `--only encode` for one direction, and `--fail-on bytes|error|never` to change what exits 1.

## Read the exit code first

- **0:** nothing at or above `--fail-on` (default `diff`). Read the header: it says how many samples were read and how many of the type's fields had a value in at least one of them, and lists the fields no sample set. Their decoding wasn't compared.
- **1:** findings at or above `--fail-on`.
- **2:** nothing was compared. The message says why: an empty, cut-off or non-JSON sample, a sample `encoding/json` itself can't decode into the type or decodes to nothing, a type that doesn't exist or doesn't build, a `main` package, a directory outside a module, or a Go toolchain without `encoding/json/v2`. Fix the input and run again. Never describe exit 2 as a clean result.

## Check each finding

- **ERROR:** v1 works and v2 returns an error. The option line lists each v1 option that removes the error on its own; jsonv2diff applies the first and keeps comparing, so later findings show what is behind the error.
- **DIFF decode `.Path`:** the decoded Go value differs at that field. Most common: a JSON name that matches the field only without regard to case (`jsonv2.MatchCaseInsensitiveNames`).
- **DIFF encode `$.path`:** the encoded JSON differs. Common: `null` against `[]` or `{}` (nil slices and maps), `omitempty` fields that v2 now writes (`false`, `0`) or now drops (`""` behind a pointer, `{}`).
- **BYTES encode:** same JSON, different bytes: map key order or `<`, `>`, `&` escaping. It matters only where the bytes are compared or signed (signatures, ETags, golden files, caches).
- **"no single v1 option explains it":** compare the v1 and v2 values by hand and say so in the report.

## Fix, then run again

1. Prefer fixes that make the type behave the same in both versions: `omitzero` instead of `omitempty` on bools, numbers, pointers and interfaces; the exact JSON name in the tag, or `case:ignore` when clients send several spellings.
2. Don't suggest the `format` tag option (`format:nano`, `format:emitnull`, `format:array`): Go 1.27 parses it but rejects it in both v1 and v2. For `time.Duration`, nil-as-null and `[N]byte`, keep the option on the v2 calls instead.
3. After each change, run again, with `--keep` for options the user decided to keep, until the remaining findings are ones the user accepts.

## Report

1. Errors first, then differences, then bytes-only: the path, v1 and v2 values, how many samples, the option, and the fix.
2. The list of options the code would need to keep, or the tag changes that make them unnecessary.
3. What wasn't compared: fields no sample set, and the limits below.

## Don't

Don't say the migration is safe because jsonv2diff found nothing: it compares only the samples it was given, decodes into fresh values (so merge behavior isn't covered), encodes values the way `json.Marshal(v)` does, and uses default calls, not `Decoder.DisallowUnknownFields` or other options in the code. Don't change the user's call sites or tags without asking.
