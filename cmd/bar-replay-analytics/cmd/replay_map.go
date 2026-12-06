package cmd

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/backbone81/bar-replay-analytics/internal/events"
	"github.com/backbone81/bar-replay-analytics/internal/mapimage"
	"github.com/backbone81/bar-replay-analytics/internal/report"
	"github.com/backbone81/bar-replay-analytics/internal/smf"
	"github.com/backbone81/bar-replay-analytics/internal/utils"
)

// The layers of replayMapCmd.
const (
	mapLayerGrid   = "grid"
	mapLayerSpawns = "spawns"
	mapLayerLosses = "losses"
	mapLayerKills  = "kills"
	mapLayerMexes  = "mexes"
	mapLayerGeos   = "geos"
)

// mapLayers provides every layer of replayMapCmd.
var mapLayers = []string{mapLayerGrid, mapLayerSpawns, mapLayerLosses, mapLayerKills, mapLayerMexes, mapLayerGeos}

// maxMarkLabelLength is the most characters of a --mark label.
const maxMarkLabelLength = 32

// cellNameRegex matches a name of a cell of the map grid, which a --mark label must not look like.
var cellNameRegex = regexp.MustCompile(`^[A-Z]+[0-9]+$`)

// The flags of replayMapCmd.
var (
	replayMapLayers []string
	replayMapPlayer string
	replayMapFrom   string
	replayMapTo     string
	replayMapMarks  []string
	replayMapOutput string
)

