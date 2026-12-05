//go:build compilefail

// This file must not compile. It proves that the filesystem types' generic
// methods and the narrowed generic functions reject non-path arguments at
// compile time. Run `go test -c -o /dev/null -tags compilefail -gcflags=-e .`
// in the test module and expect each call below to be reported as not
// satisfying its constraint.
package test

import (
	"time"

	"github.com/mikeschinkel/go-dt"
)

func compileFailDirPathJoin() dt.DirPath {
	return dt.DirPath("a").Join(42)
}

func compileFailDirPathContains() bool {
	return dt.DirPath("a").Contains(dt.URL("https://x.com"))
}

func compileFailStat() {
	_, _ = dt.Stat(dt.URL("https://x.com"))
}

func compileFailChtimes() error {
	return dt.Chtimes(dt.GitRef("main"), time.Time{}, time.Time{})
}
