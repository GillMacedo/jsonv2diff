# Examples

- `shop/order.go`: a made-up order API type, written the way many services were written for `encoding/json`. It has a `time.Duration`, untagged fields that clients send in lower case, `omitempty` on a bool and an int, and a nil slice and map.
- `shop/fixed/order.go`: the same type after the fixes jsonv2diff suggests. It is quiet when v2 keeps `json.FormatDurationAsNano`, `jsonv2.Deterministic` and `jsontext.EscapeForHTML`.
- `shop/samples/create-order.json`: an API request body, with the customer fields in lower case.
- `shop/samples/webhooks.jsonl`: two webhook payloads, one per line, with the customer fields in the Go field names' case.

All names, addresses and values are made up. Run them from the repository root:

    go run ./plugin/scripts ./examples/shop.Order examples/shop/samples
    go run ./plugin/scripts --keep json.FormatDurationAsNano,jsonv2.Deterministic,jsontext.EscapeForHTML ./examples/shop/fixed.Order examples/shop/samples
