package events

// GameOver is written by widget:GameOver: the game ends.
type GameOver struct {
	// WinningAllyTeams provides the IDs of the allyteams which have won. Is empty if the game was undecided, and nil
	// (absent) in games of BAR before test-28576, whose widget handler does not pass it on; the replay's trailer has it.
	WinningAllyTeams []int `json:"winningAllyTeams"`
}
