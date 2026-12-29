## Objective

In go-dt v0.9.0, make each parser enforce what its type means, and remove the two parsers that will not get rules. One cause runs through all of it: go-dt parsers return typed values they have not checked.

## What a session needs to start

- Mike, 2026-12-28, asked for the fewest tasks for these issues, citing ED-1550, all aimed at v0.9.0. So they share this task, which already blocked the release.
- E-2753 set the pattern: `ParseLinuxPathSegment`, `ParseDarwinPathSegment` and `ParseWindowsPathSegment` in `path_segment_parse.go`, each with its own args struct. The README's Design Rules section holds the rules agreed with Mike: a value cannot say which OS it is for, so the developer chooses the rules, and nothing assumes the host's OS.
- E-2751's outcome gives a proposed definition, the callers and an open question for most of these types. Mike has not yet settled those questions.
- v0.9.0 already breaks the public API. Stricter parsers break callers too, so they belong in the same release.

### Remove (decided by Mike, 2026-12-28)

- `ParsePathSegments` in `dir_path.go` returns its input and a nil error, and `ParseRelDirPath` only calls it. Across Mike's projects the first has no callers. The second has one, `ParseModulePath` in gomion's `gommod/gompkg/commit_plan.go`, whose error branch can never run and which stops compiling at v0.9.0.
- The types `PathSegments` and `RelDirPath` stay, and so does the sentinel `ErrInvalidRelDirPath`, which gomion uses. Per-OS parsers for them can be added later without breaking callers.
- The fuzz test `FuzzParsePathSegments` in `test/fuzz_test.go`, also registered in `test/corpus_test.go`, tests E-2753's per-OS parsers. Its name misleads.

### Rules that depend on the OS

- **Filename:** has no parser, though README.md shows `dt.ParseFilename`. A filename is one path segment. Proposed to Mike: per-OS parsers built on the segment parsers that always refuse `.` and `..`.
- **RelFilepath:** `ParseRelFilepath` uses `fs.ValidPath`, which treats only `/` as a separator, so it accepts `a\..\..\x`, a path that escapes its base on Windows. Found by reading the code, not by a run on Windows. Open: does the type store `/` or the OS separator?
- **Filepath, DirPath, EntryPath:** `ParseFilepath` accepts anything; the other two refuse only an empty string and expand `~`. Checking each segment per OS would help, but Windows drives, UNC paths and `\\?\` paths need rules of their own.

### Rules that are the same on every OS

- **URLSegment:** `ParseURLSegment` accepts `a/b`, though the type means one segment. The stricter `dtx.ParseURLPathSegment` has no callers.
- **URL:** `ParseURL` accepts anything. Open: does git's `git@host:org/repo.git` form belong in this type?
- **Identifier:** `ParseIdentifier` refuses only an empty string. Open: what counts as an identifier?

## Success criteria

- Each type above has a parser that enforces rules stated in its doc comment, with tests in the `test/` module, or Mike has decided to leave it as it is and the plan records why.
- go-dt exports neither `ParsePathSegments` nor `ParseRelDirPath`, and the reason is recorded.
- The fuzz test's name says it tests the per-OS segment parsers, and it still runs with the corpus tests.
- README.md shows only parsers that exist.
- Callers in Mike's other projects that the changes break are known, including gomion's `ParseRelDirPath` call.
- The v0.9.0 release notes can list each removed or stricter parser with what callers do instead.
