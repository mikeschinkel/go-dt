package test

import (
	"path/filepath"
	"testing"

	"github.com/mikeschinkel/go-dt"
)

// TestPathJoinMethods checks every filesystem and tilde join family on every
// receiver it is declared on: one element, several elements of one type, and
// mixed types through the numbered methods.
func TestPathJoinMethods(t *testing.T) {
	tests := []struct {
		name string
		got  string
		want string
	}{
		{name: "DirPath.Join one element", got: string(dt.DirPath("base").Join("a")), want: filepath.Join("base", "a")},
		{name: "DirPath.Join same type", got: string(dt.DirPath("base").Join(dt.PathSegment("a"), dt.PathSegment("b"), dt.PathSegment(".."), dt.PathSegment("c"))), want: filepath.Join("base", "a", "c")},
		{name: "DirPath.Join2 mixed types", got: string(dt.DirPath("base").Join2(dt.PathSegment("p"), dt.Filename("f.txt"))), want: filepath.Join("base", "p", "f.txt")},
		{name: "DirPath.Join3 mixed types", got: string(dt.DirPath("base").Join3(dt.PathSegment("p"), dt.Filename("f.txt"), "s")), want: filepath.Join("base", "p", "f.txt", "s")},
		{name: "DirPath.Join4 mixed types", got: string(dt.DirPath("base").Join4(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r")},
		{name: "DirPath.Join5 mixed types", got: string(dt.DirPath("base").Join5(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")), dt.RelPath("rp"))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r", "rp")},
		{name: "DirPath.JoinFilepath one element", got: string(dt.DirPath("base").JoinFilepath("a")), want: filepath.Join("base", "a")},
		{name: "DirPath.JoinFilepath same type", got: string(dt.DirPath("base").JoinFilepath(dt.PathSegment("a"), dt.PathSegment("b"), dt.PathSegment(".."), dt.PathSegment("c"))), want: filepath.Join("base", "a", "c")},
		{name: "DirPath.JoinFilepath2 mixed types", got: string(dt.DirPath("base").JoinFilepath2(dt.PathSegment("p"), dt.Filename("f.txt"))), want: filepath.Join("base", "p", "f.txt")},
		{name: "DirPath.JoinFilepath3 mixed types", got: string(dt.DirPath("base").JoinFilepath3(dt.PathSegment("p"), dt.Filename("f.txt"), "s")), want: filepath.Join("base", "p", "f.txt", "s")},
		{name: "DirPath.JoinFilepath4 mixed types", got: string(dt.DirPath("base").JoinFilepath4(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r")},
		{name: "DirPath.JoinFilepath5 mixed types", got: string(dt.DirPath("base").JoinFilepath5(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")), dt.RelPath("rp"))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r", "rp")},
		{name: "DirPath.JoinEntryPath one element", got: string(dt.DirPath("base").JoinEntryPath("a")), want: filepath.Join("base", "a")},
		{name: "DirPath.JoinEntryPath same type", got: string(dt.DirPath("base").JoinEntryPath(dt.PathSegment("a"), dt.PathSegment("b"), dt.PathSegment(".."), dt.PathSegment("c"))), want: filepath.Join("base", "a", "c")},
		{name: "DirPath.JoinEntryPath2 mixed types", got: string(dt.DirPath("base").JoinEntryPath2(dt.PathSegment("p"), dt.Filename("f.txt"))), want: filepath.Join("base", "p", "f.txt")},
		{name: "DirPath.JoinEntryPath3 mixed types", got: string(dt.DirPath("base").JoinEntryPath3(dt.PathSegment("p"), dt.Filename("f.txt"), "s")), want: filepath.Join("base", "p", "f.txt", "s")},
		{name: "DirPath.JoinEntryPath4 mixed types", got: string(dt.DirPath("base").JoinEntryPath4(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r")},
		{name: "DirPath.JoinEntryPath5 mixed types", got: string(dt.DirPath("base").JoinEntryPath5(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")), dt.RelPath("rp"))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r", "rp")},
		{name: "Filepath.Join one element", got: string(dt.Filepath("base").Join("a")), want: filepath.Join("base", "a")},
		{name: "Filepath.Join same type", got: string(dt.Filepath("base").Join(dt.PathSegment("a"), dt.PathSegment("b"), dt.PathSegment(".."), dt.PathSegment("c"))), want: filepath.Join("base", "a", "c")},
		{name: "Filepath.Join2 mixed types", got: string(dt.Filepath("base").Join2(dt.PathSegment("p"), dt.Filename("f.txt"))), want: filepath.Join("base", "p", "f.txt")},
		{name: "Filepath.Join3 mixed types", got: string(dt.Filepath("base").Join3(dt.PathSegment("p"), dt.Filename("f.txt"), "s")), want: filepath.Join("base", "p", "f.txt", "s")},
		{name: "Filepath.Join4 mixed types", got: string(dt.Filepath("base").Join4(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r")},
		{name: "Filepath.Join5 mixed types", got: string(dt.Filepath("base").Join5(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")), dt.RelPath("rp"))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r", "rp")},
		{name: "EntryPath.Join one element", got: string(dt.EntryPath("base").Join("a")), want: filepath.Join("base", "a")},
		{name: "EntryPath.Join same type", got: string(dt.EntryPath("base").Join(dt.PathSegment("a"), dt.PathSegment("b"), dt.PathSegment(".."), dt.PathSegment("c"))), want: filepath.Join("base", "a", "c")},
		{name: "EntryPath.Join2 mixed types", got: string(dt.EntryPath("base").Join2(dt.PathSegment("p"), dt.Filename("f.txt"))), want: filepath.Join("base", "p", "f.txt")},
		{name: "EntryPath.Join3 mixed types", got: string(dt.EntryPath("base").Join3(dt.PathSegment("p"), dt.Filename("f.txt"), "s")), want: filepath.Join("base", "p", "f.txt", "s")},
		{name: "EntryPath.Join4 mixed types", got: string(dt.EntryPath("base").Join4(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r")},
		{name: "EntryPath.Join5 mixed types", got: string(dt.EntryPath("base").Join5(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")), dt.RelPath("rp"))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r", "rp")},
		{name: "EntryPath.JoinDirPath one element", got: string(dt.EntryPath("base").JoinDirPath("a")), want: filepath.Join("base", "a")},
		{name: "EntryPath.JoinDirPath same type", got: string(dt.EntryPath("base").JoinDirPath(dt.PathSegment("a"), dt.PathSegment("b"), dt.PathSegment(".."), dt.PathSegment("c"))), want: filepath.Join("base", "a", "c")},
		{name: "EntryPath.JoinDirPath2 mixed types", got: string(dt.EntryPath("base").JoinDirPath2(dt.PathSegment("p"), dt.Filename("f.txt"))), want: filepath.Join("base", "p", "f.txt")},
		{name: "EntryPath.JoinDirPath3 mixed types", got: string(dt.EntryPath("base").JoinDirPath3(dt.PathSegment("p"), dt.Filename("f.txt"), "s")), want: filepath.Join("base", "p", "f.txt", "s")},
		{name: "EntryPath.JoinDirPath4 mixed types", got: string(dt.EntryPath("base").JoinDirPath4(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r")},
		{name: "EntryPath.JoinDirPath5 mixed types", got: string(dt.EntryPath("base").JoinDirPath5(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")), dt.RelPath("rp"))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r", "rp")},
		{name: "EntryPath.JoinFilepath one element", got: string(dt.EntryPath("base").JoinFilepath("a")), want: filepath.Join("base", "a")},
		{name: "EntryPath.JoinFilepath same type", got: string(dt.EntryPath("base").JoinFilepath(dt.PathSegment("a"), dt.PathSegment("b"), dt.PathSegment(".."), dt.PathSegment("c"))), want: filepath.Join("base", "a", "c")},
		{name: "EntryPath.JoinFilepath2 mixed types", got: string(dt.EntryPath("base").JoinFilepath2(dt.PathSegment("p"), dt.Filename("f.txt"))), want: filepath.Join("base", "p", "f.txt")},
		{name: "EntryPath.JoinFilepath3 mixed types", got: string(dt.EntryPath("base").JoinFilepath3(dt.PathSegment("p"), dt.Filename("f.txt"), "s")), want: filepath.Join("base", "p", "f.txt", "s")},
		{name: "EntryPath.JoinFilepath4 mixed types", got: string(dt.EntryPath("base").JoinFilepath4(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r")},
		{name: "EntryPath.JoinFilepath5 mixed types", got: string(dt.EntryPath("base").JoinFilepath5(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")), dt.RelPath("rp"))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r", "rp")},
		{name: "RelPath.Join one element", got: string(dt.RelPath("base").Join("a")), want: filepath.Join("base", "a")},
		{name: "RelPath.Join same type", got: string(dt.RelPath("base").Join(dt.PathSegment("a"), dt.PathSegment("b"), dt.PathSegment(".."), dt.PathSegment("c"))), want: filepath.Join("base", "a", "c")},
		{name: "RelPath.Join2 mixed types", got: string(dt.RelPath("base").Join2(dt.PathSegment("p"), dt.Filename("f.txt"))), want: filepath.Join("base", "p", "f.txt")},
		{name: "RelPath.Join3 mixed types", got: string(dt.RelPath("base").Join3(dt.PathSegment("p"), dt.Filename("f.txt"), "s")), want: filepath.Join("base", "p", "f.txt", "s")},
		{name: "RelPath.Join4 mixed types", got: string(dt.RelPath("base").Join4(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r")},
		{name: "RelPath.Join5 mixed types", got: string(dt.RelPath("base").Join5(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")), dt.RelPath("rp"))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r", "rp")},
		{name: "RelPath.JoinRelFilepath one element", got: string(dt.RelPath("base").JoinRelFilepath("a")), want: filepath.Join("base", "a")},
		{name: "RelPath.JoinRelFilepath same type", got: string(dt.RelPath("base").JoinRelFilepath(dt.PathSegment("a"), dt.PathSegment("b"), dt.PathSegment(".."), dt.PathSegment("c"))), want: filepath.Join("base", "a", "c")},
		{name: "RelPath.JoinRelFilepath2 mixed types", got: string(dt.RelPath("base").JoinRelFilepath2(dt.PathSegment("p"), dt.Filename("f.txt"))), want: filepath.Join("base", "p", "f.txt")},
		{name: "RelPath.JoinRelFilepath3 mixed types", got: string(dt.RelPath("base").JoinRelFilepath3(dt.PathSegment("p"), dt.Filename("f.txt"), "s")), want: filepath.Join("base", "p", "f.txt", "s")},
		{name: "RelPath.JoinRelFilepath4 mixed types", got: string(dt.RelPath("base").JoinRelFilepath4(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r")},
		{name: "RelPath.JoinRelFilepath5 mixed types", got: string(dt.RelPath("base").JoinRelFilepath5(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")), dt.RelPath("rp"))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r", "rp")},
		{name: "PathSegments.Join one element", got: string(dt.PathSegments("base").Join("a")), want: filepath.Join("base", "a")},
		{name: "PathSegments.Join same type", got: string(dt.PathSegments("base").Join(dt.PathSegment("a"), dt.PathSegment("b"), dt.PathSegment(".."), dt.PathSegment("c"))), want: filepath.Join("base", "a", "c")},
		{name: "PathSegments.Join2 mixed types", got: string(dt.PathSegments("base").Join2(dt.PathSegment("p"), dt.Filename("f.txt"))), want: filepath.Join("base", "p", "f.txt")},
		{name: "PathSegments.Join3 mixed types", got: string(dt.PathSegments("base").Join3(dt.PathSegment("p"), dt.Filename("f.txt"), "s")), want: filepath.Join("base", "p", "f.txt", "s")},
		{name: "PathSegments.Join4 mixed types", got: string(dt.PathSegments("base").Join4(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r")},
		{name: "PathSegments.Join5 mixed types", got: string(dt.PathSegments("base").Join5(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")), dt.RelPath("rp"))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r", "rp")},
		{name: "PathSegments.JoinRelFilepath one element", got: string(dt.PathSegments("base").JoinRelFilepath("a")), want: filepath.Join("base", "a")},
		{name: "PathSegments.JoinRelFilepath same type", got: string(dt.PathSegments("base").JoinRelFilepath(dt.PathSegment("a"), dt.PathSegment("b"), dt.PathSegment(".."), dt.PathSegment("c"))), want: filepath.Join("base", "a", "c")},
		{name: "PathSegments.JoinRelFilepath2 mixed types", got: string(dt.PathSegments("base").JoinRelFilepath2(dt.PathSegment("p"), dt.Filename("f.txt"))), want: filepath.Join("base", "p", "f.txt")},
		{name: "PathSegments.JoinRelFilepath3 mixed types", got: string(dt.PathSegments("base").JoinRelFilepath3(dt.PathSegment("p"), dt.Filename("f.txt"), "s")), want: filepath.Join("base", "p", "f.txt", "s")},
		{name: "PathSegments.JoinRelFilepath4 mixed types", got: string(dt.PathSegments("base").JoinRelFilepath4(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r")},
		{name: "PathSegments.JoinRelFilepath5 mixed types", got: string(dt.PathSegments("base").JoinRelFilepath5(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")), dt.RelPath("rp"))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r", "rp")},
		{name: "PathSegment.JoinPathSegments one element", got: string(dt.PathSegment("base").JoinPathSegments("a")), want: filepath.Join("base", "a")},
		{name: "PathSegment.JoinPathSegments same type", got: string(dt.PathSegment("base").JoinPathSegments(dt.PathSegment("a"), dt.PathSegment("b"), dt.PathSegment(".."), dt.PathSegment("c"))), want: filepath.Join("base", "a", "c")},
		{name: "PathSegment.JoinPathSegments2 mixed types", got: string(dt.PathSegment("base").JoinPathSegments2(dt.PathSegment("p"), dt.Filename("f.txt"))), want: filepath.Join("base", "p", "f.txt")},
		{name: "PathSegment.JoinPathSegments3 mixed types", got: string(dt.PathSegment("base").JoinPathSegments3(dt.PathSegment("p"), dt.Filename("f.txt"), "s")), want: filepath.Join("base", "p", "f.txt", "s")},
		{name: "PathSegment.JoinPathSegments4 mixed types", got: string(dt.PathSegment("base").JoinPathSegments4(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r")},
		{name: "PathSegment.JoinPathSegments5 mixed types", got: string(dt.PathSegment("base").JoinPathSegments5(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")), dt.RelPath("rp"))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r", "rp")},
		{name: "PathSegment.JoinRelFilepath one element", got: string(dt.PathSegment("base").JoinRelFilepath("a")), want: filepath.Join("base", "a")},
		{name: "PathSegment.JoinRelFilepath same type", got: string(dt.PathSegment("base").JoinRelFilepath(dt.PathSegment("a"), dt.PathSegment("b"), dt.PathSegment(".."), dt.PathSegment("c"))), want: filepath.Join("base", "a", "c")},
		{name: "PathSegment.JoinRelFilepath2 mixed types", got: string(dt.PathSegment("base").JoinRelFilepath2(dt.PathSegment("p"), dt.Filename("f.txt"))), want: filepath.Join("base", "p", "f.txt")},
		{name: "PathSegment.JoinRelFilepath3 mixed types", got: string(dt.PathSegment("base").JoinRelFilepath3(dt.PathSegment("p"), dt.Filename("f.txt"), "s")), want: filepath.Join("base", "p", "f.txt", "s")},
		{name: "PathSegment.JoinRelFilepath4 mixed types", got: string(dt.PathSegment("base").JoinRelFilepath4(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r")},
		{name: "PathSegment.JoinRelFilepath5 mixed types", got: string(dt.PathSegment("base").JoinRelFilepath5(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")), dt.RelPath("rp"))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r", "rp")},
		{name: "TildeDirPath.Join one element", got: string(dt.TildeDirPath("base").Join("a")), want: filepath.Join("base", "a")},
		{name: "TildeDirPath.Join same type", got: string(dt.TildeDirPath("base").Join(dt.PathSegment("a"), dt.PathSegment("b"), dt.PathSegment(".."), dt.PathSegment("c"))), want: filepath.Join("base", "a", "c")},
		{name: "TildeDirPath.Join2 mixed types", got: string(dt.TildeDirPath("base").Join2(dt.PathSegment("p"), dt.Filename("f.txt"))), want: filepath.Join("base", "p", "f.txt")},
		{name: "TildeDirPath.Join3 mixed types", got: string(dt.TildeDirPath("base").Join3(dt.PathSegment("p"), dt.Filename("f.txt"), "s")), want: filepath.Join("base", "p", "f.txt", "s")},
		{name: "TildeDirPath.Join4 mixed types", got: string(dt.TildeDirPath("base").Join4(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r")},
		{name: "TildeDirPath.Join5 mixed types", got: string(dt.TildeDirPath("base").Join5(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")), dt.RelPath("rp"))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r", "rp")},
		{name: "TildeEntryPath.Join one element", got: string(dt.TildeEntryPath("base").Join("a")), want: filepath.Join("base", "a")},
		{name: "TildeEntryPath.Join same type", got: string(dt.TildeEntryPath("base").Join(dt.PathSegment("a"), dt.PathSegment("b"), dt.PathSegment(".."), dt.PathSegment("c"))), want: filepath.Join("base", "a", "c")},
		{name: "TildeEntryPath.Join2 mixed types", got: string(dt.TildeEntryPath("base").Join2(dt.PathSegment("p"), dt.Filename("f.txt"))), want: filepath.Join("base", "p", "f.txt")},
		{name: "TildeEntryPath.Join3 mixed types", got: string(dt.TildeEntryPath("base").Join3(dt.PathSegment("p"), dt.Filename("f.txt"), "s")), want: filepath.Join("base", "p", "f.txt", "s")},
		{name: "TildeEntryPath.Join4 mixed types", got: string(dt.TildeEntryPath("base").Join4(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r")},
		{name: "TildeEntryPath.Join5 mixed types", got: string(dt.TildeEntryPath("base").Join5(dt.PathSegment("p"), dt.Filename("f.txt"), "s", dt.PathSegments(filepath.Join("q", "r")), dt.RelPath("rp"))), want: filepath.Join("base", "p", "f.txt", "s", "q", "r", "rp")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("got %q, want %q", tt.got, tt.want)
			}
		})
	}
}

// resultIs compiles only when v has type T, so each call below pins a join
// family's result type.
func resultIs[T any](v T) { _ = v }

// TestPathJoinMethodResultTypes pins each family's result type at compile time.
func TestPathJoinMethodResultTypes(t *testing.T) {
	resultIs[dt.DirPath](dt.DirPath("base").Join("a"))
	resultIs[dt.DirPath](dt.DirPath("base").Join2("a", "b"))
	resultIs[dt.DirPath](dt.DirPath("base").Join3("a", "b", "c"))
	resultIs[dt.DirPath](dt.DirPath("base").Join4("a", "b", "c", "d"))
	resultIs[dt.DirPath](dt.DirPath("base").Join5("a", "b", "c", "d", "e"))
	resultIs[dt.Filepath](dt.DirPath("base").JoinFilepath("a"))
	resultIs[dt.Filepath](dt.DirPath("base").JoinFilepath2("a", "b"))
	resultIs[dt.Filepath](dt.DirPath("base").JoinFilepath3("a", "b", "c"))
	resultIs[dt.Filepath](dt.DirPath("base").JoinFilepath4("a", "b", "c", "d"))
	resultIs[dt.Filepath](dt.DirPath("base").JoinFilepath5("a", "b", "c", "d", "e"))
	resultIs[dt.EntryPath](dt.DirPath("base").JoinEntryPath("a"))
	resultIs[dt.EntryPath](dt.DirPath("base").JoinEntryPath2("a", "b"))
	resultIs[dt.EntryPath](dt.DirPath("base").JoinEntryPath3("a", "b", "c"))
	resultIs[dt.EntryPath](dt.DirPath("base").JoinEntryPath4("a", "b", "c", "d"))
	resultIs[dt.EntryPath](dt.DirPath("base").JoinEntryPath5("a", "b", "c", "d", "e"))
	resultIs[dt.Filepath](dt.Filepath("base").Join("a"))
	resultIs[dt.Filepath](dt.Filepath("base").Join2("a", "b"))
	resultIs[dt.Filepath](dt.Filepath("base").Join3("a", "b", "c"))
	resultIs[dt.Filepath](dt.Filepath("base").Join4("a", "b", "c", "d"))
	resultIs[dt.Filepath](dt.Filepath("base").Join5("a", "b", "c", "d", "e"))
	resultIs[dt.EntryPath](dt.EntryPath("base").Join("a"))
	resultIs[dt.EntryPath](dt.EntryPath("base").Join2("a", "b"))
	resultIs[dt.EntryPath](dt.EntryPath("base").Join3("a", "b", "c"))
	resultIs[dt.EntryPath](dt.EntryPath("base").Join4("a", "b", "c", "d"))
	resultIs[dt.EntryPath](dt.EntryPath("base").Join5("a", "b", "c", "d", "e"))
	resultIs[dt.DirPath](dt.EntryPath("base").JoinDirPath("a"))
	resultIs[dt.DirPath](dt.EntryPath("base").JoinDirPath2("a", "b"))
	resultIs[dt.DirPath](dt.EntryPath("base").JoinDirPath3("a", "b", "c"))
	resultIs[dt.DirPath](dt.EntryPath("base").JoinDirPath4("a", "b", "c", "d"))
	resultIs[dt.DirPath](dt.EntryPath("base").JoinDirPath5("a", "b", "c", "d", "e"))
	resultIs[dt.Filepath](dt.EntryPath("base").JoinFilepath("a"))
	resultIs[dt.Filepath](dt.EntryPath("base").JoinFilepath2("a", "b"))
	resultIs[dt.Filepath](dt.EntryPath("base").JoinFilepath3("a", "b", "c"))
	resultIs[dt.Filepath](dt.EntryPath("base").JoinFilepath4("a", "b", "c", "d"))
	resultIs[dt.Filepath](dt.EntryPath("base").JoinFilepath5("a", "b", "c", "d", "e"))
	resultIs[dt.RelPath](dt.RelPath("base").Join("a"))
	resultIs[dt.RelPath](dt.RelPath("base").Join2("a", "b"))
	resultIs[dt.RelPath](dt.RelPath("base").Join3("a", "b", "c"))
	resultIs[dt.RelPath](dt.RelPath("base").Join4("a", "b", "c", "d"))
	resultIs[dt.RelPath](dt.RelPath("base").Join5("a", "b", "c", "d", "e"))
	resultIs[dt.RelFilepath](dt.RelPath("base").JoinRelFilepath("a"))
	resultIs[dt.RelFilepath](dt.RelPath("base").JoinRelFilepath2("a", "b"))
	resultIs[dt.RelFilepath](dt.RelPath("base").JoinRelFilepath3("a", "b", "c"))
	resultIs[dt.RelFilepath](dt.RelPath("base").JoinRelFilepath4("a", "b", "c", "d"))
	resultIs[dt.RelFilepath](dt.RelPath("base").JoinRelFilepath5("a", "b", "c", "d", "e"))
	resultIs[dt.PathSegments](dt.PathSegments("base").Join("a"))
	resultIs[dt.PathSegments](dt.PathSegments("base").Join2("a", "b"))
	resultIs[dt.PathSegments](dt.PathSegments("base").Join3("a", "b", "c"))
	resultIs[dt.PathSegments](dt.PathSegments("base").Join4("a", "b", "c", "d"))
	resultIs[dt.PathSegments](dt.PathSegments("base").Join5("a", "b", "c", "d", "e"))
	resultIs[dt.RelFilepath](dt.PathSegments("base").JoinRelFilepath("a"))
	resultIs[dt.RelFilepath](dt.PathSegments("base").JoinRelFilepath2("a", "b"))
	resultIs[dt.RelFilepath](dt.PathSegments("base").JoinRelFilepath3("a", "b", "c"))
	resultIs[dt.RelFilepath](dt.PathSegments("base").JoinRelFilepath4("a", "b", "c", "d"))
	resultIs[dt.RelFilepath](dt.PathSegments("base").JoinRelFilepath5("a", "b", "c", "d", "e"))
	resultIs[dt.PathSegments](dt.PathSegment("base").JoinPathSegments("a"))
	resultIs[dt.PathSegments](dt.PathSegment("base").JoinPathSegments2("a", "b"))
	resultIs[dt.PathSegments](dt.PathSegment("base").JoinPathSegments3("a", "b", "c"))
	resultIs[dt.PathSegments](dt.PathSegment("base").JoinPathSegments4("a", "b", "c", "d"))
	resultIs[dt.PathSegments](dt.PathSegment("base").JoinPathSegments5("a", "b", "c", "d", "e"))
	resultIs[dt.RelFilepath](dt.PathSegment("base").JoinRelFilepath("a"))
	resultIs[dt.RelFilepath](dt.PathSegment("base").JoinRelFilepath2("a", "b"))
	resultIs[dt.RelFilepath](dt.PathSegment("base").JoinRelFilepath3("a", "b", "c"))
	resultIs[dt.RelFilepath](dt.PathSegment("base").JoinRelFilepath4("a", "b", "c", "d"))
	resultIs[dt.RelFilepath](dt.PathSegment("base").JoinRelFilepath5("a", "b", "c", "d", "e"))
	resultIs[dt.TildeDirPath](dt.TildeDirPath("base").Join("a"))
	resultIs[dt.TildeDirPath](dt.TildeDirPath("base").Join2("a", "b"))
	resultIs[dt.TildeDirPath](dt.TildeDirPath("base").Join3("a", "b", "c"))
	resultIs[dt.TildeDirPath](dt.TildeDirPath("base").Join4("a", "b", "c", "d"))
	resultIs[dt.TildeDirPath](dt.TildeDirPath("base").Join5("a", "b", "c", "d", "e"))
	resultIs[dt.TildeEntryPath](dt.TildeEntryPath("base").Join("a"))
	resultIs[dt.TildeEntryPath](dt.TildeEntryPath("base").Join2("a", "b"))
	resultIs[dt.TildeEntryPath](dt.TildeEntryPath("base").Join3("a", "b", "c"))
	resultIs[dt.TildeEntryPath](dt.TildeEntryPath("base").Join4("a", "b", "c", "d"))
	resultIs[dt.TildeEntryPath](dt.TildeEntryPath("base").Join5("a", "b", "c", "d", "e"))
}

// TestURLSegment_JoinURLSegments checks URLSegment's join family, which uses
// "/" whatever the OS.
func TestURLSegment_JoinURLSegments(t *testing.T) {
	seg := dt.URLSegment("api")
	tests := []struct {
		name string
		got  dt.URLSegments
		want dt.URLSegments
	}{
		{name: "one element", got: seg.JoinURLSegments("v1"), want: "api/v1"},
		{name: "same type", got: seg.JoinURLSegments(dt.URLSegment("v1"), dt.URLSegment("users")), want: "api/v1/users"},
		{name: "JoinURLSegments2", got: seg.JoinURLSegments2(dt.URLSegments("v1/users"), "1"), want: "api/v1/users/1"},
		{name: "JoinURLSegments3", got: seg.JoinURLSegments3("a", dt.URLSegment("b"), dt.URLSegments("c/d")), want: "api/a/b/c/d"},
		{name: "JoinURLSegments4", got: seg.JoinURLSegments4("a", "b", "..", "c"), want: "api/a/c"},
		{name: "JoinURLSegments5", got: seg.JoinURLSegments5("a", "b", "c", "d", `e\f`), want: `api/a/b/c/d/e\f`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("got %q, want %q", tt.got, tt.want)
			}
		})
	}
}

// TestPathContains checks Contains on every receiver with every argument type
// it accepts.
func TestPathContains(t *testing.T) {
	tests := []struct {
		name string
		got  bool
		want bool
	}{
		{name: "EntryPath contains string", got: dt.EntryPath(filepath.Join("a", "b", "c")).Contains("b"), want: true},
		{name: "EntryPath contains PathSegment", got: dt.EntryPath(filepath.Join("a", "b", "c")).Contains(dt.PathSegment("b")), want: true},
		{name: "EntryPath contains PathSegments", got: dt.EntryPath(filepath.Join("a", "b", "c")).Contains(dt.PathSegments("b")), want: true},
		{name: "EntryPath contains Filename", got: dt.EntryPath(filepath.Join("a", "b", "c")).Contains(dt.Filename("b")), want: true},
		{name: "EntryPath contains RelFilepath", got: dt.EntryPath(filepath.Join("a", "b", "c")).Contains(dt.RelFilepath("b")), want: true},
		{name: "EntryPath contains RelPath", got: dt.EntryPath(filepath.Join("a", "b", "c")).Contains(dt.RelPath("b")), want: true},
		{name: "EntryPath contains DirPath", got: dt.EntryPath(filepath.Join("a", "b", "c")).Contains(dt.DirPath("b")), want: true},
		{name: "EntryPath contains Filepath", got: dt.EntryPath(filepath.Join("a", "b", "c")).Contains(dt.Filepath("b")), want: true},
		{name: "EntryPath contains EntryPath", got: dt.EntryPath(filepath.Join("a", "b", "c")).Contains(dt.EntryPath("b")), want: true},
		{name: "EntryPath lacks substring", got: dt.EntryPath(filepath.Join("a", "b", "c")).Contains(dt.PathSegment("z")), want: false},
		{name: "DirPath contains string", got: dt.DirPath(filepath.Join("a", "b", "c")).Contains("b"), want: true},
		{name: "DirPath contains PathSegment", got: dt.DirPath(filepath.Join("a", "b", "c")).Contains(dt.PathSegment("b")), want: true},
		{name: "DirPath contains PathSegments", got: dt.DirPath(filepath.Join("a", "b", "c")).Contains(dt.PathSegments("b")), want: true},
		{name: "DirPath contains Filename", got: dt.DirPath(filepath.Join("a", "b", "c")).Contains(dt.Filename("b")), want: true},
		{name: "DirPath contains RelFilepath", got: dt.DirPath(filepath.Join("a", "b", "c")).Contains(dt.RelFilepath("b")), want: true},
		{name: "DirPath contains RelPath", got: dt.DirPath(filepath.Join("a", "b", "c")).Contains(dt.RelPath("b")), want: true},
		{name: "DirPath contains DirPath", got: dt.DirPath(filepath.Join("a", "b", "c")).Contains(dt.DirPath("b")), want: true},
		{name: "DirPath contains Filepath", got: dt.DirPath(filepath.Join("a", "b", "c")).Contains(dt.Filepath("b")), want: true},
		{name: "DirPath contains EntryPath", got: dt.DirPath(filepath.Join("a", "b", "c")).Contains(dt.EntryPath("b")), want: true},
		{name: "DirPath lacks substring", got: dt.DirPath(filepath.Join("a", "b", "c")).Contains(dt.PathSegment("z")), want: false},
		{name: "RelPath contains string", got: dt.RelPath(filepath.Join("a", "b", "c")).Contains("b"), want: true},
		{name: "RelPath contains PathSegment", got: dt.RelPath(filepath.Join("a", "b", "c")).Contains(dt.PathSegment("b")), want: true},
		{name: "RelPath contains PathSegments", got: dt.RelPath(filepath.Join("a", "b", "c")).Contains(dt.PathSegments("b")), want: true},
		{name: "RelPath contains Filename", got: dt.RelPath(filepath.Join("a", "b", "c")).Contains(dt.Filename("b")), want: true},
		{name: "RelPath contains RelFilepath", got: dt.RelPath(filepath.Join("a", "b", "c")).Contains(dt.RelFilepath("b")), want: true},
		{name: "RelPath contains RelPath", got: dt.RelPath(filepath.Join("a", "b", "c")).Contains(dt.RelPath("b")), want: true},
		{name: "RelPath contains DirPath", got: dt.RelPath(filepath.Join("a", "b", "c")).Contains(dt.DirPath("b")), want: true},
		{name: "RelPath contains Filepath", got: dt.RelPath(filepath.Join("a", "b", "c")).Contains(dt.Filepath("b")), want: true},
		{name: "RelPath contains EntryPath", got: dt.RelPath(filepath.Join("a", "b", "c")).Contains(dt.EntryPath("b")), want: true},
		{name: "RelPath lacks substring", got: dt.RelPath(filepath.Join("a", "b", "c")).Contains(dt.PathSegment("z")), want: false},
		{name: "PathSegment contains string", got: dt.PathSegment(filepath.Join("a", "b", "c")).Contains("b"), want: true},
		{name: "PathSegment contains PathSegment", got: dt.PathSegment(filepath.Join("a", "b", "c")).Contains(dt.PathSegment("b")), want: true},
		{name: "PathSegment contains PathSegments", got: dt.PathSegment(filepath.Join("a", "b", "c")).Contains(dt.PathSegments("b")), want: true},
		{name: "PathSegment contains Filename", got: dt.PathSegment(filepath.Join("a", "b", "c")).Contains(dt.Filename("b")), want: true},
		{name: "PathSegment contains RelFilepath", got: dt.PathSegment(filepath.Join("a", "b", "c")).Contains(dt.RelFilepath("b")), want: true},
		{name: "PathSegment contains RelPath", got: dt.PathSegment(filepath.Join("a", "b", "c")).Contains(dt.RelPath("b")), want: true},
		{name: "PathSegment contains DirPath", got: dt.PathSegment(filepath.Join("a", "b", "c")).Contains(dt.DirPath("b")), want: true},
		{name: "PathSegment contains Filepath", got: dt.PathSegment(filepath.Join("a", "b", "c")).Contains(dt.Filepath("b")), want: true},
		{name: "PathSegment contains EntryPath", got: dt.PathSegment(filepath.Join("a", "b", "c")).Contains(dt.EntryPath("b")), want: true},
		{name: "PathSegment lacks substring", got: dt.PathSegment(filepath.Join("a", "b", "c")).Contains(dt.PathSegment("z")), want: false},
		{name: "PathSegments contains string", got: dt.PathSegments(filepath.Join("a", "b", "c")).Contains("b"), want: true},
		{name: "PathSegments contains PathSegment", got: dt.PathSegments(filepath.Join("a", "b", "c")).Contains(dt.PathSegment("b")), want: true},
		{name: "PathSegments contains PathSegments", got: dt.PathSegments(filepath.Join("a", "b", "c")).Contains(dt.PathSegments("b")), want: true},
		{name: "PathSegments contains Filename", got: dt.PathSegments(filepath.Join("a", "b", "c")).Contains(dt.Filename("b")), want: true},
		{name: "PathSegments contains RelFilepath", got: dt.PathSegments(filepath.Join("a", "b", "c")).Contains(dt.RelFilepath("b")), want: true},
		{name: "PathSegments contains RelPath", got: dt.PathSegments(filepath.Join("a", "b", "c")).Contains(dt.RelPath("b")), want: true},
		{name: "PathSegments contains DirPath", got: dt.PathSegments(filepath.Join("a", "b", "c")).Contains(dt.DirPath("b")), want: true},
		{name: "PathSegments contains Filepath", got: dt.PathSegments(filepath.Join("a", "b", "c")).Contains(dt.Filepath("b")), want: true},
		{name: "PathSegments contains EntryPath", got: dt.PathSegments(filepath.Join("a", "b", "c")).Contains(dt.EntryPath("b")), want: true},
		{name: "PathSegments lacks substring", got: dt.PathSegments(filepath.Join("a", "b", "c")).Contains(dt.PathSegment("z")), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("got %v, want %v", tt.got, tt.want)
			}
		})
	}
}
