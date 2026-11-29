# bar-replay-analytics (main package)

## Overview

This is the entry point of the `bar-replay-analytics` binary. GoReleaser builds it, and `make build` runs
`go build ./cmd/bar-replay-analytics`. It contains only `main.go`. All commands live in the `cmd` subpackage.

## Interface

- `main()` (`main.go:main`) calls `cmd.Execute()` (import
  `github.com/backbone81/bar-replay-analytics/cmd/bar-replay-analytics/cmd`).
- Subpackage: [`./cmd/README.md`](./cmd/README.md) describes the Cobra command tree: `init`, `install-widget`, and
  `replay inspect|script|play|report|aggregate|download-top`, plus the persistent `--bar-data-dir` flag.

## Invariants

- `main` holds no logic of its own. The exit code comes from `cmd.Execute`: 1 on any command error, 0 otherwise.

## Side Effects

- None directly. See [`./cmd/README.md`](./cmd/README.md) for the side effects of each command.

## Verification

- Run: `go test ./cmd/...` from the module root. There are no tests here, so this checks that the package compiles.
