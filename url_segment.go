package dt

import (
	"path"
	"strings"
)

// URLSegment is a segment of a URL's path. It always uses "/" as its
// separator, whatever the OS.
type URLSegment string

func ParseURLSegment(s string) (uss URLSegment, err error) {
	if s == "" {
		err = NewErr(
			ErrInvalidURLSegment,
			ErrEmpty,
		)
		goto end
	}
	uss = URLSegment(s)
end:
	return uss, err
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
