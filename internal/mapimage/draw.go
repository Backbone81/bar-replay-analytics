package mapimage

import (
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

// Layout of the picture, in pixels.
const (
	// mapAreaSize is the long side of the map area.
	mapAreaSize = 1024

	// marginLeft and marginTop hold the row numbers and column letters.
	marginLeft = 24
	marginTop  = 24

	// lineHeight is the height of a line of text in the title strip, titlePadding the space above and below it.
	lineHeight   = 13
	titlePadding = 4

	// glyphWidth and glyphAscent are those of basicfont.Face7x13.
	glyphWidth  = 7
	glyphAscent = 11
)

// Colours of the picture.
var (
	backgroundColor = color.RGBA{R: 0x18, G: 0x18, B: 0x18, A: 0xff}
	DarkColor       = color.RGBA{R: 0x20, G: 0x20, B: 0x20, A: 0xff}
	lightColor      = color.RGBA{R: 0xe0, G: 0xe0, B: 0xe0, A: 0xff}
	textColor       = color.RGBA{R: 0xf0, G: 0xf0, B: 0xf0, A: 0xff}
	lossColor       = color.RGBA{R: 0xe0, G: 0x30, B: 0x30, A: 0xff}
	killColor       = color.RGBA{R: 0x30, G: 0x70, B: 0xe0, A: 0xff}
	metalSpotColor  = color.RGBA{R: 0xc0, G: 0xc0, B: 0xc0, A: 0xff}
	geoSpotColor    = color.RGBA{R: 0x40, G: 0xd0, B: 0x40, A: 0xff}
	markColor       = color.RGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}

	// TeamColors colours the spawns by Team mod 8.
	TeamColors = []color.RGBA{
		{R: 0xff, G: 0xd7, A: 0xff},          // gold
		{G: 0xe5, B: 0xff, A: 0xff},          // cyan
		{R: 0xff, B: 0xff, A: 0xff},          // magenta
		{R: 0x7c, G: 0xfc, A: 0xff},          // lime
		{R: 0xff, G: 0x8c, A: 0xff},          // orange
		{R: 0xff, G: 0x69, B: 0xb4, A: 0xff}, // pink
		{R: 0x93, G: 0x70, B: 0xdb, A: 0xff}, // violet
		{R: 0x20, G: 0xb2, B: 0xaa, A: 0xff}, // teal
	}
)

// mapArea returns the width and height in pixels of the map area of p, its long side mapAreaSize, and the pixels per
// elmo.
func mapArea(p Picture) (int, int, float64) {
	scale := mapAreaSize / float64(max(p.MapSizeX, p.MapSizeZ, 1))
	return max(1, int(math.Round(float64(p.MapSizeX)*scale))), max(1, int(math.Round(float64(p.MapSizeZ)*scale))), scale
}

// canvas is the picture being drawn.
type canvas struct {
	img *image.RGBA

	// mapRect is the map area in img.
	mapRect image.Rectangle

	// scale is the pixels per elmo.
	scale float64
}

