package test

import (
	"runtime"
	"testing"

	"github.com/mikeschinkel/go-dt"
)

// osWant picks the expected value for the OS running the test, so each case
// states its Windows and Unix results literally.
func osWant[T ~string](nix, windows T) T {
	if runtime.GOOS == "windows" {
		return windows
	}
	return nix
}

func TestDirPathJoin(t *testing.T) {
	tests := []struct {
		name        string
		a           string
		b           string
		wantNix     dt.DirPath
		wantWindows dt.DirPath
	}{
		{
			name:        "join two paths",
			a:           "/usr/local",
			b:           "bin",
			wantNix:     "/usr/local/bin",
			wantWindows: `\usr\local\bin`,
		},
		{
			name:        "join with trailing slash",
			a:           "/etc/",
			b:           "config",
			wantNix:     "/etc/config",
			wantWindows: `\etc\config`,
		},
		{
			name:        "join relative paths",
			a:           "home",
			b:           "user",
			wantNix:     "home/user",
			wantWindows: `home\user`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := osWant(tt.wantNix, tt.wantWindows)
			got := dt.DirPathJoin(tt.a, tt.b)
			if got != want {
				t.Errorf("DirPathJoin() = %v, want %v", got, want)
			}
		})
	}
}

func TestFilepathJoin(t *testing.T) {
	tests := []struct {
		name        string
		a           string
		b           string
		wantNix     dt.Filepath
		wantWindows dt.Filepath
	}{
		{
			name:        "join dirpath and filename",
			a:           "/etc",
			b:           "config.json",
			wantNix:     "/etc/config.json",
			wantWindows: `\etc\config.json`,
		},
		{
			name:        "join relative paths",
			a:           "home/user",
			b:           "document.txt",
			wantNix:     "home/user/document.txt",
			wantWindows: `home\user\document.txt`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := osWant(tt.wantNix, tt.wantWindows)
			got := dt.FilepathJoin(tt.a, tt.b)
			if got != want {
				t.Errorf("FilepathJoin() = %v, want %v", got, want)
			}
		})
	}
}

func TestDirPathMethodJoin(t *testing.T) {
	tests := []struct {
		name        string
		got         dt.DirPath
		wantNix     dt.DirPath
		wantWindows dt.DirPath
	}{
		{
			name:        "join with string",
			got:         dt.DirPath("/usr/local").Join("bin"),
			wantNix:     "/usr/local/bin",
			wantWindows: `\usr\local\bin`,
		},
		{
			name:        "join with multiple elements",
			got:         dt.DirPath("/home").Join("user", "documents"),
			wantNix:     "/home/user/documents",
			wantWindows: `\home\user\documents`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := osWant(tt.wantNix, tt.wantWindows)
			if tt.got != want {
				t.Errorf("DirPath.Join() = %v, want %v", tt.got, want)
			}
		})
	}
}
