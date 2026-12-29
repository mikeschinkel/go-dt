# E-2744: parsers that enforce their types' rules

Material for the v0.9.0 release notes. "Host" parsers apply the rules of the OS the program runs on.

## New

- `ParseLinuxX`, `ParseDarwinX`, `ParseWindowsX` and `ParseHostX`, where X is `Filename`, `Filepath`, `DirPath`, `EntryPath`, `RelFilepath` or `RelDirPath`.
- `ParseHostPathSegment` and `ParseHostDirPaths`.
- `GitRemoteURL`, with `ParseGitRemoteURL` and `Validate`: a URL git handles itself, `[user@]host:path` or a local path.
- `ParseSimpleIdentifier` and `ParseDashDotIdentifier`.

## Removed

| Removed | What callers do instead |
|---|---|
| `ParseIdentifier` | `ParseSimpleIdentifier(s, nil)` for names such as `user_id`; `ParseDashDotIdentifier(s, nil)` for IDs such as `plan-17` or `v1.2.3` |
| `ParsePathSegments` | Convert with `PathSegments(s)`, which is all it did, or check the path with a `RelDirPath` parser |
| `dtx.URLPathSegment`, `dtx.ParseURLPathSegment` | `URLSegment`, `ParseURLSegment(s, nil)`. In dtx, so not part of the root module's release |

## Deprecated, and stricter

`go fix ./...` rewrites each call. All now check every segment by the host's rules.

| Deprecated | Replacement | Also changed |
|---|---|---|
| `ParseFilepath` | `ParseHostFilepath(s, nil)` | Refuses an empty path, a trailing separator, and `.` or `..` at the end; expands `~` |
| `ParseDirPath`, `ParseDirPaths`, `ParseEntryPath` | `ParseHostDirPath`, `ParseHostDirPaths`, `ParseHostEntryPath` | On Windows, refuses `C:a` and `\\.\` paths |
| `ParseRelFilepath` | `ParseHostRelFilepath(s, nil)` | Refuses `.`; on Windows, refuses `a\..\..\x`, which leaves the base, and returns `/` as the separator; on Linux, accepts names that are not UTF-8 |
| `ParseRelDirPath` | `ParseHostRelDirPath(s, nil)` | Checked nothing before; now refuses an empty path and any that could leave the base |

## Changed signature, and stricter

`go fix` cannot help with these; the compiler reports each call.

| Parser | What callers do |
|---|---|
| `ParseURL(s, args)` | Pass `nil`. It requires a scheme, `//` and a host. For a git remote, call `ParseGitRemoteURL`; for a URL such as `mailto:`, set `AllowOpaque` |
| `ParseURLSegment(s, args)` | Pass `nil`, and percent-encode the value first. It refuses `/`, `.` and `..` |
| `ParseURLSegments(s, args)` | As above, for each segment |

## Same signature, stricter

`ParseTildeEntryPath`, `ParseTildeDirPath` and `ParseTildeFilepath` check what follows `~` by the host's rules. `ParseTildeFilepath` refuses `~` alone. Their errors now wrap a sentinel for the type as well as `ErrEmpty` or `ErrNotTildePath`, so compare with `errors.Is`, not `==`.

## Known callers in Mike's other projects

- **gomion:** `CurrentRemoteURL` in `gitutils` moves to `ParseGitRemoteURL`, and `ParseStagingPlan` to `ParseDashDotIdentifier` (E-2678, item P18). `ParseModulePath` calls `ParseRelDirPath`, which now really checks. gomion builds against the local go-dt checkout, so it stops compiling when this lands.
- **go-gitutil:** `CurrentRemoteURL` moves to `ParseGitRemoteURL` (E-2843).
- **clearpath, go-nextver, sync-doterr:** only deprecated path parsers; `go fix` covers them.
- **gru, xmlui:** legacy, by Mike's word. gru calls `ParseIdentifier`; xmlui's localsvr calls `ParseURL`, `ParseURLSegment`, `ParseURLSegments` and `ParseIdentifier`, and both localsvr and mcpsvr pass optional empty file settings to `ParseFilepath`.
