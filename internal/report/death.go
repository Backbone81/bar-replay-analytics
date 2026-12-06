package report

import (
	"time"

	"github.com/backbone81/bar-replay-analytics/internal/events"
)

// Death is a unit which died as a kill or a loss of a player (see Combat), with where it died.
type Death struct {
	// PlayerID is the ID of the player whose kill or loss it is.
	PlayerID int

	// IsKill is true for a unit of another team the player killed, false for one of the player's units which died.
	IsKill bool

	// Frame is the frame the unit died at.
	Frame int

	// Metal is the metal spent on the unit, not rounded (see DeadUnits.Metal).
	Metal float64

	// X and Z are the position the unit died at, in elmos. A kill is where the victim died.
	X, Z int
}

// Window is a span of the game. A death counts in it when it died after From and up to To, as in the intervals of the
// report: one at From only if From is 0, one after To only if To is at or after the end of the game.
type Window struct {
	// From is the start of the window.
	From Duration

	// To is the end of the window. Zero means the end of the game.
	To Duration
}

// Deaths returns the kills and losses of the player with playerID, as Combat counts them, which died inside window,
// oldest first. players are the report's Players, endFrame the frame the game ended at.
func Deaths(eventsFile *events.File, players []Player, playerID int, window Window, endFrame int) []Death {
	span := frameSpan{start: durationFrame(window.From), end: durationFrame(window.To)}
	isFirst := span.start <= 0
	isLast := window.To == 0 || span.end >= endFrame
	histories := newCombatHistories(eventsFile, players)
	deaths := []Death{}
	if playerID < 0 || playerID >= len(histories) {
		return deaths
	}
	for _, c := range histories[playerID] {
		if !span.holds(c.frame, isFirst, isLast) {
			continue
		}
		deaths = append(deaths, Death{PlayerID: playerID, IsKill: c.isKill, Frame: c.frame, Metal: c.metal, X: c.x, Z: c.z})
	}
	return deaths
}

// durationFrame returns the frame at the game time d, rounded to the nearest frame.
func durationFrame(d Duration) int {
	return int((time.Duration(d)*GameSpeed + time.Second/2) / time.Second)
}
