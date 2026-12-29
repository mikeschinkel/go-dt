package dt

import (
	"path"
	"strings"
)

// URLSegment is exactly one segment of a URL's path, already percent-encoded.
// It is not empty and holds no "/". ParseURLSegment states its rules.
type URLSegment string

// URLSegmentArgs holds ParseURLSegment's options; nil means the defaults.
type URLSegmentArgs struct {
	// AllowDotSegments accepts "." and "..", which joining resolves, so that
	// ".." removes the segment before it.
	AllowDotSegments bool
}

// ParseURLSegment returns s as a URLSegment. s must be non-empty and hold only
// the characters RFC 3986 allows in a path segment: ASCII letters and digits,
// any of -._~!$&'()*+,;=:@ and "%" followed by two hex digits. "." and "..",
// also when written with %2e, are refused unless args allows them.
//
// An error wraps ErrInvalidURLSegment and the sentinel of the first rule s
// breaks. args may be nil.
func ParseURLSegment(s string, args *URLSegmentArgs) (us URLSegment, err error) {
	kvs, rule := checkURLSegment(s, args != nil && args.AllowDotSegments)
	if rule != nil {
		err = newParseErr(ErrInvalidURLSegment, rule, s, kvs)
		goto end
	}
	us = URLSegment(s)
end:
	return us, err
}

// checkURLSegment returns the sentinel of the first rule s breaks as one URL
// path segment, with metadata about it, or a nil rule when s passes them all.
func checkURLSegment(s string, allowDots bool) (kvs []ErrKV, rule error) {
	if s == "" {
		rule = ErrEmpty
		goto end
	}
	for i := 0; i < len(s); i++ {
		switch {
		case isURLSegmentByte(s[i]):
			continue
		case s[i] == '%' && i+2 < len(s) && isHexDigit(s[i+1]) && isHexDigit(s[i+2]):
			i += 2
			continue
		case s[i] == '%':
			rule = ErrInvalidPercentEncoding
		case s[i] == '/':
			rule = ErrContainsSlash
		default:
			rule = ErrInvalidCharacter
		}
		kvs = []ErrKV{IntKV("position", i)}
		goto end
	}
	if !allowDots && isURLDotSegment(s) {
		rule = ErrDotSegment
	}
end:
	return kvs, rule
}

// isURLSegmentByte reports whether RFC 3986 allows c, unencoded, in a path
// segment.
func isURLSegmentByte(c byte) bool {
	switch {
	case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z', '0' <= c && c <= '9':
		return true
	}
	return strings.IndexByte("-._~!$&'()*+,;=:@", c) >= 0
}

// isURLDotSegment reports whether s is "." or "..", with each period plain or
// percent-encoded, which browsers treat alike.
func isURLDotSegment(s string) bool {
	s = strings.ReplaceAll(strings.ToLower(s), "%2e", ".")
	return s == "." || s == ".."
}

// Contains reports whether substr is within us. It accepts a string,
// URLSegment or URLSegments without a cast; any other type, such as a
// filesystem path type, is a compile error.
func (us URLSegment) Contains[S urlPathPart](substr S) bool {
	return strings.Contains(string(us), string(substr))
}

// JoinURLSegments joins us and elems with "/" using path.Join, whatever the OS,
// which also cleans the result. Each element may be a string, URLSegment or
// URLSegments. Every element in one call has the same type; use
// JoinURLSegments2…JoinURLSegments5 to mix types.
func (us URLSegment) JoinURLSegments[S urlPathPart](elems ...S) URLSegments {
	return URLSegments(path.Join(append([]string{string(us)}, toStrings(elems)...)...))
}

// JoinURLSegments2 is JoinURLSegments with two arguments, each of its own type.
func (us URLSegment) JoinURLSegments2[T1, T2 urlPathPart](a T1, b T2) URLSegments {
	return URLSegments(path.Join(string(us), string(a), string(b)))
}

// JoinURLSegments3 is JoinURLSegments with three arguments, each of its own type.
func (us URLSegment) JoinURLSegments3[T1, T2, T3 urlPathPart](a T1, b T2, c T3) URLSegments {
	return URLSegments(path.Join(string(us), string(a), string(b), string(c)))
}

// JoinURLSegments4 is JoinURLSegments with four arguments, each of its own type.
func (us URLSegment) JoinURLSegments4[T1, T2, T3, T4 urlPathPart](a T1, b T2, c T3, d T4) URLSegments {
	return URLSegments(path.Join(string(us), string(a), string(b), string(c), string(d)))
}

// JoinURLSegments5 is JoinURLSegments with five arguments, each of its own type.
func (us URLSegment) JoinURLSegments5[T1, T2, T3, T4, T5 urlPathPart](a T1, b T2, c T3, d T4, e T5) URLSegments {
	return URLSegments(path.Join(string(us), string(a), string(b), string(c), string(d), string(e)))
}
