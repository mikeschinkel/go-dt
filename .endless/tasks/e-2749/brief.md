## Objective
Make every go-dt module's tests pass on Windows.

## What a session needs to start
- go-dt's CI runs only on Linux. E-2743 found URL code using `path/filepath`, which is wrong only on Windows. Its new backslash tests only tell the fix apart from the bug when they run on Windows.
- Tests and code around tilde paths, the user's home directory and filesystem paths are the likely places to fail.
- gomion task E-2748 adds an OS matrix to the generated test workflow that go-dt adopts. Until it lands, run on Windows by hand, in a VM or with a one-off CI run.

## Success criteria
- `go test ./...` passes on Windows in the root, test, dtx, appinfo and dtglob modules and their test modules.