// Package smf reads and writes the map file formats of the engine (rts/Map/SMF/SMFFormat.h).
//
// The reader reads the minimap of a map from its map archive (.sd7 or .sdz) without unpacking it to disk and without
// running anything in it: the minimap stored in the archive's Spring map file (.smf). Map archives are untrusted
// input: every size and offset is checked against the entry. A map which replaces its minimap in mapinfo.lua
// (smf.minimapTex) shows the one stored in the .smf file instead.
//
// The writer (WriteSMF, WriteSMT, EncodeDXT1, EncodeDXT1Mips) writes the files of a generated map for package mapgen.
// It never reads archives.
package smf
