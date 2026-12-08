package cmd

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/backbone81/bar-replay-analytics/internal/mapgen"
	"github.com/backbone81/bar-replay-analytics/internal/utils"
)

// The flags of mapgenCmd.
var (
	mapgenSize    string
	mapgenParams  mapgen.Params
	mapgenInstall bool
)

// mapgenCmd generates a random map. Hidden and experimental: flags and output may change without notice.
var mapgenCmd = &cobra.Command{
	Use:    "mapgen",
	Hidden: true,
	Short:  "Generate a random 1v1 map as a .sdz archive (experimental)",
	Long: `Generates a random symmetric 1v1 map from a seed and writes it as <name>.sdz into the current directory, or
into the data dir's maps/ folder with --install. Without --seed a random seed is taken; it is always logged. The map
name holds the generator version, the seed and a hash of the other parameters, and its description lists them all, so
the same command makes the same map again.

Never overwrites a file: stops with an error if the archive exists.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		p := mapgenParams
		var err error
		if p.Width, p.Height, err = mapgen.ParseSize(mapgenSize); err != nil {
			return err
		}
		if !cmd.Flags().Changed("seed") {
			var seed [8]byte
			_, _ = rand.Read(seed[:]) // Never fails, see crypto/rand.Read.
			p.Seed = binary.LittleEndian.Uint64(seed[:])
		}
		log.Info("Generating map", "seed", p.Seed)
		if err := p.Validate(); err != nil {
			return err
		}

		dir, err := mapgenDir()
		if err != nil {
			return err
		}
		filePath := filepath.Join(dir, p.Name()+".sdz")
		if _, err := os.Stat(filePath); err == nil {
			return fmt.Errorf("map %q exists already", filePath)
		}

		name, archive, err := mapgen.Generate(p)
		if err != nil {
			return err
		}
		if err := utils.CreateFile(filePath, archive, 0o644); err != nil {
			return err
		}
		log.Info("Created map", "name", name, "seed", p.Seed, "file-path", filePath)
		return nil
	},
}

// mapgenDir returns the folder the map goes into: the current folder, or with --install the maps/ folder of the BAR
// data dir, which it creates if it is missing.
func mapgenDir() (string, error) {
	if !mapgenInstall {
		return filepath.Abs(".")
	}
	dataDir := barDataDir
	if dataDir == "" {
		var err error
		if dataDir, err = utils.BarDataDir(); err != nil {
			return "", err
		}
	}
	dir := utils.MapsDir(dataDir)
	if !utils.DirExists(dir) {
		log.Info("Creating folder", "path", dir)
		if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // Map archives are not secret.
			return "", err
		}
	}
	return dir, nil
}

func init() {
	flags := mapgenCmd.Flags()
	flags.StringVar(&mapgenSize, "size", "10x10", "Map size in BAR map units, <width>x<height>, even, "+
		fmt.Sprintf("%d to %d", mapgen.MinSize, mapgen.MaxSize))
	flags.Float64Var(&mapgenParams.MinHeight, "min-height", -100, "Lowest terrain height in elmos; below 0 with water")
	flags.Float64Var(&mapgenParams.MaxHeight, "max-height", 300, "Highest terrain height in elmos")
	flags.Float64Var(&mapgenParams.Water, "water", 0.15, fmt.Sprintf("Share of the map under water, 0 to %g",
		mapgen.MaxWater))
	flags.Float64Var(&mapgenParams.Steepness, "steepness", 0.5, "Steepness of the terrain, 0 to 1")
	flags.StringVar(&mapgenParams.Symmetry, "symmetry", "point", "Symmetry: "+strings.Join(mapgen.Symmetries, ", "))
	flags.StringVar(&mapgenParams.Erosion, "erosion", "none", "Erosion: "+strings.Join(mapgen.Erosions, ", "))
	flags.Uint64Var(&mapgenParams.Seed, "seed", 0, "Seed of the map; random if not given")
	flags.BoolVar(&mapgenInstall, "install", false, "Write the map into the maps/ folder of the BAR data dir")
	rootCmd.AddCommand(mapgenCmd)
}
