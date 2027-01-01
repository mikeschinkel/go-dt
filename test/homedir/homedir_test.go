// Package homedir tests dt.EnsureUserHomeDir and dt.GetUserHomeDir. It is its
// own package, and so its own test binary, because EnsureUserHomeDir records
// the home directory for the whole process, and test/err_kv_test.go needs a
// process in which it never ran.
package homedir

import (
	"errors"
	"sync"
	"testing"

	"github.com/mikeschinkel/go-dt"
)

// setHome points the home directory at home on every OS: Go reads USERPROFILE
// on Windows and HOME elsewhere.
func setHome(t *testing.T, home string) {
	t.Helper()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
}

// TestUserHomeDir_Concurrent fails under -race if the home directory is stored
// or read without synchronization.
func TestUserHomeDir_Concurrent(t *testing.T) {
	var wg sync.WaitGroup
	home := t.TempDir()
	setHome(t, home)
	err := dt.EnsureUserHomeDir()
	if err != nil {
		t.Fatalf("EnsureUserHomeDir() error = %v", err)
	}
	for range 50 {
		wg.Go(func() {
			err := dt.EnsureUserHomeDir()
			if err != nil {
				t.Errorf("EnsureUserHomeDir() error = %v", err)
			}
		})
		wg.Go(func() {
			got := dt.GetUserHomeDir()
			if string(got) != home {
				t.Errorf("GetUserHomeDir() = %q, want %q", got, home)
			}
		})
	}
	wg.Wait()
}

func TestEnsureUserHomeDir_LooksUpOnEveryCall(t *testing.T) {
	for _, home := range []string{t.TempDir(), t.TempDir()} {
		setHome(t, home)
		err := dt.EnsureUserHomeDir()
		if err != nil {
			t.Fatalf("EnsureUserHomeDir() error = %v", err)
		}
		got := dt.GetUserHomeDir()
		if string(got) != home {
			t.Errorf("GetUserHomeDir() = %q, want %q", got, home)
		}
	}
}

func TestGetUserHomeDir_PanicsAfterFailedEnsure(t *testing.T) {
	setHome(t, t.TempDir())
	err := dt.EnsureUserHomeDir()
	if err != nil {
		t.Fatalf("EnsureUserHomeDir() error = %v", err)
	}
	setHome(t, "")
	err = dt.EnsureUserHomeDir()
	if !errors.Is(err, dt.ErrAccessingUserHomeDir) {
		t.Fatalf("EnsureUserHomeDir() error = %v, want %v", err, dt.ErrAccessingUserHomeDir)
	}
	defer func() {
		if recover() == nil {
			t.Error("GetUserHomeDir() did not panic after EnsureUserHomeDir() failed")
		}
	}()
	dt.GetUserHomeDir()
}
