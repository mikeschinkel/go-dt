## Objective

Make go-dt's URL types use slash-separated path rules on every OS instead of the OS's filesystem rules.

## What a session needs to start

- `URLSegments.Base()` calls `filepath.Base`, and `URLSegment.Contains()` calls `EntryPath(ps).Contains`, so on Windows they treat `\` as a separator in URL paths. On Unix they already behave like `path.Base`.
- Found while planning E-2740: commit 7e9f6fb created `URLSegment` and `URLSegments` by copying the old `PathSegments` code, which used `filepath`.
- Mike, 2026-12-04: a bugfix that corrects an error is not a breaking change, because code that depended on the error had a bug.

## Success criteria

- No method of `URL`, `URLSegment` or `URLSegments` calls `path/filepath` or converts to a filesystem path type.
