# cmd

## Overview

This folder holds the executables of the Go module `github.com/backbone81/bar-replay-analytics`. There is one binary,
`bar-replay-analytics`, a CLI that reads, plays back, reports on, aggregates and downloads Beyond All Reason replays.
It also sets up a coaching workspace.

## Subdirectories & Boundaries

- `bar-replay-analytics`: [`./bar-replay-analytics/README.md`](./bar-replay-analytics/README.md). The `main`
  package, which only calls `cmd.Execute()`.
  - `bar-replay-analytics/cmd`: [`./bar-replay-analytics/cmd/README.md`](./bar-replay-analytics/cmd/README.md). The
    Cobra command tree (`init`, `install-widget`, `replay inspect|script|play|report|aggregate|download-top`, and the
    hidden, experimental `mapgen`). It
    passes all work to `internal/` packages.
