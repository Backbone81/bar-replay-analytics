package mapgen

import (
	"bytes"
	_ "embed"
	"fmt"
	"strconv"
	"strings"
	"text/template"
)

// The metal settings of every map (see the design, "Placement and metal").
const (
	// spotCells is the number of metal map cells of a spot, spotByte their value and spotIncome the T1 income of a
	// whole spot in metal per second, at BAR's 0.001 per cell value.
	spotCells  = 12
	spotByte   = 255
	spotIncome = 2.0

	// MaxMetal is the metal of a metal map byte of 1, so a spot yields spotIncome.
	MaxMetal = spotIncome / (0.001 * spotCells * spotByte)

	// ExtractorRadius is the radius in elmos within which a metal extractor takes the metal map cells.
	ExtractorRadius = 80.0
)

//go:embed mapinfo.lua.tmpl
var mapinfoTemplateText string

// mapinfoTemplate fills mapinfo.lua, quoting strings and formatting numbers for Lua.
var mapinfoTemplate = template.Must(template.New("mapinfo.lua").
	Funcs(template.FuncMap{"lua": LuaString, "number": luaNumber}).
	Parse(mapinfoTemplateText))

// MapInfo returns the mapinfo.lua of the map of p, made in attempt, with a start position per player.
func MapInfo(p Params, attempt int, starts [2]Point) ([]byte, error) {
	var data bytes.Buffer
	err := mapinfoTemplate.Execute(&data, map[string]any{
		"Name":            p.Name(),
		"Description":     p.Description(attempt),
		"Version":         Version,
		"MapFile":         "maps/" + p.Name() + ".smf",
		"MaxMetal":        MaxMetal,
		"ExtractorRadius": ExtractorRadius,
		"MinHeight":       p.MinHeight,
		"MaxHeight":       p.MaxHeight,
		"Starts":          starts,
	})
	if err != nil {
		return nil, fmt.Errorf("mapinfo.lua: %w", err)
	}
	return data.Bytes(), nil
}

// LuaString returns s as a Lua string literal: backslash, quote and control characters escaped as \ddd.
func LuaString(s string) string {
	var quoted strings.Builder
	quoted.WriteByte('"')
	for _, b := range []byte(s) {
		if b < 0x20 || b == 0x7f || b == '"' || b == '\\' {
			fmt.Fprintf(&quoted, "\\%03d", b)
		} else {
			quoted.WriteByte(b)
		}
	}
	quoted.WriteByte('"')
	return quoted.String()
}

// luaNumber returns v as a Lua number without exponent.
func luaNumber(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}
