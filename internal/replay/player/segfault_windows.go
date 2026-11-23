package player

// exitedBySegfault returns false: Windows has no signals, a crash ends the process with an exit code. How the engines
// before rmlUiShutdownFixEngineVersion end there on exit is not known, so no crash is accepted on Windows.
func exitedBySegfault(_ error) bool {
	return false
}
