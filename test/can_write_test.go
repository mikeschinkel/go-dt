package test

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/mikeschinkel/go-dt"
)

func TestCanWrite(t *testing.T) {
	tests := []struct {
		name string
		// path builds the path to test inside dir, a fresh temp directory.
		path func(t *testing.T, dir string) string
		// skipAsRoot skips the case under effective UID 0, which writes
		// regardless of permission bits.
		skipAsRoot bool
		// skipOnWindows skips the case on Windows.
		skipOnWindows bool
		want          bool
		wantErr       error
	}{
		{
			name: "writable existing file",
			path: func(t *testing.T, dir string) string {
				return writeTestFile(t, dir, "writable.txt", 0o644)
			},
			want: true,
		},
		{
			name: "read-only existing file",
			path: func(t *testing.T, dir string) string {
				return writeTestFile(t, dir, "read-only.txt", 0o444)
			},
			skipAsRoot: true,
			want:       false,
		},
		{
			name: "missing file in writable directory",
			path: func(_ *testing.T, dir string) string {
				return filepath.Join(dir, "new-file.txt")
			},
			want: true,
		},
		{
			name: "missing file whose parent is missing",
			path: func(_ *testing.T, dir string) string {
				return filepath.Join(dir, "no-such-dir", "new-file.txt")
			},
			want:    false,
			wantErr: dt.ErrDirNotExist,
		},
		{
			name: "writable directory",
			path: func(_ *testing.T, dir string) string {
				return dir
			},
			want: true,
		},
		{
			name: "read-only directory",
			path: func(t *testing.T, dir string) string {
				sub := filepath.Join(dir, "read-only-dir")
				if err := os.Mkdir(sub, 0o555); err != nil {
					t.Fatalf("Mkdir: %v", err)
				}
				// Restore write permission so t.TempDir can remove it.
				t.Cleanup(func() { _ = os.Chmod(sub, 0o755) })
				return sub
			},
			// Windows' read-only attribute on a directory does not stop
			// creating files in it.
			skipOnWindows: true,
			skipAsRoot:    true,
			want:          false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.skipAsRoot && os.Geteuid() == 0 {
				t.Skip("root writes regardless of permission bits")
			}
			if tt.skipOnWindows && runtime.GOOS == "windows" {
				t.Skip("not applicable on Windows")
			}
			path := tt.path(t, t.TempDir())
			got, err := dt.CanWrite(dt.EntryPath(path))
			switch {
			case tt.wantErr == nil && err != nil:
				t.Fatalf("CanWrite(%q) error = %v, want nil", path, err)
			case tt.wantErr != nil && !errors.Is(err, tt.wantErr):
				t.Fatalf("CanWrite(%q) error = %v, want one matching %v", path, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("CanWrite(%q) = %v, want %v", path, got, tt.want)
			}
		})
	}
}

// writeTestFile creates name in dir with mode perm and returns its path.
func writeTestFile(t *testing.T, dir, name string, perm os.FileMode) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("content"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := os.Chmod(path, perm); err != nil {
		t.Fatalf("Chmod: %v", err)
	}
	return path
}
