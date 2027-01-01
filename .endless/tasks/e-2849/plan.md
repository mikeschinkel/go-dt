# Release go-dt v0.9.1

Tags go-dt's root module v0.9.1, a patch release: it fixes data races and changes no API.

## Steps

1. On main, with every shipping task landed, `just ensure-valid` passes.
2. Draft the description from the shipping tasks' outcomes and an API diff from v0.9.0, and keep it in this plan under "Release description". It describes go-dt only, and names no module that depends on go-dt.
3. Show Mike the change and the description, and get approval before anything is released.
4. Mike pushes main. Once CI passes, Mike dispatches the Release workflow with `module=root` and `version=v0.9.1`, because agent sessions get a 403 from `gh workflow run`. Hand over the command in lines short enough not to wrap. Watch the run.
5. Check the tag, the published description and the module proxy.
