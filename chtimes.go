package dt

import (
	"os"
	"time"
)

// Chtimes changes the access and modification times of the entry at path, as
// os.Chtimes does. It accepts a string or any go-dt path type; for a single
// value, the Chtimes method on that type does the same.
func Chtimes[T pathPart](path T, atime time.Time, mtime time.Time) error {
	return os.Chtimes(string(path), atime, mtime)
}
func ChangeFileTimes(fp Filepath, atime time.Time, mtime time.Time) error {
	return Chtimes(fp, atime, mtime)
}
func ChangeDirTimes(dp DirPath, atime time.Time, mtime time.Time) error {
	return Chtimes(dp, atime, mtime)
}

// Chtimes changes the access and modification times of the entry at ep, as
// os.Chtimes does.
func (ep EntryPath) Chtimes(atime, mtime time.Time) error {
	return Chtimes(ep, atime, mtime)
}

// Chtimes changes the access and modification times of the directory at dp,
// as os.Chtimes does.
func (dp DirPath) Chtimes(atime, mtime time.Time) error {
	return Chtimes(dp, atime, mtime)
}

// Chtimes changes the access and modification times of the file at fp, as
// os.Chtimes does.
func (fp Filepath) Chtimes(atime, mtime time.Time) error {
	return Chtimes(fp, atime, mtime)
}

// Chtimes changes the access and modification times of the entry at rp,
// relative to the working directory, as os.Chtimes does.
func (rp RelPath) Chtimes(atime, mtime time.Time) error {
	return Chtimes(rp, atime, mtime)
}

// Chtimes changes the access and modification times of the file at fp,
// relative to the working directory, as os.Chtimes does.
func (fp RelFilepath) Chtimes(atime, mtime time.Time) error {
	return Chtimes(fp, atime, mtime)
}
