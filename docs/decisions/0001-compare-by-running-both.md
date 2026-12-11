# 0001: Compare by running both versions, not by reading the code

## Context
Most v1 and v2 differences depend on the data: a case mismatch only matters if a client sends a different case, a nil slice only if the value is nil. A static check of struct tags would flag every `omitempty` and every untagged field, most of which never differ in practice.

## Decision
jsonv2diff decodes and encodes real samples with both versions, using the user's own type, and reports only what differs. The explanation comes from rerunning v2 with each `DefaultOptionsV1` option, not from a list of rules.

## Consequences
Results are only as good as the samples. The report shows how many of the type's fields the samples set and lists the rest. A new Go release that changes v2 behavior is picked up without code changes; only the option list and explanations need updating.
