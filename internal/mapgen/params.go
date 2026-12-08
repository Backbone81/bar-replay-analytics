package mapgen

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// Version is the generator version in the map name. Any change that alters the output for an existing seed raises it.
const Version = "v1"

// The limits of the parameters.
const (
	// MinSize and MaxSize are the smallest and largest map side in BAR map units (512 elmos).
	MinSize = 4
	MaxSize = 16

	// MaxWater is the largest share of the map under water.
	MaxWater = 0.8
)

// Symmetries provides the names of the symmetry modes.
var Symmetries = []string{"mirror-x", "mirror-y", "point"}

// Erosions provides the names of the erosion kinds.
var Erosions = []string{"none", "thermal"}

// Params are the inputs of a map. Sizes are in BAR map units, heights in elmos.
type Params struct {
	// Width and Height are the map size in map units, even, MinSize to MaxSize.
	Width, Height int

	// MinHeight and MaxHeight are the lowest and highest terrain height. Below 0 is water.
	MinHeight, MaxHeight float64

	// Water is the share of the map under water, 0 to MaxWater.
	Water float64

	// Steepness shapes the terrain, 0 to 1.
	Steepness float64

	// Symmetry is one of Symmetries, Erosion one of Erosions.
	Symmetry, Erosion string

	// Seed seeds every random draw.
	Seed uint64
}

// ParseSize returns the width and height of a size written as <width>x<height>, e.g. 10x12.
func ParseSize(size string) (int, int, error) {
	widthText, heightText, found := strings.Cut(size, "x")
	width, widthErr := strconv.Atoi(widthText)
	height, heightErr := strconv.Atoi(heightText)
	if !found || widthErr != nil || heightErr != nil {
		return 0, 0, fmt.Errorf("--size: %q, want <width>x<height> such as 10x12", size)
	}
	return width, height, nil
}

// Validate returns an error naming the flag of the first parameter that is out of range.
func (p Params) Validate() error {
	for _, side := range []int{p.Width, p.Height} {
		if side%2 != 0 || side < MinSize || side > MaxSize {
			return fmt.Errorf("--size: %dx%d, want even sides from %d to %d", p.Width, p.Height, MinSize, MaxSize)
		}
	}
	if err := p.validateHeights(); err != nil {
		return err
	}
	// The negated comparison also rejects NaN.
	if !(p.Steepness >= 0 && p.Steepness <= 1) {
		return fmt.Errorf("--steepness: %g, want 0 to 1", p.Steepness)
	}
	if !slices.Contains(Symmetries, p.Symmetry) {
		return fmt.Errorf("--symmetry: %q, want one of %s", p.Symmetry, strings.Join(Symmetries, ", "))
	}
	if !slices.Contains(Erosions, p.Erosion) {
		return fmt.Errorf("--erosion: %q, want one of %s", p.Erosion, strings.Join(Erosions, ", "))
	}
	return nil
}

// validateHeights checks water, min height and max height. The negated comparisons also reject NaN.
func (p Params) validateHeights() error {
	if !(p.Water >= 0 && p.Water <= MaxWater) {
		return fmt.Errorf("--water: %g, want 0 to %g", p.Water, MaxWater)
	}
	if p.Water > 0 && !(p.MinHeight < 0) {
		return fmt.Errorf("--min-height: %g, want below 0 for a map with water", p.MinHeight)
	}
	if p.Water == 0 && !(p.MinHeight >= 0) {
		return fmt.Errorf("--min-height: %g, want at least 0 for a map without water", p.MinHeight)
	}
	if math.IsInf(p.MinHeight, 0) {
		return fmt.Errorf("--min-height: %g, want a finite height", p.MinHeight)
	}
	if !(p.MaxHeight > 0 && p.MaxHeight > p.MinHeight) || math.IsInf(p.MaxHeight, 0) {
		return fmt.Errorf("--max-height: %g, want a finite height above 0 and above --min-height", p.MaxHeight)
	}
	return nil
}

// Name returns the map name, mapgen-<Version>-<seed>-<hash>: hash is the first 8 hex digits of the SHA-256 of the
// parameter lines of the description, which leave out the seed and the attempt.
func (p Params) Name() string {
	hash := sha256.Sum256([]byte(p.parameterLines()))
	return fmt.Sprintf("mapgen-%s-%d-%s", Version, p.Seed, hex.EncodeToString(hash[:4]))
}

// Description returns the map description: version, seed, the attempt that passed and every parameter, one key=value
// per line.
func (p Params) Description(attempt int) string {
	return fmt.Sprintf("version=%s\nseed=%d\nattempt=%d\n", Version, p.Seed, attempt) + p.parameterLines()
}

// parameterLines returns every parameter but the seed as key=value lines, the one place their text is defined.
func (p Params) parameterLines() string {
	var lines strings.Builder
	for _, line := range [][2]string{
		{"width", strconv.Itoa(p.Width)},
		{"height", strconv.Itoa(p.Height)},
		{"min-height", formatFloat(p.MinHeight)},
		{"max-height", formatFloat(p.MaxHeight)},
		{"water", formatFloat(p.Water)},
		{"steepness", formatFloat(p.Steepness)},
		{"symmetry", p.Symmetry},
		{"erosion", p.Erosion},
	} {
		lines.WriteString(line[0] + "=" + line[1] + "\n")
	}
	return lines.String()
}

// formatFloat returns v in the shortest form that reads back as v.
func formatFloat(v float64) string {
	return strconv.FormatFloat(v, 'g', -1, 64)
}
