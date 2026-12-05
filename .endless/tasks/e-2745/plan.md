## Approach

Rewrite `CanWrite` in `can_write_path.go`. It keeps its signature and branches on `path.Status()`:

- **Existing directory:** unchanged. Create a temporary file in it with `CreateTemp`, then close and remove it.
- **Existing regular file:**
  1. On Windows (`runtime.GOOS == "windows"`), a file whose `Mode().Perm()` has no owner write bit has the read-only attribute set. Return `(false, nil)` without opening it.
  2. Everywhere else, and on Windows when the attribute is clear, open the file with `os.OpenFile(path, os.O_WRONLY, 0)` and close it at once. No `O_TRUNC`, no `O_CREATE`, nothing written. Success returns `(true, nil)`.
- **Missing path:** stat its parent directory (`path.Dir()`).
  - If the parent does not exist, return `false` and an error that wraps `ErrDirNotExist` and carries the parent's path.
  - Otherwise probe the parent with `CreateTemp`, as for a directory.
- **Stat error, or a socket, pipe or device:** unchanged. Return the stat error, or `ErrNotFileOrDirectory`.

The create and open probes share one classification:
- A failure that `errors.Is` matches to `fs.ErrPermission` or `syscall.EROFS` is a denial and returns `(false, nil)`.
- Any other failure is returned as the error.

Delete the dead `tmpFile == nil` check and the commented-out permission branch.

## Docs

- `CanWrite` gets a doc comment that states the contract for each case: directory, existing file, missing path with an existing parent, missing parent, denial, and other errors.
- The doc comments on `DirPath.CanWrite` and `PathSegments.CanWrite` say they delegate to that contract. `DirPath.CanWrite` has no comment today.
- The README's `CanWrite()` bullet under PathSegments ("Whether a file can be created there") changes to cover existing files.

## Tests

A new `test/can_write_test.go` in the `test/` module (`package dt_test`), table-driven, exercises `dt.CanWrite`:
- a writable existing file reports true
- a read-only existing file (chmod 0444) reports false with no error
- a missing file in a writable directory reports true
- a missing file whose parent is missing reports false, with an error matching `dt.ErrDirNotExist`
- a writable directory reports true
- a read-only directory (chmod 0555) reports false with no error

The two read-only-directory and read-only-file cases skip when the effective UID is 0. The read-only-directory case also skips on Windows, where a directory's read-only attribute does not stop creating files in it.

The existing `TestPathSegments_CanWrite` and `TestDirPath_CanWrite` stay as they are. `just test` (or `go test ./...` in `test/`) passes, and `golangci-lint` is clean.
