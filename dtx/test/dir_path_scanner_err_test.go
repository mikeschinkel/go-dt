package test

import (
	"bytes"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-dt/dtx"
)

// recordingWriter satisfies the scanner's Writer and records what it is given.
type recordingWriter struct {
	printed []string
	errors  []string
}

func (w *recordingWriter) Printf(format string, args ...any) {
	w.printed = append(w.printed, fmt.Sprintf(format, args...))
}

func (w *recordingWriter) Errorf(format string, args ...any) {
	w.errors = append(w.errors, fmt.Sprintf(format, args...))
}

// newUnreadableTree builds a tree with two readable directories holding one
// file each and, when unreadable is true, a third directory the walk cannot
// read. It returns the root and the unreadable directory's name.
func newUnreadableTree(t *testing.T, unreadable bool) (root dt.DirPath, locked string) {
	t.Helper()
	dir := t.TempDir()
	for _, sub := range []string{"a", "b"} {
		err := os.MkdirAll(filepath.Join(dir, sub), 0o755)
		if err != nil {
			t.Fatalf("MkdirAll() failed: %v", err)
		}
		err = os.WriteFile(filepath.Join(dir, sub, "file.txt"), []byte(sub), 0o644)
		if err != nil {
			t.Fatalf("WriteFile() failed: %v", err)
		}
	}
	if !unreadable {
		goto end
	}
	locked = "locked"
	{
		path := filepath.Join(dir, locked)
		err := os.Mkdir(path, 0o755)
		if err != nil {
			t.Fatalf("Mkdir() failed: %v", err)
		}
		err = os.WriteFile(filepath.Join(path, "hidden.txt"), []byte("x"), 0o644)
		if err != nil {
			t.Fatalf("WriteFile() failed: %v", err)
		}
		err = os.Chmod(path, 0o000)
		if err != nil {
			t.Fatalf("Chmod() failed: %v", err)
		}
		// Restore access so t.TempDir can remove the tree.
		t.Cleanup(func() { _ = os.Chmod(path, 0o755) })
	}
end:
	return dt.DirPath(dir), locked
}

// skipUnlessUnreadableWorks skips where mode 000 does not stop a directory
// from being read: on Windows, and when running as root.
func skipUnlessUnreadableWorks(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("mode 000 does not make a directory unreadable on Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root can read a directory with mode 000")
	}
}

func TestDirPathScannerContinueOnErrTrue(t *testing.T) {
	skipUnlessUnreadableWorks(t)
	root, locked := newUnreadableTree(t, true)
	w := &recordingWriter{}
	var logBuf bytes.Buffer
	scanner := dtx.NewDirPathScanner(root, dtx.DirPathScannerArgs{
		ContinueOnErr: true,
		Writer:        w,
		Logger:        slog.New(slog.NewTextHandler(&logBuf, nil)),
	})

	entries, err := scanner.Scan()

	if err == nil {
		t.Errorf("Scan() error = nil, want the walk error for %q", locked)
	} else if !strings.Contains(err.Error(), locked) {
		t.Errorf("Scan() error = %v, want it to name %q", err, locked)
	}
	if len(entries) != 2 {
		t.Errorf("Scan() returned %d entries, want 2: %v", len(entries), entries)
	}
	if len(w.errors) != 1 {
		t.Fatalf("Writer got %d error lines, want 1: %v", len(w.errors), w.errors)
	}
	if !strings.Contains(w.errors[0], locked) {
		t.Errorf("Writer error line = %q, want it to name %q", w.errors[0], locked)
	}
	if !strings.Contains(logBuf.String(), locked) {
		t.Errorf("Logger output = %q, want it to name %q", logBuf.String(), locked)
	}
}

func TestDirPathScannerContinueOnErrFalse(t *testing.T) {
	skipUnlessUnreadableWorks(t)
	root, locked := newUnreadableTree(t, true)
	w := &recordingWriter{}
	scanner := dtx.NewDirPathScanner(root, dtx.DirPathScannerArgs{
		Writer: w,
	})

	_, err := scanner.Scan()

	if err == nil {
		t.Fatalf("Scan() error = nil, want the walk error for %q", locked)
	}
	if !strings.Contains(err.Error(), locked) {
		t.Errorf("Scan() error = %v, want it to name %q", err, locked)
	}
	if len(w.errors) != 0 {
		t.Errorf("Writer got error lines %v, want none", w.errors)
	}
}

func TestDirPathScannerNoWalkError(t *testing.T) {
	for _, continueOnErr := range []bool{false, true} {
		t.Run(fmt.Sprintf("ContinueOnErr=%v", continueOnErr), func(t *testing.T) {
			root, _ := newUnreadableTree(t, false)
			scanner := dtx.NewDirPathScanner(root, dtx.DirPathScannerArgs{
				ContinueOnErr: continueOnErr,
				Writer:        &recordingWriter{},
			})
			entries, err := scanner.Scan()
			if err != nil {
				t.Errorf("Scan() error = %v, want nil", err)
			}
			if len(entries) != 2 {
				t.Errorf("Scan() returned %d entries, want 2: %v", len(entries), entries)
			}
		})
	}
}
