package events

// TeamResources is written by the widget in GameFrame: Spring.GetTeamResources of a team, read once at the first
// frame and then right after each statistics entry the engine adds for the team (every 15 s, see TeamStats), so it
// shows level and storage at the statistics' points. The storage still counts a unit that died until the engine
// deletes it, after its death animation.
type TeamResources struct {
	// TeamID is the team's ID.
	TeamID int `json:"teamID"` //nolint:tagliatelle // the engine's name

	// MetalCurrent is the metal in the team's storage.
	MetalCurrent float64 `json:"metalCurrent"`

	// MetalStorage is the team's metal storage capacity.
	MetalStorage float64 `json:"metalStorage"`

	// EnergyCurrent is the energy in the team's storage.
	EnergyCurrent float64 `json:"energyCurrent"`

	// EnergyStorage is the team's energy storage capacity.
	EnergyStorage float64 `json:"energyStorage"`
}
