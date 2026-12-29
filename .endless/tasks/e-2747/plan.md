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
2. Draft the release description from the shipping tasks' outcomes, the API diff from v0.8.0 and README's list of breaking changes: what was added, removed, deprecated and changed, and the replacement for each removed API (`!x.IsLocal()` for `HasDotDotPrefix` and `Escapes`).
3. Mike dispatches the Release workflow, because agent sessions get a 403 from `gh workflow run`. The session hands him the exact command: `env -u GITHUB_TOKEN gh workflow run release.yml -f module=root -f version=v0.9.0 -f description=...`. It then watches the run with `gh run watch`.
4. Confirm the tag on origin and that the module proxy serves it: `GOWORK=off go list -m github.com/mikeschinkel/go-dt@v0.9.0`.

dtx, appinfo and dtglob are not released here. dtx and dtglob have changes since their last releases, which wait for releases of their own. The latest published version of each of the three builds against go-dt's main, so v0.9.0 does not break it.
