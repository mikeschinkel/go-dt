## Approach

### DirPathScanner (dtx/dir_path_scanner.go)

- In `scanDir`, stop calling `de.DirPath()` on the entry that arrives with a
  walk error. `WalkFS` yields that entry with no `Entry`, so `DirPath()`
  panics. Use `de.EntryPath()`, which joins `Root` and `Rel` and never panics.
  Leave `dt.DirEntry.DirPath()` as it is.
- Give `ContinueOnErr` its meaning:
  - `false` (the zero value): at the first walk error, `scanDir` stops and
    returns that error, wrapped with the path of the entry that failed. It
    writes nothing to the Writer or Logger for it, since the caller gets the
    error back.
  - `true`: `scanDir` reports each walk error to the Writer and Logger, if
    set, and keeps walking. At the end it returns the entries it collected
    plus every walk error, combined with `CombineErrs`.
- Stop the range loop's `err` from leaking. Today `for de, err = range`
  returns a walk error only when the last item walked failed. Each walk
  error is now handled as above, and the loop variable is not what
  `scanDir` returns.
- In `NewDirPathScanner`, copy `args.Logger` into the scanner. Today the
  constructor drops it.
- Add doc comments to `DirPathScanner` and `ContinueOnErr` describing both
  modes, including what `Scan` returns in each.

### EntryPath.Expand (entry_path_ext.go)

- Remove the `case s[:2] == ".."` branch, which returned the absolute form
  of `filepath.Dir(s)`. Paths starting with `..` (`..`, `../foo`,
  `..\foo` on Windows, `..foo`) then fall through to the default branch,
  `EntryPath(s).Clean().Abs()`, like any other relative path.
  `DirPath.Expand`, `Filepath.Expand` and `DirPath.Normalize` delegate to
  `EntryPath.Expand`, so they are fixed with it.

### Tests

Tests go in the test modules, as external tests of the exported API
(ED-1650), not in the in-package files that E-2562 is moving.

- `test/` (root module): a table-driven `EntryPath.Expand` test covering
  `..`, `../foo`, `../../a/b`, `..foo` and, on Windows, `..\foo`. Each
  expected value is computed from `os.Getwd()` with `filepath.Join`, so the
  test is right on every OS. One `DirPath.Expand` case shows the delegate is
  fixed too.
- `dtx/test/`: scanner tests over a `t.TempDir()` tree with one
  subdirectory set to mode 000 (and restored in `t.Cleanup` so the temp dir
  can be removed). They skip on Windows, where mode 000 does not block
  reading a directory, and when running as root, which can read it anyway.
  - With a Writer and a Logger set and `ContinueOnErr: true`, `Scan` does
    not panic, the Writer gets one error line naming the unreadable
    directory, the entries from the readable directories are returned, and
    the returned error is non-nil.
  - With `ContinueOnErr: false`, `Scan` returns an error naming the
    unreadable directory and writes no error line.
  - A tree with no unreadable directory returns a nil error in both modes.
- Each new test fails on main before the fix and passes after it.

### Baseline

Check go-dt against the go-pkgs baseline (Go 1.27, golangci-lint v2.15.0 or
later, the Release workflow's `':(exclude).endless'` pathspec, `/bin/` and
Endless's per-checkout files gitignored) and fix whatever is missing.

`just test` and `just lint` pass.
