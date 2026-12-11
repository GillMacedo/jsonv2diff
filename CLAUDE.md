# jsonv2diff

Claude Code skill and Go CLI that decodes real JSON samples into a user's Go type with `encoding/json` and `encoding/json/v2`, encodes the result with both, and reports each difference with the `encoding/json.DefaultOptionsV1` option that explains it.

## Architecture
`plugin/scripts/main.go` holds the CLI, flags and exit codes. `plugin/scripts/samples.go` reads and splits sample files and refuses anything that isn't complete JSON (`readSamples`, `splitFile`, `invalidReason`). `plugin/scripts/run.go` resolves the package with `go list`, checks the toolchain has `encoding/json/v2`, builds the generated program with `go build -overlay` inside the user's module and runs it (`runHarness`). `plugin/scripts/harness.txt` is the generated program's source; it is Go 1.27 code embedded as text, because the CLI itself builds with Go 1.22. `plugin/scripts/report.go` groups findings and writes text or JSON. `plugin/scripts/explain.go` has a cause and a fix for each of the 21 options. `plugin/skills/checking-json-v2-migration/SKILL.md` tells Claude how to use it. See `docs/architecture.md`.

## Commands
- `make test`: gofmt, vet and tests, including `tests/`, which run the built binary on the examples, on real Go tool output, on a probe type per v1 and v2 difference, and on bad input
- `make lint`: plugin manifest validation (needs Claude Code)
- `make demo`: run on the examples

## Conventions
- Standard library only. The CLI must build with Go 1.22; only `harness.txt` may use Go 1.27 APIs.
- Never write into the user's module: the generated program lives in a temporary directory and an overlay.
- Any input it can't fully read or trust exits 2 with nothing on stdout, whatever `--fail-on` says. Add a case to `badSamples` in `tests/inputs_test.go` for each new kind of input.
- Every explanation follows the `encoding/json` and `encoding/json/v2` documentation of the Go release it names. Confirm new behavior with a case in `tests/harness_test.go`.
- Tests must not assume the machine they run on: build for the host, and check for `encoding/json/v2` with `go list` instead of assuming a Go version.

## Do and don't
- Do run `make test` on Go 1.22 and on Go 1.27 before calling a change done. On Go 1.22 the integration tests check that every run refuses.
- Don't add `go.mod` requirements: the installed plugin has no module.
- Don't recommend the `format` tag option: Go 1.27 rejects it.
- Don't print "No differences" for a run that compared nothing.

## Definition of done
`make test` and `make lint` pass, README output matches a real run, and `ROADMAP.md` and docs are updated when relevant.
