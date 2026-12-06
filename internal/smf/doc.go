// Package smf reads the minimap of a map from its map archive (.sd7 or .sdz) without unpacking it to disk and without
// running anything in it: the minimap stored in the archive's Spring map file (.smf), whose format the engine defines
// in rts/Map/SMF/SMFFormat.h. Map archives are untrusted input: every size and offset is checked against the entry.
//
// A map which replaces its minimap in mapinfo.lua (smf.minimapTex) shows the one stored in the .smf file instead.
package smf
