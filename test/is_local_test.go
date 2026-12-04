package test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/mikeschinkel/go-dt"
)

// isLocalCase is one input to every type's IsLocal, written with '/' and
// converted to the OS separator so the same table holds on every platform.
type isLocalCase struct {
	name string
	path string
	want bool
}

func isLocalCases(t *testing.T) []isLocalCase {
	t.Helper()
	abs, err := filepath.Abs("x")
	if err != nil {
		t.Fatalf("filepath.Abs: %v", err)
	}
	cases := []isLocalCase{
		{name: "empty", path: "", want: false},
		{name: "dot", path: ".", want: true},
		{name: "single segment", path: "a", want: true},
		{name: "two segments", path: "a/b", want: true},
		{name: "dotdot", path: "..", want: false},
		{name: "dotdot prefix", path: "../a", want: false},
		{name: "dotdot after clean", path: "a/../..", want: false},
		{name: "dot then dotdot", path: "./../x", want: false},
		{name: "dotdot inside", path: "a/../b", want: true},
		{name: "dotdot-like name", path: "..foo", want: true},
		{name: "absolute", path: filepath.ToSlash(abs), want: false},
	}
	if runtime.GOOS == "windows" {
		cases = append(cases,
			isLocalCase{name: "reserved device name", path: "NUL", want: false},
			isLocalCase{name: "drive-relative", path: "C:x", want: false},
		)
	}
	for i := range cases {
		cases[i].path = filepath.FromSlash(cases[i].path)
	}
	return cases
}

func TestIsLocal(t *testing.T) {
	types := []struct {
		name    string
		isLocal func(string) bool
	}{
		{"PathSegment", func(s string) bool { return dt.PathSegment(s).IsLocal() }},
		{"PathSegments", func(s string) bool { return dt.PathSegments(s).IsLocal() }},
		{"RelPath", func(s string) bool { return dt.RelPath(s).IsLocal() }},
		{"RelFilepath", func(s string) bool { return dt.RelFilepath(s).IsLocal() }},
		{"EntryPath", func(s string) bool { return dt.EntryPath(s).IsLocal() }},
		{"DirPath", func(s string) bool { return dt.DirPath(s).IsLocal() }},
		{"Filepath", func(s string) bool { return dt.Filepath(s).IsLocal() }},
	}
	for _, typ := range types {
		for _, tc := range isLocalCases(t) {
			t.Run(typ.name+"/"+tc.name, func(t *testing.T) {
				if got := typ.isLocal(tc.path); got != tc.want {
					t.Errorf("%s(%q).IsLocal() = %v, want %v", typ.name, tc.path, got, tc.want)
				}
			})
		}
	}
}

func TestPathSegments_Base(t *testing.T) {
	tests := []struct {
		name string
		pss  string
		want dt.PathSegment
	}{
		{name: "multiple segments", pss: "a/b/c.go", want: "c.go"},
		{name: "trailing separator", pss: "a/b/", want: "b"},
		{name: "single segment", pss: "a", want: "a"},
		{name: "empty", pss: "", want: "."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pss := dt.PathSegments(filepath.FromSlash(tt.pss))
			if got := pss.Base(); got != tt.want {
				t.Errorf("PathSegments(%q).Base() = %q, want %q", pss, got, tt.want)
			}
		})
	}
}

func TestPathSegments_CanWrite(t *testing.T) {
	dir := t.TempDir()

	t.Run("relative path in writable working directory", func(t *testing.T) {
		t.Chdir(dir)
		canWrite, err := dt.PathSegments("new-file.txt").CanWrite()
		if err != nil {
			t.Fatalf("CanWrite() error = %v", err)
		}
		if !canWrite {
			t.Errorf("CanWrite() = false, want true")
		}
	})

	t.Run("existing writable directory", func(t *testing.T) {
		sub := filepath.Join(dir, "sub")
		if err := os.Mkdir(sub, 0o755); err != nil {
			t.Fatalf("Mkdir: %v", err)
		}
		canWrite, err := dt.PathSegments(sub).CanWrite()
		if err != nil {
			t.Fatalf("CanWrite() error = %v", err)
		}
		if !canWrite {
			t.Errorf("CanWrite() = false, want true")
		}
	})
}
