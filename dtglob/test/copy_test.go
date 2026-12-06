package test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/mikeschinkel/go-dt"
	"github.com/mikeschinkel/go-dt/dtglob"
)

// copyToDirTests covers a rule whose To names a directory by its trailing
// separator: the matched file lands inside that directory under its own name.
type copyToDirTests []struct {
	name string
	to   dt.EntryPath
}

func TestGlobRules_CopyTo_DirDest_Windows(t *testing.T) {
	tests := copyToDirTests{
		{name: "backslash", to: `out\`},
		{name: "slash", to: "out/"},
	}
	if runtime.GOOS != "windows" {
		t.Skip("Skipping Windows-only tests.")
	}
	runCopyToDirTests(t, tests)
}

func TestGlobRules_CopyTo_DirDest_Nix(t *testing.T) {
	tests := copyToDirTests{
		{name: "slash", to: "out/"},
	}
	if runtime.GOOS == "windows" {
		t.Skip("Skipping non-Windows tests.")
	}
	runCopyToDirTests(t, tests)
}

func runCopyToDirTests(t *testing.T, tests copyToDirTests) {
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			baseDir := t.TempDir()
			installDir := t.TempDir()
			err := os.WriteFile(filepath.Join(baseDir, "a.txt"), []byte("a"), 0o644)
			if err != nil {
				t.Fatalf("WriteFile() error = %v", err)
			}
			rules := dtglob.GlobRules{
				BaseDir: dt.DirPath(baseDir),
				Rules:   []dtglob.GlobRule{{From: "a.txt", To: tt.to}},
			}
			err = rules.CopyTo(dt.DirPath(installDir), nil)
			if err != nil {
				t.Fatalf("CopyTo() error = %v", err)
			}
			want := filepath.Join(installDir, "out", "a.txt")
			_, err = os.Stat(want)
			if err != nil {
				t.Fatalf("CopyTo() did not copy to %s: %v", want, err)
			}
		})
	}
}
