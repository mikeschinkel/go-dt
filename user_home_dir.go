package dt

import (
	"sync/atomic"
)

var userHomeDir atomic.Pointer[DirPath]

// EnsureUserHomeDir looks up the user's home directory and records it for
// GetUserHomeDir, or returns an error if the lookup fails. It is safe for
// concurrent use.
func EnsureUserHomeDir() (err error) {
	var home DirPath
	home, err = UserHomeDir()
	// A failed lookup stores an empty path, so GetUserHomeDir panics rather than
	// returning a directory recorded by an earlier call.
	userHomeDir.Store(&home)
	return err
}

// GetUserHomeDir returns the home directory recorded by EnsureUserHomeDir, and
// panics if there is none. It is safe for concurrent use.
func GetUserHomeDir() DirPath {
	home := userHomeDir.Load()
	if home == nil || *home == "" {
		panic("Must call dt.EnsureUserHomeDir() before dt.GetUserHomeDir() can be called")
	}
	return *home
}
