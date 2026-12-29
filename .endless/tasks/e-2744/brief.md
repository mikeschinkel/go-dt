## Objective

Remove `ParsePathSegments` and `ParseRelDirPath` from go-dt in v0.9.0.

## What a session needs to start

- Mike, 2026-12-28, decided to remove both rather than give them rules.
- Neither function validates anything. `ParsePathSegments` in `dir_path.go` is a `// TODO: Add validation` that returns its input and a nil error, and `ParseRelDirPath` only calls it.
- Across Mike's projects, `ParsePathSegments` has no callers. `ParseRelDirPath` has one, in gomion's `gommod/gompkg/commit_plan.go` (`ParseModulePath`), whose error branch can never run. It stops compiling when gomion moves to go-dt v0.9.0.
- One set of rules cannot be right for every OS. E-2753 added a segment parser for each OS (`ParseLinuxPathSegment`, `ParseDarwinPathSegment`, `ParseWindowsPathSegment`) and deleted `dtx.ParseOSPathSegment`. Per-OS parsers for multi-segment paths can be added later without breaking callers.
- v0.9.0 already breaks the public API, so removing them there avoids another breaking release.
- The types `PathSegments` and `RelDirPath` stay. So does the sentinel `ErrInvalidRelDirPath`, which gomion uses.
- The fuzz test `FuzzParsePathSegments` in `test/fuzz_test.go`, also registered in `test/corpus_test.go`, tests E-2753's per-OS parsers, not this function. Its name misleads.

## Success criteria

- go-dt exports neither `ParsePathSegments` nor `ParseRelDirPath`, and the reason is recorded.
- `FuzzParsePathSegments` has a name that says it tests the per-OS segment parsers, and it still runs with the corpus tests.
- A gomion task exists to replace its `ParseRelDirPath` call when it moves to go-dt v0.9.0.
- The v0.9.0 release notes can list both removals with what callers use instead.
