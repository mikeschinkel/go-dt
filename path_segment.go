package dt

import (
	"os"
	"path/filepath"
	"strings"
)

// PathSegment is a single component of a filesystem path.
//
// go-dt deliberately has no ParsePathSegment. Which names a filesystem accepts
// depends on the filesystem, not only the OS, so any rules go-dt chose would be
// approximate, and after v1 a parser's rules can be loosened but not tightened
// without breaking callers. To validate a segment for the current OS, use
// dtx.ParseOSPathSegment in github.com/mikeschinkel/go-dt/dtx.
type PathSegment string

func (ps PathSegment) Contains(part any) bool {
	return EntryPath(ps).Contains(part)
}

// IsLocal reports whether ps stays within the directory it is evaluated in;
// see EntryPath.IsLocal.
func (ps PathSegment) IsLocal() bool {
	return filepath.IsLocal(string(ps))
}

func (ps PathSegment) Exists() (exists bool, err error) {
	var status EntryStatus
	status, err = ps.Status()
	if err != nil {
		goto end
	}
	exists = status == IsFileEntry
end:
	return exists, err
}

func (ps PathSegment) WriteFile(data []byte, mode os.FileMode) error {
	return os.WriteFile(string(ps), data, mode)
}

// Status classifies the filesystem entry referred to by fp.
//
// It returns IsMissingEntry when the entry does not exist (err == nil).
// It returns IsEntryError for all other filesystem errors (err != nil).
// By default it follows symlinks (like os.Stat). To inspect the entry
// itself, pass DontFollowSymlinks.
//
// On platforms that don't support certain kinds (e.g., sockets/devices on
// Windows), those statuses will never be returned.
func (ps PathSegment) Status(flags ...EntryStatusFlags) (status EntryStatus, err error) {
	return EntryPath(ps).Status(flags...)
}

func (ps PathSegment) MkdirAll(mode os.FileMode) error {
	return os.MkdirAll(string(ps), mode)
}

func (ps PathSegment) TrimPrefix(prefix DirPath) PathSegment {
	return PathSegment(strings.TrimPrefix(string(ps), string(prefix)))
}

func (ps PathSegment) RelFilepath() RelFilepath {
	return RelFilepath(ps)
}

func (ps PathSegment) Match(pattern string) (matched bool, err error) {
	return filepath.Match(pattern, string(ps))
}
