package test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/mikeschinkel/go-dt"
)

// TestEntryPathExpandDotDot checks that Expand resolves a path starting with
// ".." to the absolute form of the whole path, not of its parent directory.
func TestEntryPathExpandDotDot(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd() failed: %v", err)
	}
	abs := func(rel string) dt.EntryPath {
		return dt.EntryPath(filepath.Clean(filepath.Join(wd, rel)))
	}

	tests := []struct {
		name  string
		input string
		want  dt.EntryPath
	}{
		{name: "parent", input: "..", want: abs("..")},
		{name: "child of parent", input: "../foo", want: abs("../foo")},
		{name: "grandparent descendant", input: "../../a/b", want: abs("../../a/b")},
		{name: "name starting with dots", input: "..foo", want: abs("..foo")},
	}
	if runtime.GOOS == "windows" {
		tests = append(tests, struct {
			name  string
			input string
			want  dt.EntryPath
		}{name: "child of parent with backslash", input: `..\foo`, want: abs(`..\foo`)})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := dt.EntryPath(tt.input).Expand()
			if err != nil {
				t.Fatalf("Expand(%q) error = %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("Expand(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

// TestDirPathExpandDotDot checks that DirPath.Expand, which delegates to
// EntryPath.Expand, keeps the rest of a path starting with "..".
func TestDirPathExpandDotDot(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd() failed: %v", err)
	}
	want := dt.DirPath(filepath.Join(wd, "..", "foo"))
	got, err := dt.DirPath("../foo").Expand()
	if err != nil {
		t.Fatalf("Expand() error = %v", err)
	}
	if got != want {
		t.Errorf("Expand() = %q, want %q", got, want)
	}
}
