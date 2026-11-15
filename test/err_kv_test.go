package test

import (
	"testing"

	"github.com/mikeschinkel/go-dt"
)

// These tests run in a binary that never calls dt.EnsureUserHomeDir(), so an
// ErrKV() that looks up the home directory (for example via ToTilde()) panics
// here. Building an error must never need the home directory.

func TestDirPathErrKVReturnsFullPath(t *testing.T) {
	want := dt.DirPath("/home/someone/projects/demo")
	err := dt.NewErr(dt.ErrDirNotExist, want.ErrKV())
	got, ok := dt.ErrValue[dt.DirPath](err, "dir_path")
	if !ok {
		t.Fatalf("ErrValue[dt.DirPath](err, %q) found no value; err=%v", "dir_path", err)
	}
	if got != want {
		t.Errorf("dir_path = %q, want %q", got, want)
	}
}

func TestFilepathErrKVReturnsFullPath(t *testing.T) {
	want := dt.Filepath("/home/someone/projects/demo/main.go")
	err := dt.NewErr(dt.ErrNotExist, want.ErrKV())
	got, ok := dt.ErrValue[dt.Filepath](err, "filepath")
	if !ok {
		t.Fatalf("ErrValue[dt.Filepath](err, %q) found no value; err=%v", "filepath", err)
	}
	if got != want {
		t.Errorf("filepath = %q, want %q", got, want)
	}
}

func TestEntryPathErrKVReturnsFullPath(t *testing.T) {
	want := dt.EntryPath("/home/someone/projects/demo/README.md")
	err := dt.NewErr(dt.ErrNotExist, want.ErrKV())
	got, ok := dt.ErrValue[dt.EntryPath](err, "path")
	if !ok {
		t.Fatalf("ErrValue[dt.EntryPath](err, %q) found no value; err=%v", "path", err)
	}
	if got != want {
		t.Errorf("path = %q, want %q", got, want)
	}
}
