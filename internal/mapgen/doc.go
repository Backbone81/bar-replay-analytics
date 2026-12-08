// Package mapgen generates a random, symmetric 1v1 map for BAR from a seed and parameters (Params), and returns it as
// a .sdz map archive (Generate): mapinfo.lua, an SMF and an SMT file written with package smf. Hidden and
// experimental, behind the mapgen command.
//
// Determinism: the same seed, parameters and Version give the same uncompressed archive entries on amd64 at the
// default GOAMD64 level. Every random draw comes from a generator seeded by the seed; no output depends on map
// iteration order or on parallel sums.
//
// Licence: no code from BAR or the Recoil engine may be copied or ported into this package (see the design,
// docs/designs/mapgen.md in the workspace). It imports only internal/smf, internal/utils and the standard library.
package mapgen
