# tdf

## Overview

Parses setup scripts (`script.txt` and the setup script in a demo file) in the TDF format, accepting and rejecting the
same scripts as the engine's Lua parser (`cont/base/springcontent/gamedata/parse_tdf.lua`, used by
`rts/System/TdfParser.cpp`) and producing the same names and values. The full grammar and the deliberate differences
from the engine are in `doc.go`.

## Interface

- `Parse(script string) (*Section, error)` [parse.go:Parse]; `*ParseError{Line, Message}` for syntax errors
  [parse.go:ParseError].
- `Section` [section.go:Section]: `Value(location)`, `Section(location)`, `Values()`, `Sections()`,
  `Indexed(location)` (e.g. `game\player` yields `player0`, `player1`, ...), `FilterValues(keep)`, `MarshalJSON`,
  `UnmarshalJSON`.
- `Value` [value.go:Value]: `String`, `AsInt`, `AsFloat`, `AsBool`.
- `LocationSeparator` (`\`) and `MaxDepth` (100, variable) [common.go].

## Invariants

- Names of values and sections are lowercased (ASCII only); values keep their case; lookups ignore case
  [section.go:setValue, section.go:setSection, section.go:parent, section.go:lowerASCII].
- Within a section a name is either a value or a section; a later element replaces an earlier one of the same name,
  sections are not merged [section.go:setValue, section.go:setSection].
- Iteration yields names in sorted order; element order is not kept [section.go:sortedByName].
- A nil or zero `*Section` is empty, so lookups chain without nil checks [section.go:Section].
- `Parse` rejects NUL bytes and invalid UTF-8, normalizes `\r\n`, `\n\r` and lone `\r` to `\n`, and rejects nesting
  deeper than `MaxDepth` [parse.go:Parse, parse.go:normalizeNewlines, parse.go:parseSection].
- `UnmarshalJSON` accepts only strings and objects, rejects empty names, data after the object and nesting deeper than
  `MaxDepth`; `null` leaves the section unchanged [section.go:UnmarshalJSON, section.go:decodeMember].
- `Indexed` counts only plain decimal suffixes without leading zeros and keeps gaps [section.go:Indexed,
  section.go:parseIndex].
- `Value` conversions are strict: `AsBool` accepts only `"0"`/`"1"`, `AsFloat` rejects infinite and NaN
  [value.go].

## Side Effects

- None: pure in-memory parsing.

## Verification

- Run: `go test ./internal/tdf/...` (from the repository root)
