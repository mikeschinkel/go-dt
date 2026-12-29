package test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mikeschinkel/go-dt"
)

// TestParseWindowsPathSegment_AgreesWithWindows checks the default parser
// against the running Windows: it accepts a device name with an extension
// exactly when Windows creates a real file of that name.
func TestParseWindowsPathSegment_AgreesWithWindows(t *testing.T) {
	for _, name := range windowsDeviceNames {
		for _, ext := range []string{".txt", ".tar.gz", " .txt"} {
			input := name + ext
			t.Run(input, func(t *testing.T) {
				created := createsFile(t, input)
				_, err := dt.ParseWindowsPathSegment(input, nil)
				if accepted := err == nil; accepted != created {
					t.Errorf("ParseWindowsPathSegment(%q) accepted = %t, but Windows created a file = %t", input, accepted, created)
				}
			})
		}
	}
}

// createsFile reports whether writing to name in a new directory leaves a file
// of that name there. Writing to a device leaves none, or fails.
func createsFile(t *testing.T, name string) bool {
	t.Helper()
	dir := t.TempDir()
	err := os.WriteFile(filepath.Join(dir, name), nil, 0o600)
	if err != nil {
		t.Logf("writing %q: %v", name, err)
		return false
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("reading %s: %v", dir, err)
	}
	return len(entries) == 1 && entries[0].Name() == name
}
