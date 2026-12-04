# Release go-dt v0.9.0

Tags go-dt's root module v0.9.0 once every task that ships in this release has landed. The version is a minor bump because the release breaks the public API: E-2740 removes `HasDotDotPrefix` and `PathSegments.Escapes`, and E-2743 changes the URL types: `URLJoin*` now return `(URL, error)`, `URLJoin*` and `URLSegmentsJoin*` accept only `string` and the URL types, and `URLSegment.Contains` becomes a generic method. E-2743 also adds generic `Join`..`Join5`, `StrictJoin` and `JoinPath` methods to `URL` and `URLSegments`, and switches the URL code from `path/filepath` to `path` and `net/url`. E-2750 (convert go-dt's other generic functions to methods) also blocks this release.

## Steps

1. On main, with every shipping task landed, `just ensure-valid` passes.
2. Draft the release description from the shipping tasks: what was added, removed and changed, and the replacement for each removed API (`!x.IsLocal()` for `HasDotDotPrefix` and `Escapes`).
3. Mike dispatches the Release workflow, because agent sessions get a 403 from `gh workflow run`. The session hands him the exact command: `env -u GITHUB_TOKEN gh workflow run release.yml -f module=root -f version=v0.9.0 -f description=...`. It then watches the run with `gh run watch`.
4. Confirm the tag on origin and that the module proxy serves it: `GOWORK=off go list -m github.com/mikeschinkel/go-dt@v0.9.0`.

dtx, appinfo and dtglob are not released: nothing in this release changes them.


