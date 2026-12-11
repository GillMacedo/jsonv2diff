# Changelog

All notable changes are documented here, in [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) format. This project uses [Semantic Versioning](https://semver.org/).

## [Unreleased]

## [0.1.0] - 2026-12-11

### Added
- `jsonv2diff` CLI and the `checking-json-v2-migration` skill: decode JSON samples into a Go type with `encoding/json` and `encoding/json/v2`, encode the result with both, and report each difference.
- ERROR, DIFF and BYTES findings, grouped by path, with the `DefaultOptionsV1` options that explain each one, a short cause and a fix.
- `--keep` to run v2 with the v1 options you will keep, `--only decode|encode`, `--fail-on error|diff|bytes|never`, text and JSON output.
- `.json`, `.jsonl` and `.ndjson` samples, directories and stdin; a coverage line listing the fields no sample set.
- Exit 2 with nothing on stdout for samples, types or toolchains it can't trust.
