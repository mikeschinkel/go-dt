package dt

import (
	"log/slog"
	"sync/atomic"
)

var logger atomic.Pointer[slog.Logger]

// Logger returns the logger set by SetLogger, and panics if there is none. It
// is safe for concurrent use.
func Logger() *slog.Logger {
	return EnsureLogger()
}

// SetLogger sets the logger this package uses; nil clears it. It is safe for
// concurrent use.
func SetLogger(l *slog.Logger) {
	logger.Store(l)
}

// EnsureLogger returns the logger set by SetLogger, and panics if there is
// none. It is safe for concurrent use.
func EnsureLogger() *slog.Logger {
	l := logger.Load()
	if l == nil {
		panic("Must call dt.SetLogger() with a *slog.Logger before reaching this check.")
	}
	return l
}
