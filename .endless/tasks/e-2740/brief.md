## Objective

Decide which of the go-dt APIs that commit 7e9f6fb (2025-12-09, "feat: Add URL types, segments API, and walking") removed should come back, restore them, and tag a go-dt release, so that go-fsfix v0.2.2 compiles against the newest go-dt again.

## What a session needs to start

- 7e9f6fb removed four exported APIs. Its message doesn't mention any of them, and none moved elsewhere: `ParsePathSegment`, `PathSegments.Base`, `PathSegments.CanWrite` and `PathSegments.HasDotDotPrefix`. Every go-dt tag from v0.4.0 through v0.8.0 lacks all four.
- Mike, 2026-12-04: he doesn't remember asking for the removal. The commits of that period were partly periodic auto-commits across dependencies made during gomion work, so they could be accidental or a deliberate architectural cleanup. Investigate which before restoring anything.
- The later checkpoint 855dc2a (2025-12-27) only moved EntryPath's Status, Join, EnsureTrailSep, HasDotDotPrefix and Expand into entry_path_ext.go. Nothing was lost there.
- Known breakage: go-fsfix v0.2.2 (`root_fixture.go`) calls `rel.HasDotDotPrefix()` on the `PathSegments` that `DirPath.Rel` returns, so it fails to compile with go-dt v0.8.0. go-fsfix's untagged main works around this with `dt.EntryPath(rel).HasDotDotPrefix()`.
- gomion (E-2678) is moving to require go-pkgs by published version, and four of its test modules need go-fsfix. Mike chose to fix go-dt and tag it rather than require go-fsfix at a pseudo-version.

## Success criteria

- A go-dt tag exists on origin with which go-fsfix v0.2.2 compiles: `GOWORK=off go vet ./...` in a module requiring both.
- Each of the four APIs is either restored or recorded as deliberately dropped, with the reason.
