package utils

import (
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
)

// WriteTemplate writes every file of fsys into the folder dir, keeping their paths in fsys and creating the folders
// they need. It never overwrites a file: it stops at the first one that exists and returns an error wrapping
// fs.ErrExist.
func WriteTemplate(log *slog.Logger, fsys fs.FS, dir string) error {
	return fs.WalkDir(fsys, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		filePath := filepath.Join(dir, filepath.FromSlash(name))
		if entry.IsDir() {
			return os.MkdirAll(filePath, 0o755) //nolint:gosec // The dir does not contain sensitive data
		}

		content, err := fs.ReadFile(fsys, name)
		if err != nil {
			return err
		}

		log.Info("Creating file", "path", filePath)
		if err := CreateFile(filePath, content, 0o644); err != nil {
			return err
		}
		return nil
	})
}
