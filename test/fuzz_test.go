package test

import (
	"errors"
	"testing"

	"github.com/mikeschinkel/go-dt"
)

// FuzzParseHostDirPath tests ParseHostDirPath with random inputs
func FuzzParseHostDirPath(f *testing.F) {
	// Seed corpus with valid and edge cases
	seeds := []string{
		"/",
		"/usr/local/bin",
		"relative/path",
		".",
		"..",
		"",
		"/path/with/trailing/slash/",
		"//double//slashes",
		"/path/with/../parent",
		"/path/with/./current",
		"C:\\Windows\\Path", // Windows-style path
		"/path with spaces",
		"/path-with-dashes",
		"/path_with_underscores",
		"/path.with.dots",
		"/very/long/path/that/goes/on/and/on/for/many/levels/deep",
	}

	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		// Should not panic
		_, err := dt.ParseHostDirPath(input, nil)

		// If it returns without error, the result should be usable
		if err == nil {
			// Test that we can convert it back to string
			dp, _ := dt.ParseHostDirPath(input, nil)
			_ = string(dp)
		}
	})
}

// FuzzParseHostDirPaths tests ParseHostDirPaths with random inputs
func FuzzParseHostDirPaths(f *testing.F) {
	// Seed corpus with various path combinations (using single strings)
	seeds := []string{
		"/usr/local,/var/log,/tmp",
		"/,/home,/etc",
		"relative,paths,here",
		"",
		"/single",
		",,,",
		"/path1,,/path2",
	}

	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		// Split by comma for testing
		var paths []string
		if input != "" {
			// Simple split - in real use, paths wouldn't have commas
			paths = []string{input}
		}

		// Should not panic
		_, _ = dt.ParseHostDirPaths(paths, nil)
	})
}

// FuzzDirPathJoin tests DirPathJoin with random inputs
func FuzzDirPathJoin(f *testing.F) {
	// Seed corpus with various join scenarios
	seeds := []struct {
		part1 string
		part2 string
	}{
		{"/usr/local", "bin"},
		{"relative", "path"},
		{"", "empty"},
		{"/", "root"},
		{".", "current"},
		{"..", "parent"},
		{"/trailing/", "slash"},
		{"multiple/parts", "here"},
	}

	for _, seed := range seeds {
		f.Add(seed.part1, seed.part2)
	}

	f.Fuzz(func(t *testing.T, part1, part2 string) {
		// Should not panic
		_ = dt.DirPathJoin(part1, part2)

		// Also test with DirPath.Join method
		dp := dt.DirPath(part1)
		_ = dp.Join(part2)
	})
}

// FuzzFilepath tests Filepath operations with random inputs
func FuzzFilepath(f *testing.F) {
	seeds := []string{
		"/etc/config.json",
		"/usr/local/bin/app",
		"relative/file.txt",
		"noextension",
		".hidden",
		"file.with.multiple.dots.txt",
		"/path/to/file",
		"",
	}

	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		// Create a Filepath - should not panic
		fp := dt.Filepath(input)

		// Basic operations should not panic
		_ = string(fp)
	})
}

// FuzzFilename tests Filename operations with random inputs
func FuzzFilename(f *testing.F) {
	seeds := []string{
		"config.json",
		"app",
		"file.txt",
		"",
		".hidden",
		"file.with.multiple.dots.txt",
		"very-long-filename-with-many-characters-in-it.extension",
		"special!@#$%chars",
	}

	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		// Create a Filename - should not panic
		fn := dt.Filename(input)

		// Basic operations should not panic
		_ = string(fn)
	})
}

// FuzzPerOSPathSegmentParsers tests the per-OS path segment parsers with random
// inputs: each returns either its input unchanged or an empty segment with an
// error wrapping ErrInvalidPathSegment.
func FuzzPerOSPathSegmentParsers(f *testing.F) {
	seeds := []string{
		"file.txt",
		"",
		".",
		"..",
		"a/b",
		"a\\b",
		"a:b",
		"with spaces",
		"trailing ",
		"trailing.",
		"NUL",
		"nul .txt",
		"COM\u00b9",
		"a\x00b",
		"a\xff",
		"\U0001F600",
	}

	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		checkPathSegmentParsers(t, input)
	})
}

// checkPathSegmentParsers fails t when a per-OS parser returns anything but
// its input unchanged or an empty segment with an ErrInvalidPathSegment.
func checkPathSegmentParsers(t *testing.T, input string) {
	t.Helper()
	linux, linuxErr := dt.ParseLinuxPathSegment(input, nil)
	darwin, darwinErr := dt.ParseDarwinPathSegment(input, nil)
	windows, windowsErr := dt.ParseWindowsPathSegment(input, nil)
	results := []struct {
		parser string
		ps     dt.PathSegment
		err    error
	}{
		{parser: "ParseLinuxPathSegment", ps: linux, err: linuxErr},
		{parser: "ParseDarwinPathSegment", ps: darwin, err: darwinErr},
		{parser: "ParseWindowsPathSegment", ps: windows, err: windowsErr},
	}
	for _, r := range results {
		switch {
		case r.err == nil && string(r.ps) != input:
			t.Errorf("%s(%q) = %q, want the input unchanged", r.parser, input, r.ps)
		case r.err != nil && r.ps != "":
			t.Errorf("%s(%q) = %q with error %v, want an empty segment", r.parser, input, r.ps, r.err)
		case r.err != nil && !errors.Is(r.err, dt.ErrInvalidPathSegment):
			t.Errorf("%s(%q) error %v does not wrap ErrInvalidPathSegment", r.parser, input, r.err)
		}
	}
}
