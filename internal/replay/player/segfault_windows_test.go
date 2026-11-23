package player_test

import (
	"errors"
)

// segfault fails: Windows has no signals. The tests of a segfault skip on Windows.
func segfault() error {
	return errors.New("no SIGSEGV on Windows")
}
