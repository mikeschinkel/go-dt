package dt

import (
	"net/http"
	"net/url"
	"strings"
)

// URL is an absolute Uniform Resource Locator, such as https://example.com/a,
// that net/url can parse. ParseURL states its rules. A git remote may use a form
// that is not a URL; GitRemoteURL holds those.
type URL string

// GET performs an HTTP get on the URL receiver given its
func (u URL) GET(c *http.Client) (resp *http.Response, err error) {
	return c.Get(string(u))
}

func (u URL) HTTPGet(c *http.Client) (resp *http.Response, err error) {
	return c.Get(string(u))
}

func (u URL) Parse() (*url.URL, error) {
	return url.Parse(string(u))
}

// Join joins elems onto u's path with "/" using url.JoinPath, which keeps
// u's scheme, host and query and resolves "." and ".." within the path. Each
// element may be a string, URLSegment or URLSegments and must already be
// percent-encoded. Every element in one call has the same type; use
// Join2…Join5 to mix types. It returns an error when u does not parse as a URL.
func (u URL) Join[S urlPathPart](elems ...S) (URL, error) {
	return urlJoinPath(string(u), toStrings(elems)...)
}

// Join2 is Join with two arguments, each of its own type.
func (u URL) Join2[T1, T2 urlPathPart](a T1, b T2) (URL, error) {
	return urlJoinPath(string(u), string(a), string(b))
}

// Join3 is Join with three arguments, each of its own type.
func (u URL) Join3[T1, T2, T3 urlPathPart](a T1, b T2, c T3) (URL, error) {
	return urlJoinPath(string(u), string(a), string(b), string(c))
}

// Join4 is Join with four arguments, each of its own type.
func (u URL) Join4[T1, T2, T3, T4 urlPathPart](a T1, b T2, c T3, d T4) (URL, error) {
	return urlJoinPath(string(u), string(a), string(b), string(c), string(d))
}

// Join5 is Join with five arguments, each of its own type.
func (u URL) Join5[T1, T2, T3, T4, T5 urlPathPart](a T1, b T2, c T3, d T4, e T5) (URL, error) {
	return urlJoinPath(string(u), string(a), string(b), string(c), string(d), string(e))
}

// JoinPath is another name for Join, matching the standard library's
// variadic (*url.URL).JoinPath.
func (u URL) JoinPath[S urlPathPart](elems ...S) (URL, error) {
	return u.Join(elems...)
}

// URLArgs holds ParseURL's options; nil means the defaults.
type URLArgs struct {
	// AllowOpaque accepts a URL without "//" after its scheme, such as
	// mailto:a@example.com. It also accepts localhost:3000/x, which net/url
	// reads as having the scheme localhost.
	AllowOpaque bool
}

// ParseURL returns s as a URL. net/url must be able to parse s, and s must have
// a scheme followed by "//" and a host, though a file URL needs no host. args
// can allow a URL without the "//".
//
// An error wraps ErrInvalidURL and the sentinel of the first rule s breaks:
// ErrEmpty, ErrMalformedURL, ErrMissingScheme, ErrOpaqueURL or ErrMissingHost.
// args may be nil.
func ParseURL(s string, args *URLArgs) (u URL, err error) {
	var parsed *url.URL
	var rule error

	if s == "" {
		err = newParseErr(ErrInvalidURL, ErrEmpty, s, nil)
		goto end
	}
	parsed, err = url.Parse(s)
	if err != nil {
		err = NewErr(ErrInvalidURL, ErrMalformedURL, StringKV("input", s), err)
		goto end
	}
	switch {
	case parsed.Scheme == "":
		rule = ErrMissingScheme
	case !strings.HasPrefix(s[len(parsed.Scheme):], "://"):
		if args == nil || !args.AllowOpaque {
			rule = ErrOpaqueURL
		}
	case parsed.Hostname() == "" && parsed.Scheme != "file":
		rule = ErrMissingHost
	}
	if rule != nil {
		err = newParseErr(ErrInvalidURL, rule, s, nil)
		goto end
	}
	u = URL(s)
end:
	return u, err
}
