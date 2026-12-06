## Approach

Once go-dt v0.9.0 is on the module proxy, change dtx's `go.mod` to require `github.com/mikeschinkel/go-dt v0.9.0`, run `GOWORK=off go mod tidy` in `dtx` and `dtx/test`, and fix anything in dtx that no longer builds against v0.9.0 (none is expected: dtx already builds and passes against go-dt's main through a go.work on macOS and Windows).

v0.9.0 carries E-2749's `WalkFS` fix, so with `GOWORK=off` dtx's `TestDirPathScanner_Determinism` and `TestDirPathScanner_DeterminismWithSkips` pass on Windows, which they could not while dtx required v0.6.1.

## Verification
The task's suite runs on the `local` and `windows` targets with `GOWORK=off`: `go test ./...` in `dtx` and `dtx/test`.
