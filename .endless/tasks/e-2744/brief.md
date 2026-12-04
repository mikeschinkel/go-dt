## Objective

Decide whether go-dt keeps `ParsePathSegments` and, if it does, what it rejects; then make it so.

## What a session needs to start

- `ParsePathSegments` (and `ParseRelDirPath`, which calls it) does no validation; its body carries a `// TODO: Add validation`.
- Mike, 2026-12-04, while planning E-2740: the singular `ParsePathSegment` was dropped from go-dt rather than restored. Nothing called it, nothing needed it, and after v1 a parser's rules can only be loosened without breaking callers; leaving it out costs nothing and adding it later breaks nobody. `dtx.ParseOSPathSegment` remains for callers who need a segment parser. The same question applies to the plural.
- The rules that hold on every OS and filesystem are few: a segment is non-empty and holds no `/`, OS separator or NUL. Name length limits and reserved names depend on the filesystem, not only the OS.

## Success criteria

- `ParsePathSegments` is either removed, with the reason recorded, or validates by rules documented in its doc comment, with tests in the `test/` module.
