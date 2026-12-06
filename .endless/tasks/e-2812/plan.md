# Release dtx v0.4.0

Tags go-dt's nested `dtx` module `dtx/v0.4.0` once the task that bumps dtx's go-dt requirement to v0.9.0 has landed. Consumers of dtx then build against a go-dt with the Windows `WalkFS` fix, so `DirPathScanner` walks every depth on Windows. The version is a minor bump: since `dtx/v0.3.0`, dtx also gained `StringBuilder`, and E-2757 fixed `DirPathScanner`'s panic on walk errors.

## Steps

1. On main, with the bump landed, `just ensure-valid` passes.
2. Draft the release description from what changed in dtx since `dtx/v0.3.0`.
3. Mike dispatches the Release workflow, because agent sessions get a 403 from `gh workflow run`. The session hands him the exact command: `env -u GITHUB_TOKEN gh workflow run release.yml -f module=dtx -f version=v0.4.0 -f description=...`, then watches the run with `gh run watch`.
4. Confirm the tag on origin and that the module proxy serves it: `GOWORK=off go list -m github.com/mikeschinkel/go-dt/dtx@v0.4.0`.
