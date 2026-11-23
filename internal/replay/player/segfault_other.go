//go:build !windows

package player

import (
	"errors"
	"os/exec"
	"syscall"
)

// exitedBySegfault returns whether err is the exit error of a process that a SIGSEGV ended. The engine's crash handler
// logs the stack trace and then lets the signal end the process.
func exitedBySegfault(err error) bool {
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		return false
	}
	status, ok := exitErr.Sys().(syscall.WaitStatus)
	return ok && status.Signaled() && status.Signal() == syscall.SIGSEGV
}
