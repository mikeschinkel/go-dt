package test

import (
	"testing"

	"github.com/mikeschinkel/go-dt"
)

type parseTest struct {
	input string
	err   error
}

func TestParseURL(t *testing.T) {
	tests := []parseTest{
		{input: "https://example.com"},
		{input: "https://example.com/a?b=c#d"},
		{input: "HTTPS://example.com"},
		{input: "http://localhost:3000/x"},
		{input: "http://[::1]:80/"},
		{input: "file:///a/b"},
		{input: "", err: dt.ErrEmpty},
		{input: "git@github.com:org/repo.git", err: dt.ErrMalformedURL},
		{input: "https://exa mple.com", err: dt.ErrMalformedURL},
		{input: "https://example.com/%zz", err: dt.ErrMalformedURL},
		{input: "/a/b", err: dt.ErrMissingScheme},
		{input: "example.com/a", err: dt.ErrMissingScheme},
		{input: "//example.com/a", err: dt.ErrMissingScheme},
		{input: "localhost:3000/x", err: dt.ErrOpaqueURL},
		{input: "mailto:a@example.com", err: dt.ErrOpaqueURL},
		{input: "http:/a", err: dt.ErrOpaqueURL},
		{input: "http://", err: dt.ErrMissingHost},
		{input: "http:///a", err: dt.ErrMissingHost},
		{input: "http://:80/a", err: dt.ErrMissingHost},
	}
	for _, tt := range tests {
		u, err := dt.ParseURL(tt.input, nil)
		checkParsed(t, tt.input, u, err, tt.input, dt.ErrInvalidURL, tt.err)
	}
	opaque := &dt.URLArgs{AllowOpaque: true}
	for _, tt := range []parseTest{
		{input: "mailto:a@example.com"},
		{input: "https://example.com"},
		{input: "http://", err: dt.ErrMissingHost},
		{input: "/a", err: dt.ErrMissingScheme},
	} {
		u, err := dt.ParseURL(tt.input, opaque)
		checkParsed(t, tt.input, u, err, tt.input, dt.ErrInvalidURL, tt.err)
	}
}

// urlSegmentTests are inputs that ParseURLSegment and ParseURLSegments treat
// alike.
var urlSegmentTests = []parseTest{
	{input: "users"},
	{input: "aZ09-._~!$&'()*+,;=:@"},
	{input: "a%20b%2Fc"},
	{input: "..."},
	{input: "", err: dt.ErrEmpty},
	{input: "a?b", err: dt.ErrInvalidCharacter},
	{input: "a#b", err: dt.ErrInvalidCharacter},
	{input: "a b", err: dt.ErrInvalidCharacter},
	{input: `a\b`, err: dt.ErrInvalidCharacter},
	{input: "bücher", err: dt.ErrInvalidCharacter},
	{input: "a\x00", err: dt.ErrInvalidCharacter},
	{input: "a%", err: dt.ErrInvalidPercentEncoding},
	{input: "a%2", err: dt.ErrInvalidPercentEncoding},
	{input: "a%zz", err: dt.ErrInvalidPercentEncoding},
	{input: ".", err: dt.ErrDotSegment},
	{input: "..", err: dt.ErrDotSegment},
	{input: "%2e", err: dt.ErrDotSegment},
	{input: ".%2E", err: dt.ErrDotSegment},
}

var urlDotSegments = []string{".", "..", "%2e%2E"}

func TestParseURLSegment(t *testing.T) {
	for _, tt := range append([]parseTest{{input: "a/b", err: dt.ErrContainsSlash}}, urlSegmentTests...) {
		us, err := dt.ParseURLSegment(tt.input, nil)
		checkParsed(t, tt.input, us, err, tt.input, dt.ErrInvalidURLSegment, tt.err)
	}
	for _, input := range urlDotSegments {
		us, err := dt.ParseURLSegment(input, &dt.URLSegmentArgs{AllowDotSegments: true})
		checkParsed(t, input, us, err, input, nil, nil)
	}
}

func TestParseURLSegments(t *testing.T) {
	tests := append([]parseTest{
		{input: "a/b"},
		{input: "/a/b"},
		{input: "a/b/"},
		{input: "/a/"},
		{input: "/", err: dt.ErrEmpty},
		{input: "//", err: dt.ErrEmpty},
		{input: "a//b", err: dt.ErrEmptySegment},
		{input: "//a", err: dt.ErrEmptySegment},
		{input: "a//", err: dt.ErrEmptySegment},
		{input: "a/../b", err: dt.ErrDotSegment},
		{input: "a/b?c", err: dt.ErrInvalidCharacter},
	}, urlSegmentTests...)
	for _, tt := range tests {
		uss, err := dt.ParseURLSegments(tt.input, nil)
		checkParsed(t, tt.input, uss, err, tt.input, dt.ErrInvalidURLSegments, tt.err)
	}
	for _, input := range append([]string{"a/../b"}, urlDotSegments...) {
		uss, err := dt.ParseURLSegments(input, &dt.URLSegmentsArgs{AllowDotSegments: true})
		checkParsed(t, input, uss, err, input, nil, nil)
	}
}

