# jsonv2diff: find what changes when your Go types move from encoding/json to encoding/json/v2

[![CI](https://github.com/GillMacedo/jsonv2diff/actions/workflows/ci.yml/badge.svg)](https://github.com/GillMacedo/jsonv2diff/actions/workflows/ci.yml) [![MIT license](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

**A Claude Code skill and Go CLI for Go teams moving API types, webhooks, config files and clients to `encoding/json/v2` (Go 1.27). It decodes your real JSON payloads into your own Go type with `encoding/json` and with `encoding/json/v2`, encodes the result with both, and reports every field that comes out different, every payload v2 rejects, and the v1 option that explains each one. It runs offline, in CI or on a laptop, and needs no change to your code.**

Switching `import "encoding/json"` to `import "encoding/json/v2"` still compiles, but v2 has stricter defaults. A client that sends `"email"` to a field named `Email` with no tag stops filling it, because v2 matches names exactly. A `time.Duration` field makes every call fail, because v2 has no default format for it. A nil slice goes out as `[]` instead of `null`, `omitempty` stops dropping `false` and `0`, and a pointer to an empty struct marked `omitempty` disappears from the output. Tests catch some of this. The rest shows up when a consumer gets JSON it didn't expect.

The [official migration guide](https://go.dev/doc/jsonv2-migration) suggests running both versions and comparing, with `jsonsplit` in production. jsonv2diff does the same comparison before you ship, on payloads you already have: request bodies, webhook recordings, golden files and fixtures in `testdata`. For each difference it tries each of the 21 options in `encoding/json.DefaultOptionsV1` on top of v2 and names the ones that remove it, so you know whether to fix a tag, keep an option, or accept the new output.

## What you can ask Claude

- "We want to switch this service to encoding/json/v2. Run jsonv2diff on `./api.Order` with the fixtures in `testdata/orders` and tell me what breaks."
- "Which of our webhook payloads would decode differently under json/v2?"
- "I added omitzero and case:ignore tags. Check the API types again and say which v1 options we still need to pass."
- "Why does v2 drop `emptyDir: {}` from our manifests?"

## Install

As a Claude Code plugin:

    claude plugin marketplace add GillMacedo/jsonv2diff
    claude plugin install jsonv2diff@jsonv2diff-marketplace

Or run it from your module with Go 1.27 or newer. It has no dependencies outside this repository:

    go run github.com/GillMacedo/jsonv2diff/plugin/scripts@v0.1.0 ./api.Order testdata/orders

## Example

`examples/shop` is a made-up order API written the way many services were written for `encoding/json`. `examples/shop/samples` has one API request body and a `.jsonl` file with two webhook payloads. `--fail-on never` keeps the exit code at 0 for this demo; without it, the run exits 1:

    $ go run ./plugin/scripts --fail-on never ./examples/shop.Order examples/shop/samples
    jsonv2diff 0.1.0: shop.Order, 3 samples from 2 files
    decoded each sample with encoding/json and encoding/json/v2, and encoded the decoded value with both
    14 of 14 fields had a value in at least one sample

    ERROR decode  (in 3 of 3 samples, first in examples/shop/samples/create-order.json)
      v1 works, v2 fails: json: cannot unmarshal into Go time.Duration within "/hold_for": no default representation
      option: json.FormatDurationAsNano
      why: v1 writes a time.Duration as a number of nanoseconds, and v2 has no default format for time.Duration and reports an error
      fix: pass json.FormatDurationAsNano(true) to the v2 calls, or give the field a type with its own MarshalJSON and UnmarshalJSON (Go 1.27 rejects the format:nano tag option)

    ERROR encode  (in 3 of 3 samples, first in examples/shop/samples/create-order.json)
      v1 works, v2 fails: json: cannot marshal from Go time.Duration within "/hold_for": no default representation
      option: json.FormatDurationAsNano
      why: v1 writes a time.Duration as a number of nanoseconds, and v2 has no default format for time.Duration and reports an error
      fix: pass json.FormatDurationAsNano(true) to the v2 calls, or give the field a type with its own MarshalJSON and UnmarshalJSON (Go 1.27 rejects the format:nano tag option)

    DIFF decode .Customer.ID  (in 1 of 3 samples, first in examples/shop/samples/create-order.json)
      v1: 42
      v2: 0
      option: jsonv2.MatchCaseInsensitiveNames
      why: v1 matches JSON names to fields without regard to case, v2 needs an exact match
      fix: put the JSON name the clients send in the field's tag, or add the case:ignore tag option

    DIFF decode .Customer.Email  (in 1 of 3 samples, first in examples/shop/samples/create-order.json)
      v1: "buyer@example.com"
      v2: ""
      option: jsonv2.MatchCaseInsensitiveNames
      why: v1 matches JSON names to fields without regard to case, v2 needs an exact match
      fix: put the JSON name the clients send in the field's tag, or add the case:ignore tag option

    DIFF encode $.coupons  (in 2 of 3 samples, first in examples/shop/samples/create-order.json)
      v1: null
      v2: []
      option: jsonv2.FormatNilSliceAsNull
      why: v1 writes a nil slice as null, v2 as []
      fix: pass jsonv2.FormatNilSliceAsNull(true) to the v2 calls, add omitempty if clients accept a missing member (it works the same in v1 and v2 for slices), or make clients accept []

    DIFF encode $.gift  (in 2 of 3 samples, first in examples/shop/samples/create-order.json)
      v1: (absent)
      v2: false
      option: json.OmitEmptyWithLegacySemantics
      why: v1's omitempty leaves out false, 0, nil pointers and nil interfaces, while v2's omitempty leaves out only values that encode as null, "", {} or []
      fix: use omitzero instead of omitempty on bool, number, pointer and interface fields; it works the same in v1 and v2

    DIFF encode $.items[*].quantity  (in 1 of 3 samples, first in examples/shop/samples/create-order.json)
      v1: (absent)
      v2: 0
      option: json.OmitEmptyWithLegacySemantics
      why: v1's omitempty leaves out false, 0, nil pointers and nil interfaces, while v2's omitempty leaves out only values that encode as null, "", {} or []
      fix: use omitzero instead of omitempty on bool, number, pointer and interface fields; it works the same in v1 and v2

    DIFF encode $.metadata  (in 2 of 3 samples, first in examples/shop/samples/create-order.json)
      v1: null
      v2: {}
      option: jsonv2.FormatNilMapAsNull
      why: v1 writes a nil map as null, v2 as {}
      fix: pass jsonv2.FormatNilMapAsNull(true) to the v2 calls, add omitempty if clients accept a missing member (it works the same in v1 and v2 for maps), or make clients accept {}

    BYTES encode  (in 1 of 3 samples, first in examples/shop/samples/webhooks.jsonl:1)
      same JSON, different bytes
      options, together: jsonv2.Deterministic, jsontext.EscapeForHTML
      why: v1 sorts map keys, v2 writes them in random order
      why: v1 escapes <, > and & in strings as \u003c, \u003e and \u0026, v2 writes them as they are
      fix: pass jsonv2.Deterministic(true) where the bytes must be stable, such as signatures, ETags or golden files
      fix: pass jsontext.EscapeForHTML(true) if the output goes into HTML or the bytes must match

    options behind these findings: json.FormatDurationAsNano (2), jsonv2.MatchCaseInsensitiveNames (2), json.OmitEmptyWithLegacySemantics (2), jsonv2.FormatNilSliceAsNull (1), jsonv2.FormatNilMapAsNull (1), jsonv2.Deterministic (1), jsontext.EscapeForHTML (1)
    rerun with --keep OPTION to see what is left once you keep an option
    2 errors, 6 differences, 1 bytes-only difference

`examples/shop/fixed` is the same type after the fixes: `omitzero` on the bool and int fields, `omitempty` on the slice and map, and `case:ignore` on the customer fields. My first version of it named the fields `id` and `email` exactly, and jsonv2diff reported that the webhook payloads, which send `ID` and `Email`, no longer decoded; `case:ignore` accepts both. The `time.Duration` and the byte-level differences are handled by keeping three v1 options on the v2 calls, which `--keep` tells jsonv2diff to do too. With those, it stays quiet:

    $ go run ./plugin/scripts --keep json.FormatDurationAsNano,jsonv2.Deterministic,jsontext.EscapeForHTML ./examples/shop/fixed.Order examples/shop/samples
    jsonv2diff 0.1.0: fixed.Order, 3 samples from 2 files
    decoded each sample with encoding/json and encoding/json/v2, and encoded the decoded value with both
    v2 runs with these v1 options kept: json.FormatDurationAsNano, jsonv2.Deterministic, jsontext.EscapeForHTML
    14 of 14 fields had a value in at least one sample

    No differences between encoding/json and encoding/json/v2 in 3 samples.

### Real data

`tests/testdata/real/govulncheck-buildinfo.json` is the output of `go version -m -json` for govulncheck v1.1.4. Decoded into the standard library's own `runtime/debug.BuildInfo`, it is the same under both versions:

    $ go run ./plugin/scripts runtime/debug.BuildInfo tests/testdata/real/govulncheck-buildinfo.json
    jsonv2diff 0.1.0: debug.BuildInfo, 1 sample from 1 file
    decoded each sample with encoding/json and encoding/json/v2, and encoded the decoded value with both
    13 of 15 fields had a value in at least one sample; no sample sets .Main.Replace, .Deps[*].Replace, so their decoding wasn't compared

    No differences between encoding/json and encoding/json/v2 in 1 sample.

`tests/testdata/real/golist-net-http.json` is `go list -json net/http`. Decoded into `go/build.Package` and encoded again, it gives 31 differences, all nil slices and maps that v2 writes as `[]` and `{}`. Two runs on other real data, made by hand with network access and not part of `make test`:

- **Kubernetes.** The Argo CD v3.2.0 `install.yaml` and the ingress-nginx controller-v1.14.0 cloud manifest, converted to JSON and decoded into `k8s.io/api` v0.34.2 types. Encoding a Deployment with v2 drops `volumes[].emptyDir: {}`, because `EmptyDir` is a pointer marked `omitempty` and v2 omits anything that encodes as `{}`. Without `emptyDir`, the volume has no source, and the API server rejects the Deployment. The same rule drops `resources: {}` and `strategy: {}`, and v2 writes `false` and `0` for many `omitempty` bools and ints.
- **GitHub API.** `go-github` v76 types with live responses from the GitHub REST API (a repository, 20 issues, 10 pull requests, 5 releases). Decoding was the same under both versions. Encoding with v2 drops `gravatar_id` and empty label descriptions, which are `*string` fields with `omitempty` that GitHub sends as `""`: v1 keeps a non-nil pointer to an empty string, v2 omits it.

Add `--format json` for machine-readable output.

## How it works

jsonv2diff writes a small Go program that imports your package, builds it inside your module with `go build -overlay`, so nothing is written to your module, and runs it on each sample:

1. **Decode.** It decodes the sample into a new value of your type with `encoding/json` (v1) and with `encoding/json/v2`, and compares the two Go values field by field, including unexported fields, nil against empty slices and maps, and types with an `Equal` method such as `time.Time`.
2. **Encode.** It encodes the v1 value with both versions and compares the two outputs as JSON, ignoring member order. If they are the same JSON, it compares the bytes and names the cause: map key order or string escaping. The value is passed to `Marshal` as a value, the way `json.Marshal(v)` is called; `--marshal-pointer` passes a pointer instead, the way `json.Marshal(&v)` is called, so `MarshalJSON` methods declared on pointer receivers run.
3. **Explain.** For each difference, it runs v2 again with each `DefaultOptionsV1` option added on its own and lists the options that make the difference go away. When v2 fails, it lists the options that each remove the error, applies the first, and keeps comparing, so an error doesn't hide the differences behind it.

## What it reads

- **`PACKAGE.Type`:** `./api.Order`, `./.Order` for the package in the current directory, or a full import path such as `example.com/shop/api.Order` or `runtime/debug.BuildInfo`. Put `[]` or `map[string]` in front when the payload is a list or a map of the type: `[]./api.Order`. The package can't be a `main` package, because Go can't import those.
- **Samples:** `.json` files with one JSON value each, `.jsonl` or `.ndjson` files with one value per line, directories of those (searched recursively, skipping hidden directories, `vendor` and `node_modules`), and `-` for stdin.
- **`-C DIR`:** run inside DIR, which must be in the Go module that can import the type. Default `.`.
- **`--keep OPTIONS`:** v1 options you will keep passing to the v2 calls, such as `json.FormatDurationAsNano`, comma-separated or repeated. v2 runs with them, so the report shows only what is left.
- **`--only decode` or `--only encode`:** compare only one direction.
- **`--marshal-pointer`:** encode a pointer to the decoded value, the way code that calls `json.Marshal(&v)` does, so `MarshalJSON` methods declared on pointer receivers run in both versions.
- **`--go PATH`:** the `go` command to use. It must be Go 1.27 or newer, because `encoding/json/v2` arrived in Go 1.27. jsonv2diff itself builds with Go 1.22.

## What it reports

| Severity | Meaning |
|---|---|
| `ERROR` | v1 decodes or encodes the sample and v2 returns an error, for example on a duplicate member name, invalid UTF-8, a `time.Duration`, or a `string` tag option on a bool. |
| `DIFF` | Both succeed and the result differs. For decoding, the Go path of the field (`.Customer.Email`); for encoding, the JSON path (`$.items[*].quantity`). |
| `BYTES` | The encoded JSON is the same, but the bytes differ: map key order, or escaping of `<`, `>`, `&`, U+2028 and U+2029. This matters only when something compares or signs the raw bytes. |

Findings with the same path and cause are grouped, with the number of samples and places and the first sample. Each finding names its option, a short explanation and a fix. The header says how many of the type's fields had a value in at least one sample and lists the ones none set: a field no sample sets is still encoded as its zero value, but its decoding wasn't compared.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | Nothing at or above `--fail-on`, which is `diff` by default. Use `--fail-on bytes` to fail on byte-only differences too, `error` to fail only on v2 errors, or `never`. |
| 1 | Findings at or above `--fail-on`. |
| 2 | The input can't be trusted, nothing could be compared, or the flags are wrong. Stdout is empty. |

## When it refuses

jsonv2diff exits 2 and prints only the reason on stderr when it can't trust what it read, whatever `--fail-on` says. For example, a sample saved from a request that failed:

    printf 'curl: (6) Could not resolve host: api.example.com\n' > order.json
    go run ./plugin/scripts ./examples/shop.Order order.json

prints this on stderr. The program exits 2 (under `go run`, Go adds a line `exit status 2` and itself exits 1):

    jsonv2diff: can't trust the input, nothing was reported: order.json: not valid JSON (invalid character 'c' looking for beginning of value); it starts with "curl: (6) Could not resolve host: api.example.com", which looks like command output, a log or an error page, not a payload

It does the same for an empty file, a file that isn't JSON (HTML error pages, `go build`, `go test` and panic output), a `.json` file cut off before its value ends, a `.json` file with several values, a `.jsonl` file whose last line has no line break or whose lines aren't JSON, a UTF-8 byte order mark, a directory with no samples, and a sample that `encoding/json` itself can't decode into the type, decodes without setting a single non-zero value (such as `{}`, `null`, `[]`, or JSON of another type), can't encode again, or panics on. A single bad sample fails the whole run. It also refuses when the type doesn't exist or isn't exported, the package doesn't build or is a `main` package, the directory isn't in a Go module, the Go toolchain has no `encoding/json/v2`, or the generated program stops before it finishes.

A `.jsonl` file cut exactly at a line break is still valid, shorter input, and so is a `.json` file that only lost its final line break. The header says how many samples were read, so check that number.

## Limits

- **Only what the samples exercise.** A field no sample sets is encoded as its zero value, but its decoding isn't compared; the header lists those fields.
- **Default calls only.** It compares `json.Unmarshal` and `json.Marshal` with v2's `Unmarshal` and `Marshal`. Code that uses `Decoder.DisallowUnknownFields`, `Decoder.UseNumber`, `Encoder.SetEscapeHTML` or custom options behaves differently; pass the options you will use with `--keep`.
- **Encoded as a value.** Values are encoded the way `json.Marshal(v)` does it. With `json.Marshal(&v)`, v1 also calls `MarshalJSON` methods on pointer receivers, so a `CallMethodsWithLegacySemantics` difference may not happen in your code.
- **Fresh values only.** It decodes into a new value each time, so differences in how v1 and v2 merge into a value that already holds data (`MergeWithLegacySemantics`) don't show up.
- **Your own `Equal` methods are trusted.** A type whose `Equal` method compares only some fields hides differences in the others.
- **Go 1.27.** Option names and behavior follow Go 1.27.4. Go 1.25 and 1.26 had `encoding/json/v2` behind `GOEXPERIMENT=jsonv2` with some differences, and aren't supported.

## FAQ

**Do I need to migrate to encoding/json/v2?** No. `encoding/json` stays supported, and in Go 1.27 it runs on the v2 code with v1 options. jsonv2diff is for when you decide to move, or want to know what moving would change.

**Why does my field stop decoding under json/v2?** Usually the JSON name differs from the field's name or tag only in case (`email` against `Email`). v1 matched it anyway; v2 needs an exact match. Add the exact name to the tag, or the `case:ignore` tag option to accept both.

**Why does json/v2 fail on time.Duration?** v2 has no default representation for `time.Duration`. Pass `json.FormatDurationAsNano(true)` to keep v1's number of nanoseconds. In Go 1.27 the `format:nano` tag option is parsed but rejected by both v1 and v2.

**Why do I get `[]` instead of `null`?** v2 writes nil slices as `[]` and nil maps as `{}`. Pass `jsonv2.FormatNilSliceAsNull(true)` or `jsonv2.FormatNilMapAsNull(true)`, or add `omitempty`, which treats slices and maps the same way in v1 and v2.

**What's the difference between omitempty and omitzero?** In v2, `omitempty` drops a field that would encode as `null`, `""`, `{}` or `[]`, and `omitzero` drops a field that holds its Go zero value. v1's `omitempty` dropped `false`, `0` and nil pointers. Use `omitzero` on bools, numbers, pointers and interfaces for the same output in both.

**How is this different from jsonsplit?** `jsonsplit` wraps the JSON calls in your program and reports differences from production traffic. jsonv2diff needs no code change and runs on files you already have, before you deploy. They answer the same question at different times, and the options they name are the same.

**Is it an MCP server?** No. It's a skill with one Go program, so `go run` or `go build` is all it needs.

## Tested on

- **Each v1 and v2 difference, as tests:** duplicate names, invalid UTF-8, `[N]byte` both ways, array length, loose RFC 3339 times, base64 with a line break, case-insensitive names, `case:ignore` with underscores, a pointer-receiver `MarshalJSON` (as a value, and with `--marshal-pointer`), `omitempty` on a pointer to an empty struct, a `string` tag option on a bool (where two options each remove the error), nil slices and maps, `time.Duration`, map key order and HTML escaping. The expected options come from the `encoding/json` documentation and were confirmed against Go 1.27.4.
- **Real data in the repository:** `go version -m -json` output of govulncheck v1.1.4 into `runtime/debug.BuildInfo` (stays quiet at every `--fail-on` level), and `go list -json net/http` into `go/build.Package` (31 nil slice and map differences, quiet once both options are kept).
- **Real data by hand:** the Kubernetes and GitHub API runs described above.
- **Input it can't trust:** 18 kinds of bad sample, alone and next to a good one, under every `--fail-on` value and both formats (the 7 kinds that only the generated program can detect run under one level, and one of them under all levels); real output of failing `go build`, `go test`, `go test -json` and a panicking program; bad type names, a package that doesn't build, a `main` package, a type whose `UnmarshalJSON` panics, and a directory outside any module. Every case exits 2 with nothing on stdout. A cut test cuts both example sample files at every byte: only the cut that removes the final line break of the `.json` file and the cut at the line break of the `.jsonl` file are read, and the header then shows the lower sample count. The real `go list` output is cut every 50 bytes and always refused.
- **The installed plugin:** a test copies `plugin/` out of the repository and builds it with the skill's own command.
- **Go versions:** the tests pass with Go 1.27.4 on Linux arm64. With Go 1.22.12 the unit tests pass and every run refuses with exit 2 and the message about `encoding/json/v2`, which the integration tests check.

Not tested: macOS and Windows, Go 1.28, very large sample sets (each difference is checked with up to 21 extra decodes or encodes), and a fresh Claude Code session using the skill. The `go run ...@v0.1.0` line works only once the repository is published.

## Contributing

Contributions are welcome, from people and from people working with AI agents. See [CONTRIBUTING.md](CONTRIBUTING.md). Good first issues are [listed here](https://github.com/GillMacedo/jsonv2diff/issues?q=is%3Aissue+is%3Aopen+label%3A%22good+first+issue%22).

### How pull requests work

1. **Open a PR.** Fork the repo, work on a branch, and keep it to one change. Write a title that says what changes for users, because it becomes the changelog line: `feat:` goes under Added and `fix:` under Fixed.
2. **Automatic check.** Code changes need tests, and `make test` must pass. Changes over 30 lines need a linked open issue (`Closes #<number>`), and a PR can have at most 800 changed lines. If something is missing, a comment tells you what to fix.
3. **Review.** Claude reviews each PR automatically. Code PRs also get a security review and are tested in a sandbox. The review then merges the PR or asks for changes, and a small problem may become a follow-up issue instead. A PR with no new commit 14 days after a change request is closed, and you can reopen it. PRs that change CI, agent settings, npm or Python dependencies, vendored code or build files can't be merged this way, and a comment says so. The same goes for anything the security review doesn't clear.
4. **Release.** A merge that changes what users install becomes a new version within about two hours, with a GitHub Release and, if the project has one, its npm package. Docs and CI changes wait for the next release.

## AI disclosure

This project was largely generated with Claude Code and reviewed by its maintainer.

## About me

I'm Giulliano Macedo, and I build developer tools at GoTech Solutions. Follow along or get in touch:

- GitHub: [GillMacedo](https://github.com/GillMacedo)
- LinkedIn: [giulliano](https://www.linkedin.com/in/giulliano/)
- X: [@giumacedo](https://x.com/giumacedo)

If `jsonv2diff` saved you some prompts, a star helps others find it.

---

Built by [Giulliano Macedo](https://github.com/GillMacedo), GoTech Solutions · [LinkedIn](https://www.linkedin.com/in/giulliano/) · [X](https://x.com/giumacedo)
