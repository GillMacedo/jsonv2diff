package main

// explanation says, for one legacy option of encoding/json, what v1 does
// that v2 doesn't, and how to make the type behave the same in both.
// The texts follow the "Migrating to v2" section of the encoding/json
// documentation in Go 1.27 and the field tag options of encoding/json/v2.
type explanation struct {
	Cause string
	Fix   string
}

var explanations = map[string]explanation{
	"json.CallMethodsWithLegacySemantics": {
		Cause: "v1 calls a MarshalJSON method with a pointer receiver only on addressable values and never calls MarshalJSON or UnmarshalJSON for map keys; v2 calls them in both cases",
		Fix:   "declare the method on a value receiver, or make the method's output match the default encoding",
	},
	"json.FormatByteArrayAsArray": {
		Cause: "v1 writes a Go byte array ([N]byte) as a JSON array of numbers, v2 as a base64 string",
		Fix:   "pass json.FormatByteArrayAsArray(true) to the v2 calls, or use a slice if clients accept base64 (Go 1.27 rejects the format tag option)",
	},
	"json.FormatBytesWithLegacySemantics": {
		Cause: "v1 treats slices of named byte types as base64 binary data and accepts a JSON array for them; v2 treats only []byte as binary data",
		Fix:   "use []byte, or pass json.FormatBytesWithLegacySemantics(true) to the v2 calls",
	},
	"json.FormatDurationAsNano": {
		Cause: "v1 writes a time.Duration as a number of nanoseconds, and v2 has no default format for time.Duration and reports an error",
		Fix:   "pass json.FormatDurationAsNano(true) to the v2 calls, or give the field a type with its own MarshalJSON and UnmarshalJSON (Go 1.27 rejects the format:nano tag option)",
	},
	"json.MatchCaseSensitiveDelimiter": {
		Cause: "under case-insensitive matching, v1 compares names like strings.EqualFold, and v2 also ignores dashes and underscores, so foo_bar matches fooBar",
		Fix:   "give the field its exact JSON name in the tag",
	},
	"json.MergeWithLegacySemantics": {
		Cause: "v1 keeps a bool, number, string, array or struct as it was when the JSON holds null, and merges into existing slice and array elements; v2 zeroes the value on null and replaces arrays and slices",
		Fix:   "decode into a fresh value, or keep json.MergeWithLegacySemantics(true) where the merge matters",
	},
	"json.OmitEmptyWithLegacySemantics": {
		Cause: "v1's omitempty leaves out false, 0, nil pointers and nil interfaces, while v2's omitempty leaves out only values that encode as null, \"\", {} or []",
		Fix:   "use omitzero instead of omitempty on bool, number, pointer and interface fields; it works the same in v1 and v2",
	},
	"json.ParseBytesWithLooseRFC4648": {
		Cause: "v1 ignores \\r and \\n inside base64 or base32 data, v2 rejects them",
		Fix:   "send base64 without line breaks, or keep json.ParseBytesWithLooseRFC4648(true)",
	},
	"json.ParseTimeWithLooseRFC3339": {
		Cause: "v1 accepts timestamps that don't follow the RFC 3339 grammar in hour format, sub-second separator or time zone, v2 rejects them",
		Fix:   "fix the producer, or keep json.ParseTimeWithLooseRFC3339(true)",
	},
	"json.ReportErrorsWithLegacySemantics": {
		Cause: "v1 ignores structural problems in a type, such as malformed tags or conflicting names, and reports errors with its own types; v2 reports the problem as an error",
		Fix:   "fix the tag the error names, for example drop a string option that does nothing",
	},
	"json.StringifyWithLegacySemantics": {
		Cause: "v1's string tag option also quotes bools and strings and accepts a quoted null; v2's applies only to numbers and rejects a quoted null",
		Fix:   "keep the string option only on number fields",
	},
	"json.UnmarshalArrayFromAnyLength": {
		Cause: "v1 decodes a JSON array of any length into a Go array, dropping or zeroing the rest; v2 requires the exact length",
		Fix:   "use a slice, or send arrays of the exact length",
	},
	"jsonv2.Deterministic": {
		Cause: "v1 sorts map keys, v2 writes them in random order",
		Fix:   "pass jsonv2.Deterministic(true) where the bytes must be stable, such as signatures, ETags or golden files",
	},
	"jsonv2.FormatNilMapAsNull": {
		Cause: "v1 writes a nil map as null, v2 as {}",
		Fix:   "pass jsonv2.FormatNilMapAsNull(true) to the v2 calls, add omitempty if clients accept a missing member (it works the same in v1 and v2 for maps), or make clients accept {}",
	},
	"jsonv2.FormatNilSliceAsNull": {
		Cause: "v1 writes a nil slice as null, v2 as []",
		Fix:   "pass jsonv2.FormatNilSliceAsNull(true) to the v2 calls, add omitempty if clients accept a missing member (it works the same in v1 and v2 for slices), or make clients accept []",
	},
	"jsonv2.MatchCaseInsensitiveNames": {
		Cause: "v1 matches JSON names to fields without regard to case, v2 needs an exact match",
		Fix:   "put the JSON name the clients send in the field's tag, or add the case:ignore tag option",
	},
	"jsontext.AllowDuplicateNames": {
		Cause: "v1 accepts an object with the same name twice and keeps the last value, v2 rejects the object",
		Fix:   "fix the producer, or pass jsontext.AllowDuplicateNames(true) where you can't",
	},
	"jsontext.AllowInvalidUTF8": {
		Cause: "v1 replaces invalid UTF-8 with U+FFFD, v2 reports an error",
		Fix:   "fix the producer, or pass jsontext.AllowInvalidUTF8(true) where you can't",
	},
	"jsontext.EscapeForHTML": {
		Cause: "v1 escapes <, > and & in strings as \\u003c, \\u003e and \\u0026, v2 writes them as they are",
		Fix:   "pass jsontext.EscapeForHTML(true) if the output goes into HTML or the bytes must match",
	},
	"jsontext.EscapeForJS": {
		Cause: "v1 escapes U+2028 and U+2029, v2 writes them as they are",
		Fix:   "pass jsontext.EscapeForJS(true) if the output goes into JavaScript or the bytes must match",
	},
	"jsontext.PreserveRawStrings": {
		Cause: "v1 keeps the escape sequences already written in raw JSON values such as json.RawMessage, v2 rewrites them",
		Fix:   "keep jsontext.PreserveRawStrings(true) if the raw bytes matter",
	},
}

// explain joins the explanations of the options behind a difference.
func explain(opts []string) (causes, fixes []string) {
	for _, o := range opts {
		if e, ok := explanations[o]; ok {
			causes = append(causes, e.Cause)
			fixes = append(fixes, e.Fix)
		}
	}
	return causes, fixes
}
