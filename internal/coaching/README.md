# Coaching

This folder contains the template of the workspace of an AI agent that conducts coaching sessions: `template/` holds its
instructions (`AGENTS.md`), templates of the files and folders those tell it to keep (`work/.keep` keeps the empty
folder), and `duel-aggregates.json`, the output of `replay aggregate` for the games of the top 100 players of the duel
leaderboard, as reference data to compare a player with. The template is embedded into the binary, and
`bar-replay-analytics init` writes it into the current folder.
