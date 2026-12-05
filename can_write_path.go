package dt

import (
	"errors"
	"io/fs"
	"os"
	"runtime"
	"syscall"
)

// CanWrite reports whether path can be written, following symlinks:
//
//   - An existing directory: whether a file can be created in it, tested by
//     creating and removing a temporary file there.
//   - An existing file: whether the file itself can be opened for writing,
//     tested by opening it write-only and closing it at once, without
//     truncating, creating or writing anything. On Windows a file with the
//     read-only attribute reports false without being opened.
//   - A missing path whose parent directory exists: whether a file can be
//     created in that parent, tested as for a directory.
//   - A missing path whose parent directory is missing: false, with an error
//     matching ErrDirNotExist that carries the parent's path.
//
// A test that fails because permission is denied or the filesystem is
// read-only is an answer, not an error: CanWrite returns (false, nil). Any
// other failure, including one to stat path, is returned as the error, and an
// entry that is neither a file nor a directory returns an error matching
// ErrNotFileOrDirectory. A relative path resolves against the current working
// directory.
func CanWrite(path EntryPath) (canWrite bool, err error) {
	var status EntryStatus
	var dir DirPath

	status, err = path.Status()
	if err != nil {
		goto end
	}

	switch status {
	case IsDirEntry:
		canWrite, err = canCreateIn(DirPath(path))
	case IsFileEntry:
		canWrite, err = canOpenForWrite(path)
	case IsMissingEntry:
		dir = path.Dir()
		status, err = dir.Status()
		if err != nil {
			goto end
		}
		if status == IsMissingEntry {
			err = NewErr(ErrDirNotExist, "dir", dir)
			goto end
		}
		canWrite, err = canCreateIn(dir)
	default:
		//goland:noinspection GoDfaErrorMayBeNotNil
		err = WithErr(
			ErrNotFileOrDirectory,
			"entry_type", status.String(),
		)
	}
end:
	return canWrite, err
}

// canCreateIn reports whether a file can be created in dir by creating a
// temporary file there and removing it.
func canCreateIn(dir DirPath) (canWrite bool, err error) {
	var tmpFile *os.File

	tmpFile, err = CreateTemp(dir, ".canwrite-*")
	if err != nil {
		err = denialAsNoError(err)
		goto end
	}
	CloseOrLog(tmpFile)
	LogOnErrFunc(func() error { return os.Remove(tmpFile.Name()) })
	canWrite = true
end:
	return canWrite, err
}

// canOpenForWrite reports whether the existing file at path can be opened for
// writing. It opens the file write-only without truncating or creating it, and
// closes it at once.
func canOpenForWrite(path EntryPath) (canWrite bool, err error) {
	var info os.FileInfo
	var file *os.File

	if runtime.GOOS == "windows" {
		// Go maps the read-only attribute to a mode without write bits, and
		// that attribute stops every writer, administrators included.
		info, err = os.Stat(string(path))
		if err != nil {
			goto end
		}
		if info.Mode().Perm()&0o200 == 0 {
			goto end
		}
	}

	file, err = os.OpenFile(string(path), os.O_WRONLY, 0)
	if err != nil {
		err = denialAsNoError(err)
		goto end
	}
	CloseOrLog(file)
	canWrite = true
end:
	return canWrite, err
}

// denialAsNoError returns nil when err means permission was denied or the
// filesystem is read-only, the answers "cannot write", and err otherwise.
func denialAsNoError(err error) error {
	if errors.Is(err, fs.ErrPermission) || errors.Is(err, syscall.EROFS) {
		err = nil
	}
	return err
}
