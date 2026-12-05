package dt

import (
	"net/http"
	"net/url"
)

// URL is a string that contains a syntactically valid Uniform Resource Locator
// A valid URL would be parsed without error by net/url.URL.Parse().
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

func ParseURL(s string) (u URL, err error) {
	// TODO Add some validation here
	//  This needs to handle git@hithub.com:org/repo.git as well as http(s)://
	//  Do we need a dt.HTTPURL for http(s) specific URLs?
	u = URL(s)
	return u, err
}
