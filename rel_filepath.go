package dt

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// ParseRelFilepath is ParseHostRelFilepath with its defaults.
//
// Contract:
//   - Deprecated: v0.9.0
//   - RemoveAfter: v0.11.0 or 2027-07-31, whichever is later
//   - Replacement: dt.ParseHostRelFilepath
//
// Deprecated: Use ParseHostRelFilepath, or the parser for the OS the value is for.
//
//go:fix inline
func ParseRelFilepath(s string) (RelFilepath, error) {
	return ParseHostRelFilepath(s, nil)
}

// RelFilepath is the path of a file relative to some directory the context
// implies, which it never leaves: it is not empty or absolute, and has no "."
// or ".." segment. Its parsers use "/" as the separator on every OS, as git and
// io/fs do.
//
// Which names are valid in it depends on the OS, so there is a parser for each:
// ParseLinuxRelFilepath, ParseDarwinRelFilepath and ParseWindowsRelFilepath.
// ParseHostRelFilepath applies the rules of the OS the program runs on.
//
// Join and Rel use the running OS's separator and do not check their result;
// use IsLocal to check that it stays within the directory.
type RelFilepath string

func (fp RelFilepath) Dir() DirPath {
	return DirPath(filepath.Dir(string(fp)))
}
func (fp RelFilepath) Base() Filename {
	return Filename(filepath.Base(string(fp)))
}

// IsLocal reports whether fp stays within the directory it is evaluated in;
// see EntryPath.IsLocal.
func (fp RelFilepath) IsLocal() bool {
	return filepath.IsLocal(string(fp))
}

func (fp RelFilepath) ValidPath() bool {
	return fs.ValidPath(string(fp))
}

func (fp RelFilepath) Stat(fileSys ...fs.FS) (os.FileInfo, error) {
	return EntryPath(fp).Stat(fileSys...)
}

func (fp RelFilepath) ReadFile(fileSys ...fs.FS) ([]byte, error) {
	if len(fileSys) == 0 {
		return os.ReadFile(string(fp))
	}
	return fs.ReadFile(fileSys[0], string(fp))
}

func (fp RelFilepath) Rel(baseDir RelDirPath) (RelFilepath, error) {
	ps, err := filepath.Rel(string(baseDir), string(fp))
	return RelFilepath(ps), err
}
func (fp RelFilepath) Ext() FileExt {
	return FileExt(filepath.Ext(string(fp)))
}

func (fp RelFilepath) Exists() (exists bool, err error) {
	var status EntryStatus
	status, err = fp.Status()
	if err != nil {
		goto end
	}
	exists = status == IsFileEntry
end:
	return exists, err
}

func (fp RelFilepath) WriteFile(data []byte, mode os.FileMode) error {
	return os.WriteFile(string(fp), data, mode)
}

func (fp RelFilepath) HasPrefix(prefix PathSegments) bool {
	return strings.HasPrefix(string(fp), string(prefix))
}

func (fp RelFilepath) Split(sep string) (pss []PathSegment) {
	pss = make([]PathSegment, strings.Count(string(fp), sep)+1)
	for i, s := range strings.Split(string(fp), sep) {
		pss[i] = PathSegment(s)
	}
	return pss
}

func (fp RelFilepath) ToSlash(baseDir RelDirPath) RelFilepath {
	return RelFilepath(filepath.ToSlash(string(baseDir)))
}

func (fp RelFilepath) Create() (*os.File, error) {
	return os.Create(string(fp))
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
func (fp RelFilepath) Status(flags ...EntryStatusFlags) (status EntryStatus, err error) {
	return EntryPath(fp).Status(flags...)
}

func (fp RelFilepath) ErrKV() ErrKV {
	return kv{k: "rel_filepath", v: fp}
}
func (fp RelFilepath) RelPath() RelPath {
	return RelPath(string(fp))
}
