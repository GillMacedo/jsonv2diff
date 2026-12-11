# 0002: Generate a program and build it with an overlay

## Context
Only code inside the user's module can import its packages, including internal ones, with its dependency versions. The CLI must also build with Go 1.22, which has no `encoding/json/v2`.

## Decision
The CLI writes the comparison program to a temporary directory and builds it with `go build -overlay`, mapping it into a new directory at the module root. The program's source is embedded as `harness.txt`, so the CLI never compiles it. The CLI and the program talk through two JSON files in the temporary directory.

## Consequences
Nothing is written into the user's module, and the module's own `go.mod`, `vendor` directory and build settings apply. Building the program runs the package's `init` functions and JSON methods, as `go test` would. Build errors are shown to the user with the temporary paths removed.
