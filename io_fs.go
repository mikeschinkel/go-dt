package dt

import (
	"io/fs"
)

func FSReadFile(fileSys fs.FS, fp Filepath) ([]byte, error) {
	return fs.ReadFile(fileSys, string(fp))
}

// FSStat returns the fs.FileInfo for entry in fileSys, as fs.Stat does. It
// accepts a string or any go-dt path type; for a single value, the Stat method
// on that type, given fileSys, does the same.
func FSStat[T pathPart](fileSys fs.FS, entry T) (fs.FileInfo, error) {
	return fs.Stat(fileSys, string(entry))
}
func FSStatFile(fileSys fs.FS, fp Filepath) (fs.FileInfo, error) {
	return FSStat(fileSys, fp)
}
func FSStatDir(fileSys fs.FS, dp DirPath) (fs.FileInfo, error) {
	return FSStat(fileSys, dp)
}
