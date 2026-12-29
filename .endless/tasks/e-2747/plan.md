# Release go-dt v0.9.0

Tags go-dt's root module v0.9.0 once every task that ships in this release has landed. The version is a minor bump because the release breaks the public API.

What ships, by task. This is a map, not the wording for the description; the API diff from v0.8.0 decides what changed:

- E-2675: the `Parse*Args` types drop the `Parse` prefix, with no aliases.
- E-2740: removes `HasDotDotPrefix` and `PathSegments.Escapes`; `IsLocal` replaces them. Restores `PathSegments.Base` and `CanWrite`.
- E-2743: the URL types use slash rules instead of the running OS's.
- E-2744: every path type gets Linux, Darwin, Windows and Host parsers. `ParseIdentifier` and `ParsePathSegments` are removed. `ParseURL`, `ParseURLSegment` and `ParseURLSegments` take a second parameter and are stricter. The old path parsers are deprecated and stricter, and `go fix` rewrites calls to them. Adds `GitRemoteURL`. Its outcome lists every change with what callers do instead.
- E-2745: fixes `CanWrite`'s answer for an existing read-only file.
- E-2749: the test suite passes on Windows.
- E-2750: converts generic functions to generic methods.
- E-2753: adds the per-OS path segment parsers.
- E-2757: fixes `EntryPath.Expand` for a path that starts with `..`. Its `DirPathScanner` fix is in dtx, so it does not ship here.

## Steps

1. On main, with every shipping task landed, `just ensure-valid` passes.
2. Draft the release description, kept under "Release description" below, from the shipping tasks' outcomes, the API diff from v0.8.0 and README's list of breaking changes: what was added, removed, deprecated and changed, and the replacement for each removed API (`!x.IsLocal()` for `HasDotDotPrefix` and `Escapes`).
3. Mike dispatches the Release workflow, because agent sessions get a 403 from `gh workflow run`. The session hands him the exact command: `env -u GITHUB_TOKEN gh workflow run release.yml -f module=root -f version=v0.9.0 -f description=...`. It then watches the run with `gh run watch`.
4. Confirm the tag on origin and that the module proxy serves it: `GOWORK=off go list -m github.com/mikeschinkel/go-dt@v0.9.0`.

dtx, appinfo and dtglob are not released here. dtx and dtglob have changes since their last releases, which wait for releases of their own. The latest published version of each of the three builds against go-dt's main, so v0.9.0 does not break it.

## Release description

Adds parsers that enforce each path type's rules for Linux, macOS and Windows, generic `Join` and `Contains` methods, `IsLocal`, and `GitRemoteURL`. It breaks the public API: the compiler reports every removed or changed call listed below.

To upgrade, fix the compile errors first, then run `go fix ./...` to replace the deprecated path parsers.

#### Removed

| Removed | Replacement |
|---|---|
| `HasDotDotPrefix` on `EntryPath`, `DirPath`, `Filepath` and `PathSegment` | `!x.IsLocal()`, which is also true for absolute and empty paths |
| `URLSegment.HasDotDotPrefix` | Compare with `".."`; `ParseURLSegment` refuses it by default |
| `PathSegments.Escapes` | `!x.IsLocal()` |
| `ParseIdentifier` | `ParseSimpleIdentifier(s, nil)` for names such as `user_id`, or `ParseDashDotIdentifier(s, nil)` for IDs such as `plan-17` |
| `ParsePathSegments` | `PathSegments(s)`, since it checked nothing, or a `RelDirPath` parser to check the path |
| `ParseEmailAddressArgs`, `ParseGitObjectIDArgs`, `ParseGitShortObjectIDArgs`, `ParseHostnameArgs`, `ParseInternetDomainArgs`, `ParseMailboxArgs`, `ParseVersionArgs`, `ParseVersionLabelArgs` | The same name without `Parse`, such as `EmailAddressArgs` |

#### Changed

- `Join` on `DirPath`, `Filepath`, `EntryPath` and `RelPath` takes elements of one type. For mixed types, call `Join2` to `Join5`.
- `Contains` on the path types and `URLSegment` is generic and no longer accepts a `fmt.Stringer`. Pass `x.String()`.
- `Stat`, `FSStat` and `Chtimes` accept only a `string` or a go-dt path type.
- `URLJoin` to `URLJoin5` return `(URL, error)` and keep the `//` after the scheme. They and `URLSegmentsJoin` to `URLSegmentsJoin5` accept only `string` and URL types.
- `ParseURL`, `ParseURLSegment` and `ParseURLSegments` take a second, options parameter and check their input. Pass `nil` for the defaults. `ParseURL` requires a scheme, `//` and a host, so call `ParseGitRemoteURL` for a git remote.
- `ParseTildeEntryPath`, `ParseTildeDirPath` and `ParseTildeFilepath` check the rest of the path. Their errors wrap more than one sentinel, so compare with `errors.Is`, not `==`.
- `CanWrite` tests an existing file itself, so a read-only file reports false. Permission denied and a read-only filesystem return `(false, nil)`, and a missing parent directory returns `ErrDirNotExist`.

#### Deprecated

`ParseFilepath`, `ParseDirPath`, `ParseDirPaths`, `ParseEntryPath`, `ParseRelFilepath` and `ParseRelDirPath` now call `ParseHostFilepath`, `ParseHostDirPath` and so on, which are stricter. `ParseFilepath` refuses an empty path and expands `~`, and `ParseRelDirPath` refuses any path that could leave its base directory.

#### Added

- `ParseLinuxX`, `ParseDarwinX`, `ParseWindowsX` and `ParseHostX` for `PathSegment`, `Filename`, `Filepath`, `DirPath`, `EntryPath`, `RelFilepath` and `RelDirPath`. The Host parsers use the rules of the OS the program runs on.
- `GitRemoteURL`, with `ParseGitRemoteURL` and `Validate`.
- `IsLocal` on the filesystem path types, which calls `filepath.IsLocal`.
- `Join` on `PathSegments`, `TildeDirPath`, `TildeEntryPath`, `URL` and `URLSegments`, and methods that name their result type, such as `DirPath.JoinFilepath`.
- `PathSegments.Base` and `PathSegments.CanWrite`.
- `Chtimes` methods on `DirPath`, `Filepath`, `EntryPath`, `RelPath` and `RelFilepath`.

#### Fixed

- `Walk`, `WalkFiles`, `WalkDirs` and `WalkFS` work below the first directory level on Windows.
- `Expand` no longer drops the last element of a path starting with `..`.
- `URLSegments.Base` and the URL joins use `/` on every OS.
- `ToTilde` and `TrimTilde` accept `~/` on Windows.

#### Known issue

`go-fsfix` v0.2.2 calls `HasDotDotPrefix`, so it does not compile with this version. A `go-fsfix` release that requires v0.9.0 will follow.
