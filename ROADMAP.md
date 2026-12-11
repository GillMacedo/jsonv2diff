# Roadmap

## Done in 0.1.0
- Decode and encode comparison of `encoding/json` and `encoding/json/v2` on real samples, with the option behind each difference.
- `--keep` for options the code will keep passing to v2.

## Next
- Read options from the code's own call sites, so `--keep` isn't needed when the code already passes them.
- Compare `json.Marshal(&v)` as well as `json.Marshal(v)`, for types with pointer-receiver `MarshalJSON` methods.
- Decode into a pre-filled value to show `MergeWithLegacySemantics` differences.
- A GitHub Actions example that runs jsonv2diff on `testdata` in pull requests.
- Group encode findings by Go field when the same field appears at many JSON paths.

## Not planned
- Rewriting tags or call sites automatically.
- Capturing traffic; use `jsonsplit` for production comparison.
