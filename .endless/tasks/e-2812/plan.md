# Release dtx v0.4.0

Tags go-dt's nested `dtx` module `dtx/v0.4.0` once the task that bumps dtx's go-dt requirement to v0.9.1 has landed. Consumers of dtx then build against a go-dt with the Windows `WalkFS` fix, so `DirPathScanner` walks every depth on Windows. The version is a minor bump: since `dtx/v0.3.0`, dtx also gained `StringBuilder`, and E-2757 fixed `DirPathScanner`'s panic on walk errors. It also removes part of dtx's exported API, listed below.

## Removed since `dtx/v0.3.0`

An API diff from `dtx/v0.3.0` shows these removals and no other incompatible change. The replacements are in go-dt's root module.

| Removed from dtx | Replacement |
|---|---|
| `ParseOSPathSegment(s)` | `dt.ParseHostPathSegment(s, nil)` |
| `ParseLinuxPathSegment(s)` | `dt.ParseLinuxPathSegment(s, nil)` |
| `ParseDarwinPathSegment(s)` | `dt.ParseDarwinPathSegment(s, nil)` |
| `ParseWindowsPathSegment(s)` | `dt.ParseWindowsPathSegment(s, nil)` |
| `LinuxPathSegment`, `DarwinPathSegment`, `WindowsPathSegment` | `dt.PathSegment`, which every parser above returns |
| `ParseURLPathSegment(s)` | `dt.ParseURLSegment(s, nil)` |
| `URLPathSegment` | `dt.URLSegment` |

The replacements are stricter: with `nil` they refuse `.` and `..`, which their `AllowDotSegments` option accepts. `dt.ParseURLSegment` also refuses characters that must be percent-encoded.

## Changed behavior since `dtx/v0.3.0`

`DirPathScanner.Scan` now reports walk errors, such as a directory it has no permission to read. The API diff does not show this, so the release description must say it. Code that ignored the error, or that treats any error as a failed scan, may need a change.

| | `dtx/v0.3.0` | `dtx/v0.4.0` |
|---|---|---|
| `ContinueOnErr: false`, the default | Ignored the option: skipped what it could not read and kept walking | Stops at the first walk error, and returns it with the entries matched so far |
| `ContinueOnErr: true` | The same | Keeps walking, and returns every entry it matched plus all the walk errors combined |
| A `Writer` or `Logger` is set | Panicked on any walk error | No panic; each error is written to them when `ContinueOnErr` is true |

v0.3.0 usually returned no error for a walk error. `NewDirPathScanner` also now keeps `DirPathScannerArgs.Logger`, which it used to drop.

## Steps

1. On main, with the bump landed, `just ensure-valid` passes.
2. Confirm origin/main contains E-2813's landed commit, and have main pushed if it does not. The Release workflow tags GitHub's main, so an unpushed bump would release dtx still requiring go-dt v0.6.1.
3. Draft the release description from what changed in dtx since `dtx/v0.3.0`. List each removed API with its replacement, as above. Describe the change in how `DirPathScanner` handles walk errors.
4. Mike dispatches the Release workflow, because agent sessions get a 403 from `gh workflow run`. The session hands him the exact command: `env -u GITHUB_TOKEN gh workflow run release.yml -f module=dtx -f version=v0.4.0 -f description=...`, then watches the run with `gh run watch`.
5. Confirm the tag on origin and that the module proxy serves it: `GOWORK=off go list -m github.com/mikeschinkel/go-dt/dtx@v0.4.0`.
