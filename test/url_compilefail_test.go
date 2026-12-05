//go:build compilefail

// This file must not compile. It proves that the URL types' generic methods
// and functions reject filesystem path types at compile time. Run
// `go test -c -o /dev/null -tags compilefail -gcflags=-e .` in the test module
// and expect each call below to be reported as not satisfying its constraint.
package test

import (
	"github.com/mikeschinkel/go-dt"
)

func compileFailURLContains() bool {
	return dt.URLSegment("a").Contains(dt.Filepath("a"))
}

func compileFailURLJoin() {
	_, _ = dt.URL("https://x.com").Join2(dt.DirPath("a"), "b")
}

func compileFailURLSegmentsJoin() dt.URLSegments {
	return dt.URLSegmentsJoin(dt.PathSegments("a"), "b")
}

func compileFailURLJoinFunc() {
	_, _ = dt.URLJoin("https://x.com", dt.EntryPath("a"))
}
