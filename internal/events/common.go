package events

// GameSpeed is the number of game frames per second.
// See GAME_SPEED in rts/Sim/Misc/GlobalConstants.h.
const GameSpeed = 30

// Position is a position on the map in elmos.
type Position struct {
	// X is the position along x, from left to right on the minimap.
	X int `json:"x"`

	// Z is the position along z, from top to bottom on the minimap.
	Z int `json:"z"`
}
