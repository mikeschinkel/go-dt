# Release go-dt v0.9.1

Tags go-dt's root module v0.9.1, a patch release: it fixes data races and changes no API.

## Steps

1. On main, with every shipping task landed, `just ensure-valid` passes.
2. Draft the description from the shipping tasks' outcomes and an API diff from v0.9.0, and keep it in this plan under "Release description". It describes go-dt only, and names no module that depends on go-dt.
3. Show Mike the change and the description, and get approval before anything is released.
4. Mike pushes main. Once CI passes, Mike dispatches the Release workflow with `module=root` and `version=v0.9.1`, because agent sessions get a 403 from `gh workflow run`. Hand over the command in lines short enough not to wrap. Watch the run.
5. Check the tag, the published description and the module proxy.


## Release description

Approved by Mike on 2027-01-01, with the version v0.9.1. The Release workflow adds the heading and the commit list.

Fixes data races when several goroutines use the home directory or the logger at once. The API and its behavior are otherwise unchanged, so upgrading needs no code changes.

#### Fixed

- `EnsureUserHomeDir` and `GetUserHomeDir` are safe for concurrent use. `EnsureUserHomeDir` still looks the directory up on every call, and `GetUserHomeDir` still panics if the last lookup failed.
- `SetLogger`, `Logger`, `EnsureLogger` and `Logf` are safe for concurrent use. `Logger` and `EnsureLogger` still panic if no logger is set.