// Draw draws p: a title strip with p.Title and the Legend, a margin with the grid's column letters and row numbers,
// and the map area, its long side 1024 px, with the minimap and the layers of p.
func Draw(p Picture) *image.RGBA {
	width, height, scale := mapArea(p)
	lines := append(slices.Clone(p.Title), Legend(p)...)
	origin := image.Pt(marginLeft, len(lines)*lineHeight+2*titlePadding+marginTop)
	c := canvas{
		img:     image.NewRGBA(image.Rect(0, 0, marginLeft+width, origin.Y+height)),
		mapRect: image.Rectangle{Min: origin, Max: origin.Add(image.Pt(width, height))},
		scale:   scale,
	}
	xdraw.Draw(c.img, c.img.Bounds(), image.NewUniform(backgroundColor), image.Point{}, xdraw.Src)
	if p.Minimap != nil {
		xdraw.ApproxBiLinear.Scale(c.img, c.mapRect, p.Minimap, p.Minimap.Bounds(), xdraw.Src, nil)
	}
	c.drawHeat(newHeat(p, width, height, scale))
	if p.Grid != nil {
		c.drawGrid(*p.Grid)
	}
	for _, spot := range p.MetalSpots {
		c.drawSquare(c.pixel(spot.X, spot.Z), metalSpotColor)
	}
	for _, spot := range p.GeoSpots {
		c.drawDiamond(c.pixel(spot.X, spot.Z), geoSpotColor)
	}
	for _, spawn := range p.Spawns {
		center := c.pixel(spawn.X, spawn.Z)
		c.drawDisc(center, 7, DarkColor)
		c.drawDisc(center, 6, TeamColors[(spawn.Team%len(TeamColors)+len(TeamColors))%len(TeamColors)])
		c.drawText(center.Add(image.Pt(10, -lineHeight/2)), spawn.Label)
	}
	for _, mark := range p.Marks {
		center := c.pixel(mark.X, mark.Z)
		c.drawCross(center)
		c.drawBoxedText(center.Add(image.Pt(9, -lineHeight/2-1)), mark.Label)
	}
	for i, line := range lines {
		c.drawText(image.Pt(titlePadding, titlePadding+i*lineHeight), line)
	}
	return c.img
}

// pixel returns the pixel of the position x, z in elmos.
func (c canvas) pixel(x int, z int) image.Point {
	return c.mapRect.Min.Add(image.Pt(int(float64(x)*c.scale), int(float64(z)*c.scale)))
}

// drawHeat blends the heat maps over the map area: losses red, then kills blue, each with HeatOpacity.
func (c canvas) drawHeat(h heat) {
	width := c.mapRect.Dx()
	for i := range h.losses {
		x, y := c.mapRect.Min.X+i%width, c.mapRect.Min.Y+i/width
		pixel := c.img.RGBAAt(x, y)
		pixel = blend(pixel, lossColor, HeatOpacity(h.losses[i], h.peak))
		pixel = blend(pixel, killColor, HeatOpacity(h.kills[i], h.peak))
		c.img.SetRGBA(x, y, pixel)
	}
}

// blend returns over drawn on base with opacity alpha.
func blend(base color.RGBA, over color.RGBA, alpha float64) color.RGBA {
	return color.RGBA{
		R: blendChannel(base.R, over.R, alpha),
		G: blendChannel(base.G, over.G, alpha),
		B: blendChannel(base.B, over.B, alpha),
		A: 0xff,
	}
}

// blendChannel returns over drawn on base with opacity alpha.
func blendChannel(base uint8, over uint8, alpha float64) uint8 {
	return uint8(math.Round(float64(base)*(1-alpha) + float64(over)*alpha))
}

// drawGrid draws the grid lines, dark with a light line on each side, and the column letters and row numbers in the
// margin.
func (c canvas) drawGrid(grid Grid) {
	columns := make([]int, len(grid.ColumnEdges))
	for i, edge := range grid.ColumnEdges {
		columns[i] = min(c.pixel(edge, 0).X, c.mapRect.Max.X-1)
	}
	rows := make([]int, len(grid.RowEdges))
	for i, edge := range grid.RowEdges {
		rows[i] = min(c.pixel(0, edge).Y, c.mapRect.Max.Y-1)
	}
	for _, offset := range []int{-1, 1, 0} {
		lineColor := lightColor
		if offset == 0 {
			lineColor = DarkColor
		}
		for _, x := range columns {
			c.fill(image.Rect(x+offset, c.mapRect.Min.Y, x+offset+1, c.mapRect.Max.Y).Intersect(c.mapRect), lineColor)
		}
		for _, y := range rows {
			c.fill(image.Rect(c.mapRect.Min.X, y+offset, c.mapRect.Max.X, y+offset+1).Intersect(c.mapRect), lineColor)
		}
	}
	for i := 0; i+1 < len(columns) && i < len(grid.ColumnNames); i++ {
		name := grid.ColumnNames[i]
		x := (columns[i]+columns[i+1])/2 - len(name)*glyphWidth/2
		c.drawText(image.Pt(x, c.mapRect.Min.Y-marginTop/2-lineHeight/2), name)
	}
	for i := 0; i+1 < len(rows); i++ {
		name := strconv.Itoa(i + 1)
		c.drawText(image.Pt(marginLeft-3-len(name)*glyphWidth, (rows[i]+rows[i+1])/2-lineHeight/2), name)
	}
}

