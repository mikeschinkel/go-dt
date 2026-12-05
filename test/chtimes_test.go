package test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mikeschinkel/go-dt"
)

// TestChtimesMethods checks the Chtimes method on each receiver that has one.
// RelPath and RelFilepath resolve against the working directory, so the test
// changes into its temporary root first.
func TestChtimesMethods(t *testing.T) {
	root := dt.DirPath(t.TempDir())
	subDir := root.Join("sub")
	fp := subDir.JoinFilepath("file.txt")
	if err := subDir.MkdirAll(0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	if err := fp.WriteFile([]byte("x"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	t.Chdir(string(root))

	tests := []struct {
		name  string
		path  string
		touch func(atime, mtime time.Time) error
	}{
		{name: "DirPath", path: string(subDir), touch: subDir.Chtimes},
		{name: "Filepath", path: string(fp), touch: fp.Chtimes},
		{name: "EntryPath", path: string(fp), touch: dt.EntryPath(fp).Chtimes},
		{name: "RelPath", path: "sub", touch: dt.RelPath("sub").Chtimes},
		{name: "RelFilepath", path: filepath.Join("sub", "file.txt"), touch: dt.RelFilepath(filepath.Join("sub", "file.txt")).Chtimes},
	}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := time.Date(2020, 1, 2, 3, 4, i, 0, time.UTC)
			if err := tt.touch(want, want); err != nil {
				t.Fatalf("Chtimes() error = %v", err)
			}
			info, err := os.Stat(tt.path)
			if err != nil {
				t.Fatalf("os.Stat() error = %v", err)
			}
			if !info.ModTime().Equal(want) {
				t.Errorf("ModTime() = %v, want %v", info.ModTime(), want)
			}
		})
	}
}

// touchAll is generic code: P's constraint is a union, through which Go can't
// call the Chtimes method, so it calls the generic Chtimes and Stat functions.
func touchAll[P dt.DirPath | dt.Filepath](paths []P, tm time.Time) error {
	for _, p := range paths {
		if err := dt.Chtimes(p, tm, tm); err != nil {
			return err
		}
		info, err := dt.Stat(p)
		if err != nil {
			return err
		}
		if !info.ModTime().Equal(tm) {
			return os.ErrInvalid
		}
	}
	return nil
}

// TestGenericFunctionsFromGenericCode checks that the narrowed Chtimes and
// Stat functions still serve callers whose argument type is a type parameter.
func TestGenericFunctionsFromGenericCode(t *testing.T) {
	dir := dt.DirPath(t.TempDir())
	fp := dir.JoinFilepath("f.txt")
	if err := fp.WriteFile([]byte("x"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	tm := time.Date(2021, 5, 6, 7, 8, 9, 0, time.UTC)
	if err := touchAll([]dt.Filepath{fp}, tm); err != nil {
		t.Errorf("touchAll(Filepath) error = %v", err)
	}
	if err := touchAll([]dt.DirPath{dir}, tm); err != nil {
		t.Errorf("touchAll(DirPath) error = %v", err)
	}
}
