package dt

import (
	"path"
	"strings"
)

func ParseURLSegments(s string) (uss URLSegments, err error) {
	if s == "" {
		err = NewErr(
			ErrInvalidURLSegments,
			ErrEmpty,
		)
		goto end
	}
	uss = URLSegments(s)
end:
	return uss, err
}

// URLSegments is one or more segments of a URL's path, separated by "/"
// whatever the OS.
type URLSegments string

// Base returns the last segment of uss, following path.Base's rules.
func (uss URLSegments) Base() URLSegment {
	return URLSegment(path.Base(string(uss)))
}

// Join joins uss, a and b with "/" using path.Join, which also cleans the
// result. Each argument may be a string, URLSegment or URLSegments.
func (uss URLSegments) Join[T1, T2 urlPathPart](a T1, b T2) URLSegments {
	return URLSegments(path.Join(string(uss), string(a), string(b)))
}

// Join3 is Join with three arguments.
func (uss URLSegments) Join3[T1, T2, T3 urlPathPart](a T1, b T2, c T3) URLSegments {
	return URLSegments(path.Join(string(uss), string(a), string(b), string(c)))
}

// Join4 is Join with four arguments.
func (uss URLSegments) Join4[T1, T2, T3, T4 urlPathPart](a T1, b T2, c T3, d T4) URLSegments {
	return URLSegments(path.Join(string(uss), string(a), string(b), string(c), string(d)))
}

// Join5 is Join with five arguments.
func (uss URLSegments) Join5[T1, T2, T3, T4, T5 urlPathPart](a T1, b T2, c T3, d T4, e T5) URLSegments {
	return URLSegments(path.Join(string(uss), string(a), string(b), string(c), string(d), string(e)))
}

// StrictJoin joins uss and any number of elements with "/" using path.Join.
// Every element in one call must have the same type; use Join…Join5 to mix
// types.
func (uss URLSegments) StrictJoin[S urlPathPart](elems ...S) URLSegments {
	return URLSegments(path.Join(append([]string{string(uss)}, toStrings(elems)...)...))
}

// JoinPath is another name for StrictJoin, matching the standard library's
// variadic (*url.URL).JoinPath.
func (uss URLSegments) JoinPath[S urlPathPart](elems ...S) URLSegments {
	return uss.StrictJoin(elems...)
}

//func (pss URLSegments) Split() (out []URLSegment) {
//	out = make([]URLSegment, strings.Count(string(pss), "/"))
//	for i, ps := range strings.Split(string(pss), "/") {
//		out[i] = URLSegment(ps)
//	}
//	return out
//}

func (uss URLSegments) Segments() []URLSegment {
	return uss.Split()
}

func (uss URLSegments) LastIndex(sep string) int {
	return strings.LastIndex(string(uss), sep)
}

func (uss URLSegments) Split() []URLSegment {
	return SplitSegments[URLSegment](string(uss), "/")
}

func (uss URLSegments) Segment(index int) URLSegment {
	return IndexSegments[URLSegment](string(uss), "/", index)
}

func (uss URLSegments) Slice(start, end int) []URLSegment {
	return SliceSegments[URLSegment](string(uss), "/", start, end)
}

func (uss URLSegments) SliceScalar(start, end int, sep string) URLSegment {
	return SliceSegmentsScalar[URLSegment](string(uss), sep, start, end)
}
