.PHONY: test lint demo

test:
	test -z "$$(gofmt -l plugin tests examples)"
	go vet ./...
	go test -race ./...

lint:
	claude plugin validate ./plugin --strict
	claude plugin validate . --strict

# The shop example exits 1 because it has differences on purpose.
demo:
	go run ./plugin/scripts ./examples/shop.Order examples/shop/samples || test $$? -eq 1
	go run ./plugin/scripts --keep json.FormatDurationAsNano,jsonv2.Deterministic,jsontext.EscapeForHTML ./examples/shop/fixed.Order examples/shop/samples
	go run ./plugin/scripts runtime/debug.BuildInfo tests/testdata/real/govulncheck-buildinfo.json
