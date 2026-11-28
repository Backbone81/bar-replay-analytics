package aggregate

import (
	"slices"
	"strconv"
	"strings"

	"github.com/backbone81/bar-replay-analytics/internal/report"
	"github.com/backbone81/bar-replay-analytics/internal/tdf"
)

// SkipReason tells why a replay was not aggregated.
type SkipReason string

const (
	// SkipNoReport is a replay without a report next to it.
	SkipNoReport SkipReason = "noReport"

	// SkipInvalidReport is a replay whose report could not be read.
	SkipInvalidReport SkipReason = "invalidReport"

	// SkipOutdatedReport is a replay whose report is outdated: of an older format version, or prepared from an events
	// file older than the analytics widget's format version.
	SkipOutdatedReport SkipReason = "outdatedReport"

	// SkipNotDuel is a game which is no 1v1: other than two teams of one player each, controlled by one player or AI.
	SkipNotDuel SkipReason = "notDuel"

	// SkipAI is a game an AI played in.
	SkipAI SkipReason = "ai"

	// SkipGameOptions is a game with a game option which changes the economy away from its default, see
	// gameOptionDefaults.
	SkipGameOptions SkipReason = "gameOptions"

	// SkipIncomeMultiplier is a game in which a player had an income multiplier other than 1, a bonus set in the lobby.
	SkipIncomeMultiplier SkipReason = "incomeMultiplier"

	// SkipNoWinner is a game nobody won, e.g. one left before it ended.
	SkipNoWinner SkipReason = "noWinner"

	// SkipUnknownFaction is a game whose winner's faction is unknown: still "Random", as the events file did not tell
	// the start unit.
	SkipUnknownFaction SkipReason = "unknownFaction"
)

// gameOptionDefaults provides the game options which change the economy or the start, with their defaults in BAR's
// modoptions.lua, normalized (normalizeOptionValue). Every option named multiplier_* (resource income, build power,
// weapon damage and the like) also counts, with a default of 1. A setup script without an option has its default.
//
// Options which do not change the economy, such as pausing, draft mode or user widgets, do not count.
var gameOptionDefaults = map[string]string{
	"quick_start":                  "default",
	"enable_quickstart_overrides":  "0",
	"commanderbuildersenabled":     "disabled",
	"assistdronesenabled":          "disabled",
	"evocom":                       "0",
	"factory_costs":                "0",
	"experimentalextraunits":       "0",
	"startmetal":                   "1000",
	"startenergy":                  "1000",
	"startmetalstorage":            "1000",
	"startenergystorage":           "1000",
	"bonusstartresourcemultiplier": "0",
	"wreck_metal_ratio":            "0.6",
	"map_tidal":                    "unchanged",
}

// multiplierOptionPrefix starts the names of the game options which multiply a game rule, see gameOptionDefaults.
const multiplierOptionPrefix = "multiplier_"

// skipReason returns why the game of r is not aggregated, or "" if it is.
func skipReason(r *report.Report) SkipReason {
	switch {
	case !isDuel(r):
		return SkipNotDuel
	case slices.ContainsFunc(r.Players, isAI):
		return SkipAI
	case len(NonDefaultGameOptions(r.Metadata.ModOptions)) > 0:
		return SkipGameOptions
	case slices.ContainsFunc(r.Players, hasIncomeMultiplier):
		return SkipIncomeMultiplier
	}
	winner := winningPlayer(r)
	switch {
	case winner == nil:
		return SkipNoWinner
	case winner.Faction == "" || strings.EqualFold(winner.Faction, "Random"):
		return SkipUnknownFaction
	}
	return ""
}

// isDuel returns whether the game of r is a 1v1: two teams of one player each, controlled by one player or AI.
func isDuel(r *report.Report) bool {
	if len(r.Teams) != 2 || len(r.Players) != 2 {
		return false
	}
	for _, team := range r.Teams {
		if len(team.PlayerIDs) != 1 {
			return false
		}
	}
	for _, player := range r.Players {
		if len(player.Controllers) > 0 {
			return false
		}
	}
	return true
}

// isAI returns whether an AI controls player.
func isAI(player report.Player) bool {
	return player.AI != nil
}

// hasIncomeMultiplier returns whether player has an income multiplier other than 1.
func hasIncomeMultiplier(player report.Player) bool {
	return player.IncomeMultiplier != 1
}

// winningPlayer returns the player of the winning team of the duel of r, or nil if nobody won.
func winningPlayer(r *report.Report) *report.Player {
	for _, team := range r.Teams {
		if team.Won && len(team.PlayerIDs) == 1 && team.PlayerIDs[0] < len(r.Players) {
			return &r.Players[team.PlayerIDs[0]]
		}
	}
	return nil
}

// NonDefaultGameOptions returns the names of the game options of modOptions (Metadata.ModOptions of a report) which
// change the economy and are set away from their default, see gameOptionDefaults, sorted.
func NonDefaultGameOptions(modOptions tdf.Section) []string {
	var result []string
	for name, value := range modOptions.Values() {
		defaultValue, ok := gameOptionDefaults[name]
		if !ok && strings.HasPrefix(name, multiplierOptionPrefix) {
			defaultValue, ok = "1", true
		}
		if ok && normalizeOptionValue(value.String()) != defaultValue {
			result = append(result, name)
		}
	}
	slices.Sort(result)
	return result
}

// normalizeOptionValue returns the value of a game option in one spelling for each meaning: the lobby writes a
// boolean as 0 or 1, a hand-written setup script may say false or true; numbers in their shortest form, so that
// "1.0" is "1"; text in lower case.
func normalizeOptionValue(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	switch value {
	case "false":
		return "0"
	case "true":
		return "1"
	}
	if number, err := strconv.ParseFloat(value, 64); err == nil {
		return strconv.FormatFloat(number, 'g', -1, 64)
	}
	return value
}
