# Security

Report vulnerabilities through [GitHub's private vulnerability reporting](https://github.com/GillMacedo/jsonv2diff/security/advisories/new), not in a public issue.

jsonv2diff builds and runs a program that imports the package you name, so it runs that package's `init` functions and JSON methods, the same as `go test` would. Only run it on code you trust. It writes the generated program to a temporary directory, reads the sample files you pass, and makes no network calls itself; `go build` may download modules if your module needs them and your Go settings allow it.

A case where jsonv2diff reports no difference but `encoding/json` and `encoding/json/v2` behave differently on the same input is a normal bug unless it could hide a security-relevant change, such as a field that stops being validated. If it could, report it privately.
