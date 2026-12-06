package smf

import (
	"archive/zip"
	"errors"
	"fmt"
	"image"
	"io"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/bodgit/sevenzip"
)

// maxSMFSize is the largest .smf entry read, 1 GiB: a 64×64 map with its tiles is well below it.
const maxSMFSize = 1024 * 1024 * 1024

// Info describes the .smf file a minimap was read from.
type Info struct {
	// Entry is the name of the .smf entry in the archive.
	Entry string

	// MapX and MapY are the map's size in heightmap squares (mapx, mapy of the SMF header): 8 elmos each.
	MapX, MapY int
}

// ReadMinimap reads the minimap of the map archive archivePath (.sd7 or .sdz, case ignored): the first level of the
// DXT1 minimap of its only .smf entry, decoded into a 1024×1024 image. Entries are read one at a time, and only the
// .smf entry is opened. Returns an error if the archive has no or several regular .smf entries, or if the entry is
// larger than maxSMFSize or not a valid SMF file (see ReadSMF).
func ReadMinimap(archivePath string) (*image.RGBA, Info, error) {
	search := minimapSearch{archivePath: archivePath}
	switch strings.ToLower(filepath.Ext(archivePath)) {
	case ".sd7":
		reader, err := sevenzip.OpenReader(archivePath)
		if err != nil {
			return nil, Info{}, err
		}
		defer reader.Close() //nolint:errcheck // Only read from.
		for _, file := range reader.File {
			if err := search.readSevenZipFile(file); err != nil {
				return nil, Info{}, err
			}
		}
	case ".sdz":
		reader, err := zip.OpenReader(archivePath)
		if err != nil {
			return nil, Info{}, err
		}
		defer reader.Close() //nolint:errcheck // Only read from.
		for _, file := range reader.File {
			if err := search.readZipFile(file); err != nil {
				return nil, Info{}, err
			}
		}
	default:
		return nil, Info{}, fmt.Errorf("%s: not a map archive (.sd7, .sdz)", archivePath)
	}
	if search.minimap == nil {
		return nil, Info{}, fmt.Errorf("%s: no .smf file", archivePath)
	}
	return search.minimap, search.info, nil
}

// minimapSearch looks for the .smf entry of a map archive and reads its minimap.
type minimapSearch struct {
	// archivePath is the path of the map archive, for errors.
	archivePath string

	// minimap and info are those of the .smf entry read, nil and empty until one is.
	minimap *image.RGBA
	info    Info
}

// readSevenZipFile reads the minimap of file if it is a .smf entry, and does nothing otherwise.
func (s *minimapSearch) readSevenZipFile(file *sevenzip.File) (err error) {
	if !isSMFEntry(file.Name, file.Mode()) {
		return nil
	}
	if err := s.checkEntry(file.Name, file.UncompressedSize); err != nil {
		return err
	}
	reader, err := file.Open()
	if err != nil {
		return fmt.Errorf("%s: %s: %w", s.archivePath, file.Name, err)
	}
	defer func() {
		err = errors.Join(err, reader.Close())
	}()
	return s.read(file.Name, reader, file.UncompressedSize)
}

// readZipFile reads the minimap of file if it is a .smf entry, and does nothing otherwise.
func (s *minimapSearch) readZipFile(file *zip.File) (err error) {
	if !isSMFEntry(file.Name, file.Mode()) {
		return nil
	}
	if err := s.checkEntry(file.Name, file.UncompressedSize64); err != nil {
		return err
	}
	reader, err := file.Open()
	if err != nil {
		return fmt.Errorf("%s: %s: %w", s.archivePath, file.Name, err)
	}
	defer func() {
		err = errors.Join(err, reader.Close())
	}()
	return s.read(file.Name, reader, file.UncompressedSize64)
}

// isSMFEntry returns true if the archive entry name with mode is a regular file ending in .smf, case ignored.
func isSMFEntry(name string, mode fs.FileMode) bool {
	return mode.IsRegular() && strings.HasSuffix(strings.ToLower(name), ".smf")
}

// checkEntry returns an error if a .smf entry was read already, or if the .smf entry name of size bytes is larger than
// maxSMFSize.
func (s *minimapSearch) checkEntry(name string, size uint64) error {
	if s.minimap != nil {
		return fmt.Errorf("%s: several .smf files (%s, %s), want 1", s.archivePath, s.info.Entry, name)
	}
	if size > maxSMFSize {
		return fmt.Errorf("%s: %s: %d bytes, want at most %d", s.archivePath, name, size, maxSMFSize)
	}
	return nil
}

// read reads the minimap of the .smf entry name from reader, of size bytes.
func (s *minimapSearch) read(name string, reader io.Reader, size uint64) error {
	minimap, info, err := ReadSMF(reader, int64(size)) //nolint:gosec // At most maxSMFSize, see checkEntry.
	if err != nil {
		return fmt.Errorf("%s: %s: %w", s.archivePath, name, err)
	}
	info.Entry = name
	s.minimap, s.info = minimap, info
	return nil
}
