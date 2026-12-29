package dt

import (
	"os"
	"path/filepath"
	"strings"
)

// PathSegment is one name in a filesystem path. It is not empty and holds no
// separator.
//
// Which names are valid depends on the OS, so there is a parser for each:
// ParseLinuxPathSegment, ParseDarwinPathSegment and ParseWindowsPathSegment.
// ParseHostPathSegment applies the rules of the OS the program runs on.
type PathSegment string

// Contains reports whether substr is within ps. substr may be a string or
// any go-dt path type; any other type is a compile error.
func (ps PathSegment) Contains[S pathPart](substr S) bool {
	return strings.Contains(string(ps), string(substr))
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
