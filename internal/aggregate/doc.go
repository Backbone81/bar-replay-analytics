// Package aggregate turns the reports (package report) of many games into statistics of strong players, for a coach
// to compare a player's game with: per map and faction, the economy per interval as percentiles, the opening build
// orders of each builder as prefix trees and when units were first finished (milestones).
//
// An Aggregator takes one report after the other (Aggregator.Add) and keeps only what the statistics need, so that
// thousands of reports fit in memory; Aggregator.Aggregate computes the statistics.
//
// Which games count, and how:
//   - Only 1v1 games of two humans with a winner, in standard game settings (see gameOptionDefaults), and of those
//     only the winner: the strong one of the two, even if the lower rated player won.
//   - Games are grouped by the exact map name and the winner's faction, nothing else: every further split thins the
//     data. A faction still "Random" is skipped.
//   - Each player weighs the same: a player's games in a group share a weight of 1, so a player with 50 games counts
//     as much as one with a single game, and the spread of each player's games is kept. Pick rates are shares of the
//     players.
//
// Names follow the report (see package report): a player is the engine's team, a team the engine's allyteam.
package aggregate
