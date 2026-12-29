package dt

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// ParseDirPath is ParseHostDirPath with its defaults.
//
// Contract:
//   - Deprecated: v0.9.0
//   - RemoveAfter: v0.11.0 or 2027-07-31, whichever is later
//   - Replacement: dt.ParseHostDirPath
//
// Deprecated: Use ParseHostDirPath, or the parser for the OS the value is for.
//
//go:fix inline
func ParseDirPath(s string) (DirPath, error) {
	return ParseHostDirPath(s, nil)
}

// ParseRelDirPath is ParseHostRelDirPath with its defaults.
//
// Contract:
//   - Deprecated: v0.9.0
//   - RemoveAfter: v0.11.0 or 2027-07-31, whichever is later
//   - Replacement: dt.ParseHostRelDirPath
//
// Deprecated: Use ParseHostRelDirPath, or the parser for the OS the value is for.
//
//go:fix inline
func ParseRelDirPath(s string) (RelDirPath, error) {
	return ParseHostRelDirPath(s, nil)
}

// ParseDirPaths is ParseHostDirPaths with its defaults.
//
// Contract:
//   - Deprecated: v0.9.0
//   - RemoveAfter: v0.11.0 or 2027-07-31, whichever is later
//   - Replacement: dt.ParseHostDirPaths
//
// Deprecated: Use ParseHostDirPaths, or the parser for the OS the value is for.
//
//go:fix inline
func ParseDirPaths(dirs []string) ([]DirPath, error) {
	return ParseHostDirPaths(dirs, nil)
}

func DirPathRead(dp DirPath) (des []DirEntry, err error) {
	var entries []os.DirEntry
	entries, err = dp.ReadDir()
	if err != nil {
		goto end
	}
	des = make([]DirEntry, len(entries))
	for i, entry := range entries {
		des[i] = NewDirEntry(dp, entry)
	}
end:
	return des, err
}

// IMPORTANT: Currently I explicitly do not want String() methods and want to see if casting to string will meet all needs.
//var _ fmt.Stringer = (*DirPath)(nil)

// DirPath represents an absolute or relative filesystem directory path.
//
// It provides helper methods for working with directories while preserving
// type safety and semantic clarity over raw strings.  A zero value is valid
// but does not refer to any real directory.
//
// A parsed value is not empty, may end in a separator and need not be clean.
// Which paths are valid depends on the OS, so there is a parser for each:
// ParseLinuxDirPath, ParseDarwinDirPath and ParseWindowsDirPath.
// ParseHostDirPath applies the rules of the OS the program runs on.
type DirPath string

// IMPORTANT: Currently I explicitly do not want String() methods and want to see if casting to string will meet all needs.
//func (dp DirPath) String() string {
//	return string(dp)
//}

// EnsureExists verifies that the directory exists, creating it and any missing
// parent directories as needed.
//
// If the path already exists as a directory, EnsureExists is a no-op.
// If the path exists as a file, it returns ErrPathIsFile.
// Any other filesystem error is returned as-is.
func (dp DirPath) EnsureExists(mod os.FileMode) (err error) {
	var info os.FileInfo
	info, err = os.Stat(string(dp))
	if errors.Is(err, os.ErrNotExist) {
		err = os.MkdirAll(string(dp), mod)
		if err != nil {
			goto end
		}
		info, err = os.Stat(string(dp))
	}
	if err != nil {
		goto end
	}
	if !info.IsDir() {
		err = NewErr(ErrPathIsFile)
	}
end:
	if err != nil {
		err = WithErr(err, ErrFailedToEnsureDir, dp.ErrKV())
	}
	return err
}

func (dp DirPath) DirFS() fs.FS {
	return os.DirFS(string(dp))
}

func (dp DirPath) Dir() DirPath {
	return DirPath(filepath.Dir(string(dp)))
}

func (dp DirPath) Base() PathSegment {
	return PathSegment(filepath.Base(string(dp)))
}

// Contains reports whether substr is within dp. substr may be a string or
// any go-dt path type; any other type is a compile error.
func (dp DirPath) Contains[S pathPart](substr S) bool {
	return strings.Contains(string(dp), string(substr))
}

func (dp DirPath) Clean() DirPath {
	return DirPath(filepath.Clean(string(dp)))
}

func (dp DirPath) VolumeName() VolumeName {
	return VolumeName(filepath.VolumeName(string(dp)))
}

func (dp DirPath) MkdirAll(mode os.FileMode) error {
	return os.MkdirAll(string(dp), mode)
}

func (dp DirPath) RemoveAll() error {
	return os.RemoveAll(string(dp))
}

func (dp DirPath) Chmod(mode os.FileMode) error {
	return os.Chmod(string(dp), mode)
}

func (dp DirPath) Rel(baseDir DirPath) (PathSegments, error) {
	ps, err := filepath.Rel(string(baseDir), string(dp))
	return PathSegments(ps), err
}

func (dp DirPath) ReadDir() ([]os.DirEntry, error) {
	return os.ReadDir(string(dp))
}

func (dp DirPath) Stat(fileSys ...fs.FS) (os.FileInfo, error) {
	return EntryPath(dp).Stat(fileSys...)
}

func (dp DirPath) Lstat(fileSys ...fs.FS) (os.FileInfo, error) {
	return EntryPath(dp).Lstat(fileSys...)
}

func (dp DirPath) IsAbs() bool {
	return filepath.IsAbs(string(dp))
}

func (dp DirPath) Abs() (DirPath, error) {
	dir, err := filepath.Abs(string(dp))
	return DirPath(dir), err
}

func (dp DirPath) HasPrefix(prefix DirPath) bool {
	return strings.HasPrefix(string(dp), string(prefix))
}

func (dp DirPath) HasSuffix(suffix string) bool {
	return strings.HasSuffix(string(dp), suffix)
}

func (dp DirPath) TrimPrefix(prefix DirPath) RelDirPath {
	return RelDirPath(strings.TrimPrefix(string(dp), string(prefix)))
}

func (dp DirPath) TrimSuffix(TrimSuffix string) DirPath {
	return DirPath(strings.TrimSuffix(string(dp), TrimSuffix))
}

func (dp DirPath) ToSlash() DirPath {
	return DirPath(filepath.ToSlash(string(dp)))
}

func (dp DirPath) ToLower() DirPath {
	return DirPath(strings.ToLower(string(dp)))
}

func (dp DirPath) ToUpper() DirPath {
	return DirPath(strings.ToUpper(string(dp)))
}

func (dp DirPath) EvalSymlinks() (_ DirPath, err error) {
	var path string
	path, err = filepath.EvalSymlinks(string(dp))
	return DirPath(path), err
}

func (dp DirPath) Remove() error {
	return os.Remove(string(dp))
}

func (dp DirPath) TrimSpace() DirPath {
	return DirPath(strings.TrimSpace(string(dp)))
}
