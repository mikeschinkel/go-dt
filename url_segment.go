package dt

import (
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

func (ps URLSegment) HasDotDotPrefix() bool {
	return EntryPath(ps).HasDotDotPrefix()
}
