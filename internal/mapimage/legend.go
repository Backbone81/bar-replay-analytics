package mapimage

import (
	"fmt"
	"math"
)

// Legend returns one line per active layer of p, for the title strip and stdout: what the layer shows and how much of
// it the picture holds.
func Legend(p Picture) []string {
	var lines []string
	if p.Grid != nil {
		lines = append(lines, fmt.Sprintf("grid: the report's cells, columns A-%s, rows 1-%d",
			p.Grid.ColumnNames[len(p.Grid.ColumnNames)-1], len(p.Grid.RowEdges)-1))
	}
	if p.Spawns != nil {
		lines = append(lines, fmt.Sprintf("spawns (circles by team): %d", len(p.Spawns)))
	}
	if p.MetalSpots != nil {
		lines = append(lines, fmt.Sprintf("mex spots (grey squares): %d", len(p.MetalSpots)))
	}
	if p.GeoSpots != nil {
		lines = append(lines, fmt.Sprintf("geo vents (green diamonds): %d", len(p.GeoSpots)))
	}
	if len(p.Marks) > 0 {
		lines = append(lines, fmt.Sprintf("marks (white crosses): %d", len(p.Marks)))
	}
	if p.Losses != nil {
		lines = append(lines, dotsLine("losses (red)", "units lost", p.Losses))
	}
	if p.Kills != nil {
		lines = append(lines, dotsLine("kills (blue, where the victim died)", "units killed", p.Kills))
	}
	if p.Losses != nil || p.Kills != nil {
		width, height, scale := mapArea(p)
		lines = append(lines, fmt.Sprintf(
			"heat: opacity log(1+v)/log(1+peak) of metal per pixel v, peak %.1f metal per pixel, own to this picture",
			newHeat(p, width, height, scale).peak))
	}
	return lines
}

// dotsLine returns the legend line of the heat map layer name of dots, counted as what.
func dotsLine(name string, what string, dots []Dot) string {
	if len(dots) == 0 {
		return name + ": no " + what
	}
	metal := 0.0
	for _, dot := range dots {
		metal += dot.Metal
	}
	return fmt.Sprintf("%s: %d %s, %.0f metal", name, len(dots), what, math.Round(metal))
}
