package dtx

import (
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/mikeschinkel/go-dt"
)

type URLPathSegment dt.PathSegment

func (s URLPathSegment) String() string { return string(s) }

// ParseURLPathSegment parses a string to return s RFC 3986 URL path segment
// Requirements (simple & practical): - non-empty - no '/' (segment only) - must
// be valid percent-encoding (PathUnescape succeeds) - length ≤ 255 runes
// (conservative)
func ParseURLPathSegment(s string) (ps URLPathSegment, err error) {
	if s == "" {
		err = dt.NewErr(dt.ErrEmpty)
		goto end
	}
	if strings.Contains(s, "/") {
		err = dt.NewErr(dt.ErrContainsSlash)
		goto end
	}
	_, err = url.PathUnescape(s)
	if err != nil {
		err = dt.NewErr(dt.ErrInvalidPercentEncoding)
		goto end
	}
	{
		n := utf8.RuneCountInString(s)
		if n > 255 {
			err = dt.NewErr(
				dt.ErrTooLong,
				"length", n,
			)
			goto end
		}
	}
	ps = URLPathSegment(s)
end:
	if err != nil {
		err = dt.WithErr(err,
			dt.ErrInvalidPathSegment,
		)
	}
	return ps, err
}