func TestParseGitRemoteURL(t *testing.T) {
	tests := []parseTest{
		{input: "https://github.com/org/repo.git"},
		{input: "http://user@host/r"},
		{input: "ssh://git@github.com:22/org/repo.git"},
		{input: "ssh://git@[::1]/r"},
		{input: "git+ssh://host/r"},
		{input: "ssh+git://host/r"},
		{input: "git://host/r"},
		{input: "ftp://host/r"},
		{input: "ftps://host/r"},
		{input: "file:///srv/r.git"},
		{input: "git@github.com:org/repo.git"},
		{input: "host:repo"},
		{input: "git@[::1]:org/repo"},
		{input: "host:~user/repo"},
		{input: "/srv/git/repo.git"},
		{input: "../repo"},
		{input: "repo"},
		{input: "./a:b"},
		{input: `C:\repo`},
		{input: "C:/repo"},
		{input: "a path/with spaces"},
		{input: "", err: dt.ErrEmpty},
		{input: "a\nb", err: dt.ErrControlCharacter},
		{input: "a\n", err: dt.ErrControlCharacter},
		{input: " a", err: dt.ErrSurroundingWhitespace},
		{input: "--upload-pack=x", err: dt.ErrLeadingDash},
		{input: "ssh://-oProxyCommand=x/r", err: dt.ErrLeadingDash},
		{input: "ssh://-x@host/r", err: dt.ErrLeadingDash},
		{input: "git@-oProxyCommand=x:r", err: dt.ErrLeadingDash},
		{input: "ext::sh -c x", err: dt.ErrUnsupportedSyntax},
		{input: "::a", err: dt.ErrUnsupportedSyntax},
		{input: "s3://bucket/r", err: dt.ErrUnsupportedSyntax},
		{input: "HTTPS://host/r", err: dt.ErrUnsupportedSyntax},
		{input: "https:///r", err: dt.ErrMissingHost},
		{input: "https://ho st/r", err: dt.ErrMalformedURL},
		{input: ":r", err: dt.ErrMissingHost},
		{input: "git@:r", err: dt.ErrMissingHost},
		{input: "host:", err: dt.ErrMissingPath},
		{input: "ho st:r", err: dt.ErrInvalidCharacter},
	}
	for _, tt := range tests {
		u, err := dt.ParseGitRemoteURL(tt.input)
		checkParsed(t, tt.input, u, err, tt.input, dt.ErrInvalidGitRemoteURL, tt.err)
		if (dt.GitRemoteURL(tt.input).Validate() == nil) != (tt.err == nil) {
			t.Errorf("input %q: Validate disagrees with ParseGitRemoteURL", tt.input)
		}
	}
}

func TestIdentifierParsers(t *testing.T) {
	invalid := dt.ErrInvalidCharacter
	tests := []struct {
		input                                string
		simple, simpleASCII, dash, dashASCII error
	}{
		{input: "a"},
		{input: "_a1"},
		{input: "func"},
		{input: "größe", simpleASCII: invalid, dashASCII: invalid},
		{input: "a٣", simpleASCII: invalid, dashASCII: invalid},
		{input: "1a", simple: invalid, simpleASCII: invalid},
		{input: "plan-1712345678", simple: invalid, simpleASCII: invalid},
		{input: "v1.2.3", simple: invalid, simpleASCII: invalid},
		{input: "3f2504e0-4f89-11d3-9a0c-0305e82c3301", simple: invalid, simpleASCII: invalid},
		{input: "", simple: dt.ErrEmpty, simpleASCII: dt.ErrEmpty, dash: dt.ErrEmpty, dashASCII: dt.ErrEmpty},
		{input: "-a", simple: invalid, simpleASCII: invalid, dash: invalid, dashASCII: invalid},
		{input: ".a", simple: invalid, simpleASCII: invalid, dash: invalid, dashASCII: invalid},
		{input: "a b", simple: invalid, simpleASCII: invalid, dash: invalid, dashASCII: invalid},
		{input: "a/b", simple: invalid, simpleASCII: invalid, dash: invalid, dashASCII: invalid},
		{input: "a\xff", simple: invalid, simpleASCII: invalid, dash: invalid, dashASCII: invalid},
	}
	for _, tt := range tests {
		id, err := dt.ParseSimpleIdentifier(tt.input, nil)
		checkParsed(t, tt.input, id, err, tt.input, dt.ErrInvalidIdentifier, tt.simple)
		id, err = dt.ParseSimpleIdentifier(tt.input, &dt.SimpleIdentifierArgs{ASCIIOnly: true})
		checkParsed(t, tt.input, id, err, tt.input, dt.ErrInvalidIdentifier, tt.simpleASCII)
		id, err = dt.ParseDashDotIdentifier(tt.input, nil)
		checkParsed(t, tt.input, id, err, tt.input, dt.ErrInvalidIdentifier, tt.dash)
		id, err = dt.ParseDashDotIdentifier(tt.input, &dt.DashDotIdentifierArgs{ASCIIOnly: true})
		checkParsed(t, tt.input, id, err, tt.input, dt.ErrInvalidIdentifier, tt.dashASCII)
	}
}
