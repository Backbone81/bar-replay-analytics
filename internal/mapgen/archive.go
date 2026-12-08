package mapgen

import (
	"archive/zip"
	"bytes"
	"time"
)

// Archive returns the .sdz map archive of the map name: mapinfo.lua, maps/<name>.smf and maps/<name>.smt, in that
// order, deflated, modified now.
func Archive(name string, mapinfo []byte, smfBytes []byte, smtBytes []byte) ([]byte, error) {
	now := time.Now()
	var data bytes.Buffer
	writer := zip.NewWriter(&data)
	for _, entry := range []struct {
		name    string
		content []byte
	}{
		{"mapinfo.lua", mapinfo},
		{"maps/" + name + ".smf", smfBytes},
		{"maps/" + name + ".smt", smtBytes},
	} {
		file, err := writer.CreateHeader(&zip.FileHeader{
			Name:   entry.name,
			Method: zip.Deflate, Modified: now,
		})
		if err != nil {
			return nil, err
		}
		if _, err := file.Write(entry.content); err != nil {
			return nil, err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return data.Bytes(), nil
}