// fill fills r with col.
func (c canvas) fill(r image.Rectangle, col color.RGBA) {
	xdraw.Draw(c.img, r, image.NewUniform(col), image.Point{}, xdraw.Src)
}

// drawSquare draws a hollow square of 7 px around center.
func (c canvas) drawSquare(center image.Point, col color.RGBA) {
	for d := -3; d <= 3; d++ {
		for _, p := range []image.Point{{X: d, Y: -3}, {X: d, Y: 3}, {X: -3, Y: d}, {X: 3, Y: d}} {
			c.img.SetRGBA(center.X+p.X, center.Y+p.Y, col)
		}
	}
}

// drawDiamond draws a hollow diamond of 9 px around center.
func (c canvas) drawDiamond(center image.Point, col color.RGBA) {
	for d := -4; d <= 4; d++ {
		rest := 4 - abs(d)
		c.img.SetRGBA(center.X+d, center.Y+rest, col)
		c.img.SetRGBA(center.X+d, center.Y-rest, col)
	}
}

// drawDisc draws a filled disc of radius around center.
func (c canvas) drawDisc(center image.Point, radius int, col color.RGBA) {
	for y := -radius; y <= radius; y++ {
		for x := -radius; x <= radius; x++ {
			if x*x+y*y <= radius*radius {
				c.img.SetRGBA(center.X+x, center.Y+y, col)
			}
		}
	}
}

// drawCross draws a cross of 11 px around center, with a dark outline.
func (c canvas) drawCross(center image.Point) {
	c.fill(image.Rect(center.X-6, center.Y-1, center.X+7, center.Y+2), DarkColor)
	c.fill(image.Rect(center.X-1, center.Y-6, center.X+2, center.Y+7), DarkColor)
	c.fill(image.Rect(center.X-5, center.Y, center.X+6, center.Y+1), markColor)
	c.fill(image.Rect(center.X, center.Y-5, center.X+1, center.Y+6), markColor)
}

// drawBoxedText draws text in a dark box whose top left corner is at, kept inside the picture.
func (c canvas) drawBoxedText(at image.Point, text string) {
	at = c.clampText(at, text, 2)
	c.fill(image.Rect(at.X-2, at.Y-1, at.X+len(printable(text))*glyphWidth+2, at.Y+lineHeight+1), DarkColor)
	c.drawText(at, text)
}

// drawText draws text with a 1 px dark outline, its top left corner at at, kept inside the picture. Runes other than
// printable ASCII are drawn as "?".
func (c canvas) drawText(at image.Point, text string) {
	text = printable(text)
	at = c.clampText(at, text, 1)
	drawer := font.Drawer{Dst: c.img, Face: basicfont.Face7x13, Src: image.NewUniform(DarkColor)}
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if dx != 0 || dy != 0 {
				drawer.Dot = fixed.P(at.X+dx, at.Y+dy+glyphAscent)
				drawer.DrawString(text)
			}
		}
	}
	drawer.Src = image.NewUniform(textColor)
	drawer.Dot = fixed.P(at.X, at.Y+glyphAscent)
	drawer.DrawString(text)
}

// clampText returns at moved so that text drawn there, with border pixels around it, lies inside the picture.
func (c canvas) clampText(at image.Point, text string, border int) image.Point {
	bounds := c.img.Bounds()
	width := len(printable(text)) * glyphWidth
	at.X = max(border, min(at.X, bounds.Max.X-width-border))
	at.Y = max(border, min(at.Y, bounds.Max.Y-lineHeight-border))
	return at
}

// printable returns text with every rune other than printable ASCII replaced by "?".
func printable(text string) string {
	return strings.Map(func(r rune) rune {
		if r < ' ' || r > '~' {
			return '?'
		}
		return r
	}, text)
}

// abs returns the absolute value of i.
func abs(i int) int {
	return max(i, -i)
}
