package test

import (
	"testing"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-dt/dtx"
)

// FuzzIsZero tests IsZero with various types
func FuzzIsZero(f *testing.F) {
	seeds := []string{
		"",
		"non-empty",
		"0",
		"false",
		"nil",
	}

	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		// Should not panic
		defer func() {
			if r := recover(); r != nil {
				t.Errorf("IsZero panicked with input: %q, panic: %v", input, r)
			}
		}()

		// Test with string
		_ = dtx.IsZero(input)

		// Test with converted types
		_ = dtx.IsZero(dt.Filename(input))
		_ = dtx.IsZero(dt.DirPath(input))
	})
}
