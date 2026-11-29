# Coaching

This folder contains the template of the workspace of an AI agent that conducts coaching sessions: `template/` holds its
instructions (`AGENTS.md`), templates of the files and folders those tell it to keep (`work/.keep` keeps the empty
folder), and `duel-aggregates.json`, the output of `replay aggregate` for the games of the top 100 players of the duel
leaderboard, as reference data to compare a player with. The template is embedded into the binary, and
`bar-replay-analytics init` writes it into the current folder.

## Interface

- `Template fs.FS`: the files of the workspace template under their paths in it, rooted at `template/`
  [embed.go:Template]. It holds:
  - `AGENTS.md`: the coaching agent's instructions
  - `player.md`, `training-log.md`: Markdown templates the agent fills in
  - `duel-aggregates.json`: the `[]aggregate.Group` JSON of the top duel players' games
  - `work/.keep`
- Used by `cmd/bar-replay-analytics/cmd/init.go` through `utils.WriteTemplate(log, coaching.Template, ".")`.

## Invariants

- Everything under `template/` is shipped. `//go:embed all:template` includes dotfiles such as `work/.keep`
  [embed.go:templateFiles]. Don't put files there that are not meant for users' coaching workspaces.
- `init` never overwrites: `utils.WriteTemplate` fails if a file already exists
  (`internal/utils/write_template.go:writeTemplateFile`). Existing workspaces therefore need a changed `AGENTS.md`
  copied in by hand.
- Every change to what `bar-replay-analytics` does or writes (events file, report, commands, flags) must also update
  `template/AGENTS.md` in the same change. The coach learns the meaning of the fields only from that file.
- `template/duel-aggregates.json` is the output of
  `replay aggregate leaderboard --output internal/coaching/template/duel-aggregates.json`. On a refresh, update the
  period and game versions stated in `AGENTS.md` ("Baselines", item 3) by hand.
- `mustSub` panics if `fs.Sub` fails, which the embed directive rules out [embed.go:mustSub].

## Side Effects

- None in this package. The embedded files are read-only, and writing them to disk is done by `utils.WriteTemplate`,
  called from the `init` command.
- Build: the template, including the roughly 6 MB `duel-aggregates.json`, is compiled into the binary.

## Verification

- Run: `go test ./internal/coaching/...` (the package has no tests; this checks that it compiles with the embed)
