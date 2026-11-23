//go:build !windows

package player_test

import (
	"os"
	"syscall"
)

// segfault ends the fake by a SIGSEGV, like an engine that crashes. The Go runtime would turn a SIGSEGV sent to its
// own process into exit code 2, so the fake becomes a shell that sends itself one. It returns only if that fails.
func segfault() error {
	return syscall.Exec("/bin/sh", []string{"sh", "-c", "kill -SEGV $$"}, os.Environ())
}
