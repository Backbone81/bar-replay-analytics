package utils

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// barTitle is the BAR launcher's title (BYAR-Chobby dist_cfg/config.json), the name of its write dir on Linux.
const barTitle = "Beyond All Reason"

// BarDataDir returns the first of BarDataDirCandidates that is a BAR data dir (see IsBarDataDir).
func BarDataDir() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	for _, candidate := range BarDataDirCandidates(runtime.GOOS, homeDir) {
		if IsBarDataDir(candidate) {
			return candidate, nil
		}
	}
	return "", errors.New("found no BAR data dir")
}

// IsBarDataDir reports whether dir holds the folder LauncherLogsDir, which the BAR launcher creates on every start.
func IsBarDataDir(dir string) bool {
	return DirExists(LauncherLogsDir(dir))
}

// BarDataDirCandidates returns the BAR launcher's write dirs on the operating system goos (a runtime.GOOS value), in
// the order BarDataDir checks them (spring-launcher src/write_path.js, flathub info.beyondallreason.bar run.sh, the
// run.sh of the AUR package beyondallreason):
//
//   - windows: %LOCALAPPDATA%\Programs\Beyond-All-Reason\data, the installer's default folder
//   - linux: ~/.var/app/info.beyondallreason.bar/data (Flatpak), then for the AppImage <documents dir>/Beyond All
//     Reason (see documentsDir) and $XDG_STATE_HOME/Beyond All Reason ($XDG_STATE_HOME defaults to ~/.local/state),
//     then for the AUR package (Arch Linux, CachyOS) $XDG_DATA_HOME/BeyondAllReason ($XDG_DATA_HOME
//     defaults to ~/.local/share)
//
// homeDir is the user's home folder. Other systems have none.
func BarDataDirCandidates(goos string, homeDir string) []string {
	switch goos {
	case "windows":
		localAppData := os.Getenv("LOCALAPPDATA")
		if localAppData == "" {
			return nil
		}
		return []string{filepath.Join(localAppData, "Programs", "Beyond-All-Reason", "data")}
	case "linux":
		stateHome := os.Getenv("XDG_STATE_HOME")
		if stateHome == "" {
			stateHome = filepath.Join(homeDir, ".local", "state")
		}
		dataHome := os.Getenv("XDG_DATA_HOME")
		if dataHome == "" {
			dataHome = filepath.Join(homeDir, ".local", "share")
		}
		return []string{
			filepath.Join(homeDir, ".var", "app", "info.beyondallreason.bar", "data"),
			filepath.Join(documentsDir(homeDir), barTitle),
			filepath.Join(stateHome, barTitle),
			filepath.Join(dataHome, "BeyondAllReason"),
		}
	default:
		return nil
	}
}

// documentsDir returns the user's documents folder: XDG_DOCUMENTS_DIR from $XDG_CONFIG_HOME/user-dirs.dirs
// ($XDG_CONFIG_HOME defaults to ~/.config), or ~/Documents.
func documentsDir(homeDir string) string {
	configHome := os.Getenv("XDG_CONFIG_HOME")
	if configHome == "" {
		configHome = filepath.Join(homeDir, ".config")
	}

	//nolint:gosec
	file, err := os.Open(filepath.Join(configHome, "user-dirs.dirs"))
	if err != nil {
		return filepath.Join(homeDir, "Documents")
	}
	defer file.Close() //nolint:errcheck

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		value, found := strings.CutPrefix(strings.TrimSpace(scanner.Text()), "XDG_DOCUMENTS_DIR=")
		if !found {
			continue
		}
		value = strings.Trim(value, `"`)
		if rest, found := strings.CutPrefix(value, "$HOME"); found {
			return filepath.Join(homeDir, rest)
		}
		return value
	}
	return filepath.Join(homeDir, "Documents")
}
