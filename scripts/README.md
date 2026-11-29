# scripts

## Overview

Developer helper scripts for the Go module. They are not part of the binary. Two are shell scripts that Makefile
targets call (fuzzing and release notes). One is a standalone Python script that pseudonymizes BAR web service dumps
before they are committed as test data. `__pycache__/` holds Python bytecode and can be ignored.

## Interface

- `fuzz.sh` (Makefile target `fuzz`): runs every `Fuzz*` test of `$PACKAGE`, one after another. It finds them with
  `go test -list '^Fuzz'`.
  - Environment: `PACKAGE` (default `./internal/...`), `FUZZ_TARGET` (name regex, default `.`), `FUZZ_IDLE_MINUTES`
    (default 10), `FUZZ_MAX_MINUTES` (default: no limit), `FUZZ_PARALLEL` (default: GOMAXPROCS).
  - Exits 1 if no fuzz test matches or if any fuzz test fails, and 130 on interrupt (`fuzz.sh:on_interrupt`).
- `release-notes.sh [TAG]` (Makefile target `release-notes`, which writes `tmp/release-notes.md`; `make release` uses
  that file): prints the section of `CHANGELOG.md` whose heading starts with `## <TAG> (`.
  - `TAG` defaults to `$GORELEASER_CURRENT_TAG`, then to `git describe --tags --abbrev=0`.
  - Exits 1 and prints a message to stderr if the section is empty or missing.
- `anonymize_testdata.py SOURCE_DIR DEST_DIR` (no Makefile target; run `python3 -I scripts/anonymize_testdata.py
  SOURCE_DIR DEST_DIR`): copies every `*.json` file of `SOURCE_DIR` to `DEST_DIR` with these replacements:
  - player and spectator names become `Player001`, ... (`names`)
  - Teiserver account IDs become `10000001`, ... (`account_ids`)
  - country codes become `XX`
  - clan IDs become `Clan1`, ... (`clan_ids`)
  - replay IDs become 32-digit hex values, which also renames `replay_<id>.json` files (`replay_ids`,
    `REPLAY_FILE_PATTERN`)
  - `server_match_id` values become `1`, 2, ... (`match_ids`)

  The script recognizes three kinds of response: leaderboard lists, `{"data": [...]}` replay pages, and single replays
  with `AllyTeams` (`anonymize`). Its output goes into `internal/barlive/testdata` (see `internal/barlive/doc.go`).

## Invariants

- `fuzz.sh`: a fuzz test is stopped by sending SIGINT to its process group, which is what Go's fuzzer expects. It
  counts as failed only if its log contains `--- FAIL` or, when the script did not stop it, if `go test` exits non-zero
  (`fuzz.sh:stop_running`, main loop). Time spent gathering the baseline coverage does not count as idle time.
- `release-notes.sh`: drops the blank lines around the section and keeps the ones between entries. It depends on the
  heading format of the `.changelog.yaml` template.
- `anonymize_testdata.py`: `DEST_DIR` must not exist yet (`dest_dir.mkdir(parents=True)` raises otherwise), so the
  original dumps are never touched. Each original value gets the same replacement in every file, so references between
  files still match (`Pseudonyms`). Output is compact JSON (`separators=(",", ":")`, `ensure_ascii=False`).
  Everything else (maps, dates, skills, settings) is kept.

## Side Effects

- `fuzz.sh` creates `tmp/fuzz/` and writes one log per fuzz test there. The fuzz corpus grows in the Go cache. Go
  writes minimized failing inputs to `testdata/fuzz/` of the package.
- `release-notes.sh` reads `CHANGELOG.md` and, with no tag given, runs `git describe`. It writes only to
  stdout and stderr.
- `anonymize_testdata.py` creates `DEST_DIR`, writes the pseudonymized JSON files into it and prints the file mapping
  and replacement counts.

## Verification

- `make fuzz` (optionally `PACKAGE=... FUZZ_TARGET=...`) runs `fuzz.sh`. `make release-notes` runs `release-notes.sh`.
  `anonymize_testdata.py` has no test. Check its output by hand before copying it to `internal/barlive/testdata`, then
  run `go test ./internal/barlive/...`.
