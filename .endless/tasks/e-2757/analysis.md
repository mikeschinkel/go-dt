## Why the scanner panics

`DirPath.WalkFS` yields a walk error together with a `DirEntry` built with
`NewDirEntryWithSkipDir(dp, RelPath(s.dir), ...)` and no `Entry`. The failing
item is always the directory it could not read. `DirEntry.DirPath()` checks
`IsDir()`, which is false when `Entry` is nil, so it panics. `scanDir` calls it
in both the Writer and the Logger branches.

Alternatives considered for the panic:
- Make `DirEntry.DirPath()` tolerate a nil `Entry`. Rejected: it changes an
  exported method's contract and would hide real misuse elsewhere.
- Set `Entry` on error entries. Rejected: for the root "." there is no
  `fs.DirEntry` to set.
`de.EntryPath()` yields the same path with no panic and no API change.

## ContinueOnErr (Mike chose option C)

The exported field existed but nothing read it, so `Scan` always reported
walk errors and kept going. Mike chose to honor it:
- `false` stops at the first walk error and returns it.
- `true` reports each error, keeps walking, and returns the entries along
  with all the walk errors joined.

Options not taken:
- A: keep always-continue, and have `Scan` never return walk errors.
- B: `true` continues and returns nil.

This changes behavior for callers. A caller that never set the field
(zero value `false`) used to continue past errors such as a permission-denied
directory; it now gets the first such error back. A caller that sets `true`
now gets a non-nil error alongside its entries.

Known caller: gomion's `gompkg` FindGoMods passes `ContinueOnErr` through
from its own args, and discards all results when `Scan` returns an error.
After this change, gomion with `ContinueOnErr` true returns no paths when any
directory is unreadable. That is gomion's call to make when it upgrades
go-dt; it is not part of this task.

The error leak has its own cause: `for de, err = range root.Walk()` assigns
to the named result `err`, and the error branch ends with `continue`. If the
last item yielded is an error, the loop ends with `err` still set and
`scanDir` returns it. Otherwise the next successful item resets it to nil.

## Why Expand drops `..` paths

The `..` branch calls `filepath.Dir(s)`, which returns the parent of the
*path's* last element, not the path itself:
- `../foo` gives `..`, so `foo` is dropped.
- `..` gives `.`, so the result is the current directory, not its parent.
- `..foo` (a valid file name) gives `.`.

The default branch, `Clean().Abs()`, already resolves all of these
correctly, so removing the branch is the whole fix. No other case depends on
it: `.` and `~` are matched earlier, and single-character paths have their
own branch.

## Test placement and the walk error

Mike chose mode 000 with skips on Windows and root (option A), over
injecting an `fs.FS` through new public API or through a build-tagged
export. The bug is not OS-specific, so coverage on macOS and Linux proves
the fix. GitHub's hosted runners do not run tests as root, so CI covers it.
