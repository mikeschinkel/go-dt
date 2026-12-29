## What Mike decided, 2026-12-28

- The parsers checked nothing because working out the rules had been put off. v0.9.0 is when the rules are made correct, for every path type.
- `ParseRelFilepath` gives way to per-OS parsers, because `\` separates segments on Windows and is an ordinary character on Linux and macOS. The Windows parser stores `/`, which matches git and `io/fs`.
- Host parsers exist, with `Host` in the name. The earlier objection to choosing rules from the host's OS was to doing it without saying so.
- `GitRemoteURL` holds every form a git remote takes. `GitSSHURL` was considered and could not hold an `https://` remote.
- Identifiers have named parsers only. A plain `ParseIdentifier` would hide from developers that they have a choice to make. Unicode is the default because Go's own identifiers are Unicode.
- The old path parser names stay as deprecated wrappers, so callers keep compiling and `go fix` can rewrite them.
- `RelDirPath` gets parsers.

The brief says Mike decided to remove `ParsePathSegments` and `ParseRelDirPath`. Mike corrected that: the session that wrote the brief decided it. With `RelDirPath` parsers and deprecated wrappers chosen here, `ParseRelDirPath` stays as a wrapper.

## Proposed by the planning session

- `ParsePathSegments` is still removed. It has no known callers, and `PathSegments` values may lead outside their base, so no Host parser means the same thing.
- Refusing `C:x` by default: it depends on the drive's current directory and is often a typo for `C:\x`.
- Not checking total path length: limits apply to how a path is opened, not to the path, and Go lengthens Windows paths itself.
- `//` required in URLs: Go parses `localhost:3000/x` as scheme `localhost`.
- `.` and `..` refused in URL segments: `url.JoinPath` resolves them, so a segment could remove part of the base.
- One args struct per OS for the three path types, rather than one for each parser: the options do not differ between them.

## go fix

Tried with Go 1.27.3: a wrapper marked `//go:fix inline` is rewritten at its callers. `go fix` fails once the old function is gone, or when a parameter is added in place, so it cannot help callers of `ParseURL`, `ParseURLSegment`, `ParseURLSegments` or `ParseIdentifier`.

## Callers affected

- **gomion:** `CurrentRemoteURL` in `gitutils` passes git output to `ParseURL` and moves to `ParseGitRemoteURL`. `ParseStagingPlan` parses `plan-…` IDs with `ParseIdentifier` and moves to `ParseDashDotIdentifier`. Path calls keep compiling through the wrappers. `ParseModulePath` gets a real check. gomion replaces go-dt with the local checkout, so it is affected when this lands, not at the release.
- **gru:** `ParseStagingPlan` as in gomion, also through a local replace.
- **go-gitutil:** `CurrentRemoteURL`, as in gomion, when it moves to v0.9.0.
- **clearpath, go-nextver, sync-doterr:** path calls only, covered by the wrappers.
- **xmlui:** Mike calls these legacy and unimportant. localsvr's minion parsing and optional empty file settings are affected.
