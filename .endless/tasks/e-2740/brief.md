## Objective

Decide which of the go-dt APIs that commit 7e9f6fb (2025-12-09, "feat: Add URL types, segments API, and walking") removed should come back, restore them, and ship them in a go-dt release that go-fsfix's next release and gomion can require. The release task E-2747 tags it.

## What a session needs to start

- 7e9f6fb removed four exported APIs. Its message doesn't mention any of them: `ParsePathSegment`, `PathSegments.Base`, `PathSegments.CanWrite` and `PathSegments.HasDotDotPrefix`. Every go-dt tag from v0.4.0 through v0.8.0 lacks all four.
- Mike, 2026-12-04: he doesn't remember asking for the removal. Commits of that period were irregular, so their dates and order don't show when the work happened.
- Mike, 2026-12-04, during planning: path "escape" checks move to `IsLocal()` (calling `filepath.IsLocal`), and `HasDotDotPrefix` and `PathSegments.Escapes` are removed rather than restored. go-fsfix v0.2.2 compiling against the new go-dt no longer matters.
- go-fsfix main calls `dt.EntryPath(rel).HasDotDotPrefix()`; a separate go-fsfix task switches it to `!rel.IsLocal()` and releases it for gomion (E-2678).

## Success criteria

- The work lands on main and ships in the release task E-2747 (v0.9.0, since the removals break the API).
- go-fsfix main compiles against the landed go-dt (`go vet ./...`) once its one `HasDotDotPrefix` call is switched to `!rel.IsLocal()`.
- Each of the four APIs is either restored or recorded as deliberately dropped, with the reason.
