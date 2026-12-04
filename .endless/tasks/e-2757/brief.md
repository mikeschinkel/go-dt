## Objective
Fix two go-dt bugs that affect every OS and that no test catches today.

## What a session needs to start
- `dtx.DirPathScanner.scanDir` calls `de.DirPath()` on the entry that comes with a walk error, whenever a Writer or Logger is set. `DirPath()` panics unless the entry is a directory, and an error entry has no Entry, so any walk error panics instead of being reported.
- `dt.EntryPath.Expand`, for a path starting with `..`, returns the absolute form of `filepath.Dir` of the path. So `../foo` becomes the absolute form of `..` and drops `foo`, and `..foo` becomes the current directory.
- Both were found while planning the go-dt Windows test task; on Windows the WalkFS bug that task fixes made the scanner panic easy to hit.

## Success criteria
- Each bug has a test that fails before the fix and passes after it.
