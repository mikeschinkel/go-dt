package dt

import (
	"os"
)

// Stat returns the os.FileInfo for entry, as os.Stat does. It accepts a string
// or any go-dt path type; for a single value, the Stat method on that type
// does the same.
func Stat[T pathPart](entry T) (os.FileInfo, error) {
	return os.Stat(string(entry))
}
func StatFile(fp Filepath) (os.FileInfo, error) {
	return Stat(fp)
}
func StatDir(dp DirPath) (os.FileInfo, error) {
	return Stat(dp)
}
