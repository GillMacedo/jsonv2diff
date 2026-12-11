# 0003: Refuse input it can't trust

## Context
A sample that isn't JSON, or that `encoding/json` decodes to nothing, compares equal under v1 and v2: both fail, or both give the zero value. Reporting "no differences" for it would be wrong. A saved error page, a failed `curl`, the output of a failed build or a file cut off mid-download are easy to pass by mistake.

## Decision
Any sample that isn't one complete JSON value, that `encoding/json` can't decode into the type, decodes without setting a single non-zero value, can't encode again, or panics on, fails the whole run with exit 2 and nothing on stdout, whatever `--fail-on` says. So does a type that doesn't build, a toolchain without `encoding/json/v2`, and a comparison program that stops early or writes an unreadable result.

## Consequences
One bad sample in a directory stops the run, and the message names it. A `.jsonl` file cut exactly at a line break is still valid input; the header shows the number of samples read.
