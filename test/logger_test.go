package test

import (
	"errors"
	"io"
	"log"
	"log/slog"
	"sync"
	"testing"

	"github.com/mikeschinkel/go-dt"
)

// setDiscardLogger sets a logger that writes nowhere and clears it when the
// test ends.
func setDiscardLogger(t *testing.T) (logger *slog.Logger) {
	t.Helper()
	logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	dt.SetLogger(logger)
	t.Cleanup(func() { dt.SetLogger(nil) })
	return logger
}

// TestLogger_Concurrent fails under -race if the logger is stored or read
// without synchronization.
func TestLogger_Concurrent(t *testing.T) {
	var wg sync.WaitGroup
	logger := setDiscardLogger(t)
	for range 50 {
		wg.Go(func() { dt.SetLogger(logger) })
		wg.Go(func() {
			if dt.Logger() != logger {
				t.Error("Logger() did not return the logger that was set")
			}
		})
		wg.Go(func() {
			if dt.EnsureLogger() != logger {
				t.Error("EnsureLogger() did not return the logger that was set")
			}
		})
	}
	wg.Wait()
}

// TestLogf_Concurrent reaches Logf through LogOnErr, and fails under -race if
// Logf reads the logger without synchronization.
func TestLogf_Concurrent(t *testing.T) {
	var wg sync.WaitGroup
	err := errors.New("test error")
	logger := setDiscardLogger(t)
	// Logf also writes to the standard log package.
	out := log.Writer()
	log.SetOutput(io.Discard)
	t.Cleanup(func() { log.SetOutput(out) })
	for range 50 {
		wg.Go(func() { dt.SetLogger(logger) })
		wg.Go(func() { dt.LogOnErr(err) })
	}
	wg.Wait()
}

func TestLogger_PanicsWhenNotSet(t *testing.T) {
	tests := []struct {
		name string
		call func() *slog.Logger
	}{
		{name: "Logger", call: dt.Logger},
		{name: "EnsureLogger", call: dt.EnsureLogger},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setDiscardLogger(t)
			dt.SetLogger(nil)
			defer func() {
				if recover() == nil {
					t.Errorf("%s() did not panic after SetLogger(nil)", tt.name)
				}
			}()
			tt.call()
		})
	}
}
