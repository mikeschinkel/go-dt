package test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/mikeschinkel/go-dt"
)

// TestFuzzCorpus runs all fuzz corpus files as regression tests
// This ensures that any interesting inputs discovered during fuzzing
// are tested in CI/CD to prevent regressions
func TestFuzzCorpus(t *testing.T) {
	corpusDir := "testdata/fuzz"

	// Check if corpus directory exists
	if _, err := os.Stat(corpusDir); os.IsNotExist(err) {
		// t.Skip("No fuzz corpus found - run fuzzing locally to generate corpus")
		return
	}

	// Find all fuzz test directories
	fuzzTests := []string{
		"FuzzParseHostDirPath",
		"FuzzParseHostDirPaths",
		"FuzzDirPathJoin",
		"FuzzFilepath",
		"FuzzFilename",
		"FuzzPerOSPathSegmentParsers",
		"FuzzPathParsers",
		"FuzzRelPathParsers",
		"FuzzURLParsers",
		"FuzzParseGitRemoteURL",
		"FuzzIdentifierParsers",
	}

	for _, fuzzTest := range fuzzTests {
		t.Run(fuzzTest, func(t *testing.T) {
			testDir := filepath.Join(corpusDir, fuzzTest)

			// Check if this fuzz test has corpus data
			if _, err := os.Stat(testDir); os.IsNotExist(err) {
				// t.Skipf("No corpus for %s", fuzzTest)
				return
			}

			// Read all corpus files
			entries, err := os.ReadDir(testDir)
			if err != nil {
				t.Fatalf("Failed to read corpus directory: %v", err)
			}

			if len(entries) == 0 {
				// t.Skipf("No corpus files for %s", fuzzTest)
				return
			}

			// Run each corpus file as a test
			for _, entry := range entries {
				if entry.IsDir() {
					continue
				}

				t.Run(entry.Name(), func(t *testing.T) {
					corpusFile := filepath.Join(testDir, entry.Name())
					data, err := os.ReadFile(corpusFile)
					if err != nil {
						t.Fatalf("Failed to read corpus file: %v", err)
					}

					// Run the appropriate test based on fuzz test name
					switch fuzzTest {
					case "FuzzParseHostDirPath":
						runParseHostDirPathCorpus(t, data)
					case "FuzzParseHostDirPaths":
						runParseHostDirPathsCorpus(t, data)
					case "FuzzDirPathJoin":
						runDirPathJoinCorpus(t, data)
					case "FuzzFilepath":
						runFilepathCorpus(t, data)
					case "FuzzFilename":
						runFilenameCorpus(t, data)
					case "FuzzPerOSPathSegmentParsers":
						checkPathSegmentParsers(t, extractStringFromCorpus(data))
					case "FuzzPathParsers":
						checkPathParserInvariants(t, extractStringFromCorpus(data))
					case "FuzzRelPathParsers":
						checkRelPathParserInvariants(t, extractStringFromCorpus(data))
					case "FuzzURLParsers":
						checkURLParserInvariants(t, extractStringFromCorpus(data))
					case "FuzzParseGitRemoteURL":
						checkGitRemoteURLInvariants(t, extractStringFromCorpus(data))
					case "FuzzIdentifierParsers":
						checkIdentifierInvariants(t, extractStringFromCorpus(data))
					}
				})
			}
		})
	}
}

func runParseHostDirPathCorpus(t *testing.T, data []byte) {
	// Extract the string from the corpus file
	// Go's fuzzing format: "go test fuzz v1\nstring(\"...\")\n"
	input := extractStringFromCorpus(data)

	// Should not panic
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("ParseHostDirPath panicked with input: %q, panic: %v", input, r)
		}
	}()

	_, err := dt.ParseHostDirPath(input, nil)
	if err == nil {
		// If it succeeds, verify the result is usable
		dp, _ := dt.ParseHostDirPath(input, nil)
		_ = string(dp)
	}
}

func runParseHostDirPathsCorpus(t *testing.T, data []byte) {
	input := extractStringFromCorpus(data)

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("ParseHostDirPaths panicked with input: %q, panic: %v", input, r)
		}
	}()

	paths := []string{input}
	_, _ = dt.ParseHostDirPaths(paths, nil)
}

func runDirPathJoinCorpus(t *testing.T, data []byte) {
	// For DirPathJoin, we expect two strings in the corpus
	parts := extractStringsFromCorpus(data, 2)

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("DirPathJoin panicked with inputs: %q, panic: %v", parts, r)
		}
	}()

	if len(parts) >= 2 {
		_ = dt.DirPathJoin(parts[0], parts[1])
		dp := dt.DirPath(parts[0])
		_ = dp.Join(parts[1])
	}
}

func runFilepathCorpus(t *testing.T, data []byte) {
	input := extractStringFromCorpus(data)

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Filepath panicked with input: %q, panic: %v", input, r)
		}
	}()

	fp := dt.Filepath(input)
	_ = string(fp)
}

func runFilenameCorpus(t *testing.T, data []byte) {
	input := extractStringFromCorpus(data)

	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Filename panicked with input: %q, panic: %v", input, r)
		}
	}()

	fn := dt.Filename(input)
	_ = string(fn)
}

// extractStringFromCorpus returns the first string value in a file of Go's fuzz
// corpus format, or "" when it has none.
func extractStringFromCorpus(data []byte) string {
	return extractStringsFromCorpus(data, 1)[0]
}

// extractStringsFromCorpus returns the first count string values in a file of
// Go's fuzz corpus format, which after a header line has one Go literal, such
// as string("a"), on each line.
func extractStringsFromCorpus(data []byte, count int) []string {
	result := make([]string, count)
	n := 0
	for line := range strings.Lines(string(data)) {
		quoted, isString := strings.CutPrefix(strings.TrimSpace(line), "string(")
		value, err := strconv.Unquote(strings.TrimSuffix(quoted, ")"))
		if !isString || err != nil || n == count {
			continue
		}
		result[n] = value
		n++
	}
	return result
}
