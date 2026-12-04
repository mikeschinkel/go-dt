# E-2740 plan: restore PathSegments.Base and CanWrite, replace dot-dot checks with IsLocal, tag go-dt v0.9.0

## Approach

All code changes are in go-dt's root module. dtx, appinfo and dtglob call none of the removed methods, so they are not changed or released.

### Restore on PathSegments (path_segments.go)

- `func (pss PathSegments) Base() PathSegment` returns `PathSegment(filepath.Base(string(pss)))`, matching `EntryPath.Base`, `DirPath.Base` and `RelPath.Base`.
- `func (pss PathSegments) CanWrite() (bool, error)` returns `CanWrite(EntryPath(pss))`, matching `DirPath.CanWrite`. The known faults in the shared `CanWrite` function are E-2745's, not this task's.
- Both get doc comments. `CanWrite`'s says that a relative value is resolved against the current working directory.

### Add IsLocal

Add `IsLocal() bool` to every filesystem path type that can hold a relative value: `PathSegment`, `PathSegments`, `RelPath`, `RelFilepath`, `EntryPath`, `DirPath` and `Filepath`. Each one returns `filepath.IsLocal(string(x))`. The doc comment states the standard library's contract: lexical only; false for empty, absolute, or anything that leads outside the directory it is evaluated in; and on Windows, false for reserved device names. `TildeDirPath`, `TildeFilepath`, `TildeEntryPath` and the URL types get no `IsLocal`: a tilde path is relative to the home directory, and URL paths do not follow OS path rules.

### Remove

- `HasDotDotPrefix()` from `EntryPath` (entry_path_ext.go), `DirPath` (dir_path_ext.go), `Filepath` (filepath_ext.go), `PathSegment` (path_segment.go) and `URLSegment` (url_segment.go). Nothing replaces it on `URLSegment`.
- `PathSegments.Escapes()` (path_segments.go). `ParentPath()` stays, since it is exported in its own right.
- `TestDirPath_HasDotDotPrefix` from dir_path_test.go. E-2562 is moving that file into `test/`; whichever task lands second rebases over the other.

`ParsePathSegment` is not restored.

### Tests

Table-driven tests in the root `test/` module (external, against the exported API):
- `IsLocal` on each of the seven types. Cases include `""`, `"."`, `"a"`, `"a/b"`, `".."`, `"../a"`, `"a/../.."`, `"./../x"`, `"a/../b"` and an absolute path. On Windows, also `"NUL"` and a drive-letter path, built with `filepath.FromSlash` so separators match the OS.
- `PathSegments.Base` on a multi-segment, a single-segment and an empty value.
- `PathSegments.CanWrite` on a writable temporary directory, using go-fsfix.

### README

- Document `IsLocal()` in the `EntryPath` and `PathSegments` sections, and say that the other filesystem path types have it too.
- Replace the `EntryPath` list's `HasDotDotPrefix()` line with `IsLocal()`.
- Add `Base()` and `CanWrite()` to the `PathSegments` method list.
- Correct the `CanWrite` signature under Utility Functions from `dt.Filepath` to `dt.EntryPath`.

### Decisions

Record two Endless decisions in go-dt, both Mike's from planning on 2026-12-04:
1. Path locality is asked with `IsLocal()` (`filepath.IsLocal`'s contract), and go-dt has no `HasDotDotPrefix` or `Escapes`.
2. go-dt omits `ParsePathSegment`. Nothing called it or needed it, and after v1 a parser's rules can only be loosened without breaking callers. `dtx.ParseOSPathSegment` serves callers who need one.

### Verify, land, release

1. `just ensure-valid` passes in the worktree (tidy, tests in every module, golangci-lint v2.15.0, vet, examples).
2. Compatibility check, before tagging: in a scratch module outside the repo, take go-fsfix main, change its one `dt.EntryPath(rel).HasDotDotPrefix()` call to `!rel.IsLocal()`, point it at this worktree's go-dt through a `go.work`, and run `go vet ./...`.
3. Mike lands the branch.
4. Mike dispatches the Release workflow from main for module `root`, version `v0.9.0`. Agent sessions get a 403 from `gh workflow run`, so I hand him the exact `env -u GITHUB_TOKEN gh workflow run release.yml …` command, then watch the run with `gh run watch`.
5. Repeat step 2 with `GOWORK=off` and go-dt required at `v0.9.0` from the module proxy.
