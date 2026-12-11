# Real data

- `govulncheck-buildinfo.json`: output of `go version -m -json` for govulncheck v1.1.4 (`golang.org/x/vuln/cmd/govulncheck@v1.1.4`), installed with `go install` and Go 1.27.4 on linux/arm64. The tests decode it into `runtime/debug.BuildInfo`.
- `golist-net-http.json`: output of `go list -json net/http` with Go 1.27.4 on linux/arm64. The tests decode it into `go/build.Package`.

Both files are unedited command output and hold no paths outside the Go installation. govulncheck and Go are BSD-3-Clause; the files describe them and contain none of their code.
