package test

import (
	"errors"
	"net/url"
	"path"
	"strings"
	"testing"

	"github.com/mikeschinkel/go-dt"
)

// checkInvariant fails t unless a parser returned either input unchanged, or an
// empty value with an error wrapping typeErr.
func checkInvariant[S ~string](t *testing.T, input string, got S, err, typeErr error) {
	t.Helper()
	switch {
	case err == nil && (string(got) != input || input == ""):
		t.Errorf("input %q: got %q and no error, want the input unchanged", input, got)
	case err != nil && got != "":
		t.Errorf("input %q: got %q with error %v, want an empty value", input, got, err)
	case err != nil && !errors.Is(err, typeErr):
		t.Errorf("input %q: error %v does not wrap %q", input, err, typeErr)
	}
}

func fuzzStrings(f *testing.F, seeds []string, check func(t *testing.T, input string)) {
	for _, seed := range seeds {
		f.Add(seed)
	}
	f.Fuzz(check)
}

// FuzzPathParsers tests the per-OS Filepath, DirPath and EntryPath parsers.
func FuzzPathParsers(f *testing.F) {
	fuzzStrings(f, append([]string{
		`\\?\C:\a`, `\\?\UNC\s\h\a`, `\\?\Volume{01234567-89ab-cdef-0123-456789abcdef}\a`,
		`\\?\Volume{`, `\\?\UNC\`, `\\.`, `\\`, "~", "~/a",
	}, hostInputs...), checkPathParserInvariants)
}

func checkPathParserInvariants(t *testing.T, input string) {
	t.Helper()
	for _, target := range allTargets {
		ep, epErr := parseEntryPathFor(target, input)
		checkInvariant(t, input, ep, epErr, dt.ErrInvalidEntryPath)
		dp, dpErr := parseDirPathFor(target, input)
		checkInvariant(t, input, dp, dpErr, dt.ErrInvalidDirPath)
		fp, fpErr := parseFilepathFor(target, input)
		checkInvariant(t, input, fp, fpErr, dt.ErrInvalidFilepath)
		if (epErr == nil) != (dpErr == nil) {
			t.Errorf("%s: input %q: the EntryPath and DirPath parsers disagree: %v, %v", target, input, epErr, dpErr)
		}
		if fpErr == nil && epErr != nil {
			t.Errorf("%s: input %q: the Filepath parser accepts what the EntryPath parser refuses", target, input)
		}
	}
}

// FuzzRelPathParsers tests that no path a RelFilepath or RelDirPath parser
// accepts is absolute or leaves its base directory on the parser's OS.
func FuzzRelPathParsers(f *testing.F) {
	fuzzStrings(f, append([]string{"../a", `..\a`, "a/../../b", `a/..\..\b`, "/", `\`, "c:"}, hostInputs...),
		checkRelPathParserInvariants)
}

func checkRelPathParserInvariants(t *testing.T, input string) {
	t.Helper()
	for _, target := range allTargets {
		fp, err := parseRelFilepathFor(target, input)
		checkStaysInBase(t, target, input, string(fp), err)
		dp, err := parseRelDirPathFor(target, input)
		checkStaysInBase(t, target, input, string(dp), err)
	}
}

// checkStaysInBase judges a parsed relative path without go-dt's help: it reads
// got as target does, resolves it, and sees where it leads.
func checkStaysInBase(t *testing.T, target, input, got string, err error) {
	t.Helper()
	if err != nil {
		if got != "" {
			t.Errorf("%s: input %q: got %q with error %v, want an empty value", target, input, got, err)
		}
		return
	}
	want := input
	if target == windows {
		want = strings.ReplaceAll(input, `\`, "/")
		if strings.ContainsAny(got, `\:`) {
			t.Errorf("%s: input %q: got %q, which holds a backslash or a colon", target, input, got)
		}
	}
	if got != want {
		t.Errorf("%s: input %q: got %q, want %q", target, input, got, want)
	}
	clean := path.Clean(got)
	if got == "" || path.IsAbs(got) || clean == ".." || strings.HasPrefix(clean, "../") {
		t.Errorf("%s: input %q: accepted %q, which is not within its base", target, input, got)
	}
}

// FuzzURLParsers tests ParseURL, ParseURLSegment and ParseURLSegments.
func FuzzURLParsers(f *testing.F) {
	fuzzStrings(f, []string{
		"https://example.com/a", "mailto:a@b", "git@host:a/b", "localhost:3000/x", "http://",
		"", "a", "a/b", "a%20b", "a%", "..", "%2e%2e", "a?b", "/a/", "a//b",
	}, checkURLParserInvariants)
}

func checkURLParserInvariants(t *testing.T, input string) {
	t.Helper()
	u, err := dt.ParseURL(input, nil)
	checkInvariant(t, input, u, err, dt.ErrInvalidURL)
	us, segErr := dt.ParseURLSegment(input, nil)
	checkInvariant(t, input, us, segErr, dt.ErrInvalidURLSegment)
	uss, segsErr := dt.ParseURLSegments(input, nil)
	checkInvariant(t, input, uss, segsErr, dt.ErrInvalidURLSegments)
	if segErr == nil && segsErr != nil {
		t.Errorf("input %q: ParseURLSegments refuses what ParseURLSegment accepts: %v", input, segsErr)
	}
	if segErr != nil {
		return
	}
	joined, err := dt.URL("https://example.com/base").Join(us)
	if err != nil {
		t.Fatalf("joining %q: %v", input, err)
	}
	parsed, err := url.Parse(string(joined))
	if err != nil {
		t.Fatalf("parsing %q: %v", joined, err)
	}
	if parsed.EscapedPath() != "/base/"+input || parsed.RawQuery != "" || parsed.Fragment != "" {
		t.Errorf("input %q: joining gave %q, want exactly one more segment", input, joined)
	}
}

// FuzzParseGitRemoteURL tests ParseGitRemoteURL.
func FuzzParseGitRemoteURL(f *testing.F) {
	fuzzStrings(f, []string{
		"https://host/r", "git@host:org/repo.git", "git@[::1]:r", "ext::sh", "-x", "", ":", "@:",
		"[", "[]:", "ssh://-x/r", `C:\r`, "/a",
	}, checkGitRemoteURLInvariants)
}

func checkGitRemoteURLInvariants(t *testing.T, input string) {
	t.Helper()
	u, err := dt.ParseGitRemoteURL(input)
	checkInvariant(t, input, u, err, dt.ErrInvalidGitRemoteURL)
}

// FuzzIdentifierParsers tests ParseSimpleIdentifier and ParseDashDotIdentifier.
func FuzzIdentifierParsers(f *testing.F) {
	fuzzStrings(f, []string{"a", "_", "1", "plan-1", "v1.2", "größe", "", "-", "a\xff", "a b"},
		checkIdentifierInvariants)
}

func checkIdentifierInvariants(t *testing.T, input string) {
	t.Helper()
	simple, simpleErr := dt.ParseSimpleIdentifier(input, nil)
	checkInvariant(t, input, simple, simpleErr, dt.ErrInvalidIdentifier)
	dashDot, dashDotErr := dt.ParseDashDotIdentifier(input, nil)
	checkInvariant(t, input, dashDot, dashDotErr, dt.ErrInvalidIdentifier)
	if simpleErr == nil && dashDotErr != nil {
		t.Errorf("input %q: ParseDashDotIdentifier refuses what ParseSimpleIdentifier accepts: %v", input, dashDotErr)
	}
}
