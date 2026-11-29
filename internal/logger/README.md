# logger

## Overview

A compact `log/slog` handler for the CLI's console output: one line per record,
`HH:MM:SS <level letter> <message> (key: "value", ...)`.

## Interface

- `New(writer io.Writer) *slog.Logger` [logger.go:New]: a logger with `NewHandler(writer, nil)`.
- `NewHandler(writer io.Writer, config *Config) *Handler` [handler.go:NewHandler].
- `Handler` [handler.go:Handler] implements `slog.Handler`: `Enabled`, `Handle`, `WithAttrs`, `WithGroup`.
- `Config{Level slog.Leveler}` [config.go:Config].

## Invariants

- A nil `config` or nil `Level` means `slog.LevelInfo` [handler.go:NewHandler].
- Levels print as `D`, `I`, `W`, `E`; others print `Level.String()` [handler.go:Handle].
- Attribute values are resolved and printed with `%q`; handler-level attributes come before record attributes
  [handler.go:Handle].
- `WithGroup` records the group but `Handle` does not prefix keys with group names [handler.go:WithGroup,
  handler.go:Handle].
- Handlers derived with `WithAttrs`/`WithGroup` share the writer's mutex, so concurrent writes do not interleave
  [handler.go:withGroupOrAttrs, handler.go:Handle].

## Side Effects

- `Handle` writes one formatted line to the writer under a mutex [handler.go:Handle].

## Verification

- Run: `go test ./internal/logger/...` (from the repository root; the package has no tests)
