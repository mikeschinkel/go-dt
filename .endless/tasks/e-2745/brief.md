## Objective

Fix go-dt's `CanWrite(EntryPath)`, which `DirPath.CanWrite` and `PathSegments.CanWrite` call, so it reports what its name says.

## What a session needs to start

- For an existing file, `CanWrite` tests whether a temporary file can be created in the file's directory, not whether the file itself can be written, so a read-only file in a writable directory reports `true`.
- When the path's parent directory does not exist, it returns an error from `CreateTemp` rather than `(false, nil)`.
- A `tmpFile == nil` check after a successful `CreateTemp` is dead code, and a commented-out permission branch remains.
- Mike, 2026-12-04, while planning E-2740: restore `PathSegments.CanWrite` there and fix `CanWrite` in its own task. He also holds that a bugfix that corrects an error is not a breaking change.

## Success criteria

- `CanWrite` on a read-only existing file reports `false`, and its contract for missing paths is documented in its doc comment and tested in the `test/` module.