// replayMapCmd writes a picture of the map of a replay.
var replayMapCmd = &cobra.Command{
	Use:         "map <replay>",
	Annotations: map[string]string{needsBarDataDir: "true"}, //nolint:goconst
	Short:       "Write a picture of the map of a replay as PNG",
	Long: `Writes one PNG of the map of a replay into the current directory and prints its absolute path, then the
legend. The picture shows the minimap stretched to the map's shape, with the layers of --layers on it:

  grid     the report's map grid, with its column letters and row numbers in the margin
  spawns   the start positions of the report, a circle per player coloured by team and labelled with the name
  losses   where the units of --player died, red: a dot per unit sized by its metal
  kills    where the units --player killed died (where the victim died, not the killer), blue, like losses
  mexes    the metal extractor spots as BAR finds them, grey squares
  geos     the geothermal vents as BAR finds them, green diamonds

The kills and losses are those of the report (its Combat). The colours of both are scaled to the picture's own peak,
which the legend prints, so pictures don't compare by colour. --from and --to limit them to a window of the game, with
the rule of the report's intervals: a death exactly at --to counts, one exactly at --from does not (but at 0:00 does).
Mex and geo spots come from the events file; one written before they were recorded has none.

--mark x,z,label marks a point in elmos (x from left to right, z from top to bottom, as the report's positions) with a
cross and a boxed label of printable ASCII, at most 32 characters, which must not look like a cell name. Repeat for
several points.

Needs a current <replay name>_events.json from 'replay play' and the map archive in the data dir's maps/ folder, which
'replay play' downloads. A map which replaces its minimap in mapinfo.lua shows the minimap stored in the map file.

<replay> is a path to one .sdfz file; a relative path is relative to the demos/ folder of the BAR data directory.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		replayFilePath, err := resolveOneReplay(args[0])
		if err != nil {
			return err
		}
		options, err := newMapOptions(cmd)
		if err != nil {
			return err
		}

		replayReport, eventsFile, err := report.ReadReport(replayFilePath)
		if err != nil {
			return err
		}
		picture, err := newMapPicture(replayReport, eventsFile, options)
		if err != nil {
			return err
		}

		var data bytes.Buffer
		if err := png.Encode(&data, mapimage.Draw(picture)); err != nil {
			return err
		}
		outputFilePath := replayMapOutput
		if outputFilePath == "" {
			outputFilePath = mapOutputFileName(replayFilePath, options)
		}
		outputFilePath, err = filepath.Abs(outputFilePath)
		if err != nil {
			return err
		}
		if utils.FileExists(outputFilePath) {
			log.Info("Replacing existing file", "file-path", outputFilePath)
		}
		if err := utils.WriteFile(outputFilePath, data.Bytes(), 0o644); err != nil {
			return err
		}

		fmt.Println(outputFilePath)
		for _, line := range slices.Concat(picture.Title, mapimage.Legend(picture)) {
			fmt.Println(line)
		}
		return nil
	},
}

// mapOptions are the checked flags of replayMapCmd.
type mapOptions struct {
	// layers provides the layers, in the order given.
	layers []string

	// window is the window of the kills and losses; hasWindow is true if --from or --to is given.
	window    report.Window
	hasWindow bool

	// marks provides the marked points.
	marks []mapimage.Mark
}

// has returns true if layer is one of the layers.
func (o mapOptions) has(layer string) bool {
	return slices.Contains(o.layers, layer)
}

// resolveOneReplay returns the path of the replay path, which must stand for exactly one .sdfz file.
func resolveOneReplay(path string) (string, error) {
	replayFilePaths, err := utils.ResolveReplayPaths(barDataDir, []string{path})
	if err != nil {
		return "", err
	}
	if len(replayFilePaths) != 1 || !strings.EqualFold(filepath.Ext(replayFilePaths[0]), ".sdfz") {
		return "", fmt.Errorf("%s: got %d replays, want one .sdfz file", path, len(replayFilePaths))
	}
	return replayFilePaths[0], nil
}

// newMapOptions checks the flags of cmd, before anything is read: known layers, --player with losses or kills, a
// window only with them and with --from before --to, and valid marks.
func newMapOptions(cmd *cobra.Command) (mapOptions, error) {
	options := mapOptions{layers: replayMapLayers}
	for _, layer := range options.layers {
		if !slices.Contains(mapLayers, layer) {
			return mapOptions{}, fmt.Errorf("--layers: unknown layer %q, want some of %s", layer,
				strings.Join(mapLayers, ", "))
		}
	}
	hasDeaths := options.has(mapLayerLosses) || options.has(mapLayerKills)
	if hasDeaths && replayMapPlayer == "" {
		return mapOptions{}, errors.New("--player is needed for the losses and kills layers")
	}

	options.hasWindow = cmd.Flags().Changed("from") || cmd.Flags().Changed("to")
	if options.hasWindow {
		if !hasDeaths {
			return mapOptions{}, errors.New("--from and --to need the losses or kills layer")
		}
		var err error
		if options.window, err = parseMapWindow(replayMapFrom, replayMapTo); err != nil {
			return mapOptions{}, err
		}
	}

	for _, text := range replayMapMarks {
		mark, err := parseMark(text)
		if err != nil {
			return mapOptions{}, err
		}
		options.marks = append(options.marks, mark)
	}
	return options, nil
}

// parseMapWindow returns the window from --from to --to; an empty --to is the end of the game.
func parseMapWindow(fromText string, toText string) (report.Window, error) {
	var window report.Window
	var err error
	if window.From, err = report.ParseDuration(fromText); err != nil {
		return report.Window{}, fmt.Errorf("--from: %w", err)
	}
	if window.From < 0 {
		return report.Window{}, fmt.Errorf("--from %s: want no negative time", fromText)
	}
	if toText != "" {
		if window.To, err = report.ParseDuration(toText); err != nil {
			return report.Window{}, fmt.Errorf("--to: %w", err)
		}
		if window.From >= window.To {
			return report.Window{}, fmt.Errorf("--from %s: want it before --to %s", fromText, toText)
		}
	}
	return window, nil
}

// parseMark returns the mark of a --mark x,z,label.
func parseMark(text string) (mapimage.Mark, error) {
	parts := strings.SplitN(text, ",", 3) //nolint:mnd // x, z and the label, which may hold commas.
	if len(parts) != 3 {                  //nolint:mnd // See above.
		return mapimage.Mark{}, fmt.Errorf("--mark %q: want x,z,label", text)
	}
	x, errX := strconv.Atoi(strings.TrimSpace(parts[0]))
	z, errZ := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err := errors.Join(errX, errZ); err != nil {
		return mapimage.Mark{}, fmt.Errorf("--mark %q: x and z in whole elmos: %w", text, err)
	}
	label := parts[2]
	if len(label) == 0 || len(label) > maxMarkLabelLength || strings.ContainsFunc(label, isNotPrintableASCII) {
		return mapimage.Mark{}, fmt.Errorf("--mark %q: want a label of 1 to %d printable ASCII characters", text,
			maxMarkLabelLength)
	}
	if cellNameRegex.MatchString(label) {
		return mapimage.Mark{}, fmt.Errorf("--mark %q: the label looks like a cell of the grid", text)
	}
	return mapimage.Mark{X: x, Z: z, Label: label}, nil
}

// isNotPrintableASCII returns true if r is not printable ASCII.
func isNotPrintableASCII(r rune) bool {
	return r < ' ' || r > '~'
}

// newMapPicture returns the picture of the replay of replayReport and eventsFile with options: reads the minimap from
// the map archive in the data dir and checks the marks and --player against the report.
func newMapPicture(replayReport *report.Report, eventsFile *events.File, options mapOptions) (mapimage.Picture, error) {
	grid := replayReport.MapGrid
	for _, mark := range options.marks {
		if mark.X < 0 || mark.Z < 0 || mark.X >= grid.MapSize.X || mark.Z >= grid.MapSize.Z {
			return mapimage.Picture{}, fmt.Errorf("--mark %d,%d,%s: want a point inside the map of %d×%d elmos",
				mark.X, mark.Z, mark.Label, grid.MapSize.X, grid.MapSize.Z)
		}
	}
	playerID := -1
	if replayMapPlayer != "" {
		var err error
		if playerID, err = findMapPlayer(replayReport.Players, replayMapPlayer); err != nil {
			return mapimage.Picture{}, err
		}
	}
	minimap, err := readMapMinimap(replayReport.Metadata.Map, grid.MapSize)
	if err != nil {
		return mapimage.Picture{}, err
	}

	picture := mapimage.Picture{
		Minimap:  minimap,
		MapSizeX: grid.MapSize.X,
		MapSizeZ: grid.MapSize.Z,
		Title:    mapTitle(replayReport, playerID, options),
		Marks:    options.marks,
	}
	if options.has(mapLayerGrid) {
		picture.Grid = newMapGrid(grid)
	}
	if options.has(mapLayerSpawns) {
		picture.Spawns = mapSpawns(replayReport)
	}
	if options.has(mapLayerMexes) {
		picture.MetalSpots = mapPoints(eventsFile.Game.MetalSpots)
	}
	if options.has(mapLayerGeos) {
		picture.GeoSpots = mapPoints(eventsFile.Game.GeoSpots)
	}
	if options.has(mapLayerLosses) || options.has(mapLayerKills) {
		endFrame := int(time.Duration(replayReport.Metadata.Duration) * report.GameSpeed / time.Second)
		deaths := report.Deaths(eventsFile, replayReport.Players, playerID, options.window, endFrame)
		picture.Losses, picture.Kills = mapDots(deaths, options)
	}
	return picture, nil
}

// mapSpawns returns the start positions of the report, labelled with the player's name.
func mapSpawns(replayReport *report.Report) []mapimage.Spawn {
	spawns := make([]mapimage.Spawn, 0, len(replayReport.MapGrid.StartPositions))
	for _, start := range replayReport.MapGrid.StartPositions {
		player := replayReport.Players[start.PlayerID]
		spawns = append(spawns, mapimage.Spawn{X: start.X, Z: start.Z, Label: player.Name, Team: player.TeamID})
	}
	return spawns
}

// findMapPlayer returns the ID of the player of players named name, ignoring case. Fails unless exactly one is.
func findMapPlayer(players []report.Player, name string) (int, error) {
	var found []int
	names := make([]string, 0, len(players))
	for _, player := range players {
		names = append(names, strconv.Quote(player.Name))
		if strings.EqualFold(player.Name, name) {
			found = append(found, player.PlayerID)
		}
	}
	if len(found) != 1 {
		return 0, fmt.Errorf("--player %q: got %d players of that name, want 1 of %s", name, len(found),
			strings.Join(names, ", "))
	}
	return found[0], nil
}

// readMapMinimap reads the minimap of the map mapName of mapSize elmos from its archive in the data dir.
func readMapMinimap(mapName string, mapSize report.Size) (*image.RGBA, error) {
	archivePath, err := utils.MapArchivePath(barDataDir, mapName)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("map %q not found in %s: run 'replay play' first", mapName, utils.MapsDir(barDataDir))
	}
	if err != nil {
		return nil, err
	}
	minimap, info, err := smf.ReadMinimap(archivePath)
	if err != nil {
		return nil, err
	}
	log.Info("Read minimap", "archive", archivePath, "entry", info.Entry, "map-x", info.MapX, "map-y", info.MapY)
	if info.MapX*8 != mapSize.X || info.MapY*8 != mapSize.Z {
		return nil, fmt.Errorf("%s: %s: map of %d×%d elmos, the replay's is %d×%d", archivePath, info.Entry,
			info.MapX*8, info.MapY*8, mapSize.X, mapSize.Z)
	}
	return minimap, nil
}

// newMapGrid returns the grid of the picture from the report's map grid.
func newMapGrid(grid report.MapGrid) *mapimage.Grid {
	result := &mapimage.Grid{}
	for i := range grid.Columns + 1 {
		result.ColumnEdges = append(result.ColumnEdges, grid.ColumnEdge(i))
	}
	for i := range grid.Rows + 1 {
		result.RowEdges = append(result.RowEdges, grid.RowEdge(i))
	}
	for i := range grid.Columns {
		result.ColumnNames = append(result.ColumnNames, report.ColumnName(i))
	}
	return result
}

// mapPoints returns positions as points, an empty non-nil list for none.
func mapPoints(positions []events.Position) []mapimage.Point {
	points := make([]mapimage.Point, 0, len(positions))
	for _, position := range positions {
		points = append(points, mapimage.Point{X: position.X, Z: position.Z})
	}
	return points
}

// mapDots returns the losses and kills of deaths as dots, each nil unless its layer is in options.
func mapDots(deaths []report.Death, options mapOptions) ([]mapimage.Dot, []mapimage.Dot) {
	var losses, kills []mapimage.Dot
	if options.has(mapLayerLosses) {
		losses = []mapimage.Dot{}
	}
	if options.has(mapLayerKills) {
		kills = []mapimage.Dot{}
	}
	for _, death := range deaths {
		dot := mapimage.Dot{X: death.X, Z: death.Z, Metal: death.Metal}
		if death.IsKill && kills != nil {
			kills = append(kills, dot)
		} else if !death.IsKill && losses != nil {
			losses = append(losses, dot)
		}
	}
	return losses, kills
}

// mapTitle returns the title lines of the picture: the map, the replay's date, and the player, window and layers.
func mapTitle(replayReport *report.Report, playerID int, options mapOptions) []string {
	details := "layers: " + strings.Join(options.layers, ", ")
	if playerID >= 0 {
		details += ", player: " + replayReport.Players[playerID].Name
	}
	if options.has(mapLayerLosses) || options.has(mapLayerKills) {
		details += ", time: " + mapWindowText(replayReport, options)
	}
	return []string{
		fmt.Sprintf("%s, %s UTC", replayReport.Metadata.Map,
			replayReport.Metadata.StartTime.UTC().Format("2006-01-02 15:04")),
		details,
	}
}

// mapWindowText returns the window of options as start-end, like "15:00-16:00", or "whole game".
func mapWindowText(replayReport *report.Report, options mapOptions) string {
	if !options.hasWindow {
		return "whole game"
	}
	to := options.window.To
	if to == 0 {
		to = replayReport.Metadata.Duration
	}
	return report.Interval{Start: options.window.From, End: to}.String()
}

// mapOutputFileName returns the default name of the picture of the replay replayFilePath with options:
// <replay name>_map_<layers joined by ->[_<from>-<to>].png, times like 15m00, an open --to as "end".
func mapOutputFileName(replayFilePath string, options mapOptions) string {
	name := strings.TrimSuffix(filepath.Base(replayFilePath), filepath.Ext(replayFilePath)) + "_map_" +
		strings.Join(options.layers, "-")
	if options.hasWindow {
		to := "end"
		if options.window.To != 0 {
			to = fileNameTime(options.window.To)
		}
		name += "_" + fileNameTime(options.window.From) + "-" + to
	}
	return name + ".png"
}

// fileNameTime returns d as minutes and seconds for a file name, like 15m00.
func fileNameTime(d report.Duration) string {
	seconds := int(time.Duration(d).Round(time.Second) / time.Second)
	return fmt.Sprintf("%dm%02d", seconds/60, seconds%60) //nolint:mnd // Seconds per minute.
}

func init() {
	replayCmd.AddCommand(replayMapCmd)
	flags := replayMapCmd.Flags()
	flags.StringSliceVar(
		&replayMapLayers,
		"layers",
		[]string{mapLayerGrid},
		"The layers to draw, comma-separated, some of "+strings.Join(mapLayers, ", ")+". Replaces the default.",
	)
	flags.StringVar(
		&replayMapPlayer,
		"player",
		"",
		"The player whose losses and kills are drawn, by name, ignoring case. Needed for the losses and kills layers.",
	)
	flags.StringVar(&replayMapFrom, "from", "0:00", "The start of the window of losses and kills, like 15:00.")
	flags.StringVar(&replayMapTo, "to", "", "The end of the window of losses and kills, like 16:00. Default: the end.")
	flags.StringArrayVar(
		&replayMapMarks,
		"mark",
		nil,
		"Mark a point: x,z,label in elmos. Repeat for several points.",
	)
	flags.StringVar(
		&replayMapOutput,
		"output",
		"",
		"The file to write, relative to the current directory. Default: <replay name>_map_<layers>[_<from>-<to>].png.",
	)
}
