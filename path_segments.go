package dt

import (
	"os"
	"path/filepath"
	"strings"
)

// PathSegments is one or more path segments for a filesystem path
type PathSegments string

// RelDirPath is another name for PathSegments, for a value that is the path of
// a directory relative to some directory the context implies. A parsed value
// never leaves that directory: it is not empty or absolute, and has no ".."
// segment. "." alone means the directory itself. The parsers use "/" as the
// separator on every OS.
//
// Which names are valid in it depends on the OS, so there is a parser for each:
// ParseLinuxRelDirPath, ParseDarwinRelDirPath and ParseWindowsRelDirPath.
// ParseHostRelDirPath applies the rules of the OS the program runs on.
type RelDirPath = PathSegments

// Base returns the last segment of pss, as filepath.Base does: trailing
// separators are dropped first, an empty pss yields ".", and a pss of only
// separators yields a single separator.
func (pss PathSegments) Base() PathSegment {
	return PathSegment(filepath.Base(string(pss)))
}

// CanWrite reports whether pss can be written, under CanWrite's contract: an
// existing file is tested by opening it for writing, and a directory or a
// missing path by whether a file can be created there. A relative pss is
// resolved against the current working directory.
func (pss PathSegments) CanWrite() (bool, error) {
	return CanWrite(EntryPath(pss))
}

// IsLocal reports whether pss stays within the directory it is evaluated in;
// see EntryPath.IsLocal.
func (pss PathSegments) IsLocal() bool {
	return filepath.IsLocal(string(pss))
}

// Split returns all segments of the path separated by the OS separator as a slice of PathSegment.
func (pss PathSegments) Split() []PathSegment {
	return SplitSegments[PathSegment](string(pss), string(filepath.Separator))
}

// Segments returns all segments of the path, same as Split.
func (pss PathSegments) Segments() []PathSegment {
	return pss.Split()
}

// Segment returns the segment at the given index in the path.
// Returns empty PathSegment if index is out of bounds or negative.
func (pss PathSegments) Segment(index int) PathSegment {
	return IndexSegments[PathSegment](string(pss), string(filepath.Separator), index)
}

// Slice returns segments from start (inclusive) to end (exclusive),
// similar to string[start:end] slicing.
func (pss PathSegments) Slice(start, end int) []PathSegment {
	return SliceSegments[PathSegment](string(pss), string(filepath.Separator), start, end)
}

// SliceScalar returns a scalar (joined) value of segments from start (inclusive) to end (exclusive),
// similar to string[start:end] slicing but returns a joined string using the OS separator.
// Supports -1 for end to mean "to the last segment".
func (pss PathSegments) SliceScalar(start, end int) PathSegments {
	return PathSegments(SliceSegmentsScalar[PathSegment](string(pss), string(filepath.Separator), start, end))
}

func (pss PathSegments) LastIndex(sep string) int {
	return strings.LastIndex(string(pss), sep)
}

func (pss PathSegments) ToSlash() PathSegments {
	return PathSegments(filepath.ToSlash(string(pss)))
}

func (pss PathSegments) FromSlash() PathSegments {
	return PathSegments(filepath.FromSlash(string(pss)))
}

func (pss PathSegments) ToLower() PathSegments {
	return PathSegments(strings.ToLower(string(pss)))
}

func (pss PathSegments) ToUpper() PathSegments {
	return PathSegments(strings.ToUpper(string(pss)))
}

func (pss PathSegments) HasPrefix(prefix PathSegments) bool {
	return strings.HasPrefix(string(pss), string(prefix))
}

func (pss PathSegments) HasSuffix(suffix string) bool {
	return strings.HasSuffix(string(pss), suffix)
}

func (pss PathSegments) TrimPrefix(prefix PathSegments) PathSegments {
	return PathSegments(strings.TrimPrefix(string(pss), string(prefix)))
}

func (pss PathSegments) TrimSuffix(TrimSuffix string) PathSegments {
	return PathSegments(strings.TrimSuffix(string(pss), TrimSuffix))
}

func (pss PathSegments) TrimSpace() PathSegments {
	return PathSegments(strings.TrimSpace(string(pss)))
}

func ParentPath() PathSegments {
	return PathSegments(".." + string(filepath.Separator))
}

//===[Enhancements]===

// Normalize returns a consistent format given different inputs when represent the same path
func (pss PathSegments) Normalize() PathSegments {
	if len(pss) >= 2 && pss[:2] == "."+PathSegments(os.PathSeparator) {
		pss = pss[2:]
	}
	return pss
}

// Contains reports whether substr is within pss. substr may be a string or
// any go-dt path type; any other type is a compile error.
func (pss PathSegments) Contains[S pathPart](substr S) bool {
	return strings.Contains(string(pss), string(substr))
}

func (pss PathSegments) ErrKV() ErrKV {
	return kv{k: "rel_dirpath", v: pss}
}
