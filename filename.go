package dt

import (
	"io/fs"
	"os"
	"path/filepath"
)

// Filename is one path segment that names a file, with its extension if it has
// one. It holds no separator and is not empty, "." or "..".
//
// Which other names are valid depends on the OS, so there is a parser for each:
// ParseLinuxFilename, ParseDarwinFilename and ParseWindowsFilename.
// ParseHostFilename applies the rules of the OS the program runs on.
type Filename string

func (fn Filename) Ext() FileExt {
	return FileExt(filepath.Ext(string(fn)))
}

func (fn Filename) ReadFile(fileSys ...fs.FS) ([]byte, error) {
	if len(fileSys) == 0 {
		return os.ReadFile(string(fn))
	}
	return fs.ReadFile(fileSys[0], string(fn))
}

func (fn Filename) OpenFile(flag int, mode os.FileMode) (*os.File, error) {
	return os.OpenFile(string(fn), flag, mode)
}
