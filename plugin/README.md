# jsonv2diff plugin

This plugin adds the `checking-json-v2-migration` skill to Claude Code. The skill runs `scripts/main.go`, which decodes real JSON payloads into your Go type with `encoding/json` and `encoding/json/v2`, encodes the result with both, and reports every difference with the `encoding/json` option that explains it. It builds with Go 1.22 or newer and needs Go 1.27 or newer in the module it checks. It reads files only.

See the repository README for examples, exit codes and limits: https://github.com/GillMacedo/jsonv2diff

## Install

    claude plugin marketplace add GillMacedo/jsonv2diff
    claude plugin install jsonv2diff@jsonv2diff-marketplace
