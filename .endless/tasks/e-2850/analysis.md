This is the approach an unrelated session (E-2747) drafted. It is a starting point for discussion, not an approved plan.

# Fix data races in go-dt's home directory and logger

`user_home_dir.go` keeps the home directory in the package variable `userHomeDir`, and `logger.go` keeps the logger in `logger`. Both are written and read with no synchronization, so concurrent calls are a data race.

## Approach

1. In the `test/` module, add one test that calls `EnsureUserHomeDir` and `GetUserHomeDir` from many goroutines, and one that does the same with `SetLogger`, `Logger` and `EnsureLogger`. Run them with `go test -race` and confirm that both fail before the fix.
2. In `user_home_dir.go`, hold the home directory in an atomic value.
3. In `logger.go`, hold the logger in an `atomic.Pointer[slog.Logger]`. `Logger` should load it once, rather than check it and then read it again.
4. Show Mike the change before it is released.

## Behavior to keep

- Each `EnsureUserHomeDir` call looks the directory up again, so a test that changes `HOME` gets the new value. That rules out `sync.Once`, which would also keep the first error.
- When the lookup fails, `EnsureUserHomeDir` returns the error and clears the stored value, so `GetUserHomeDir` panics next, even if an earlier call succeeded. Mike: this is by design. An app must not be able to silently ignore the failure, and the panic tells the developer they did it wrong.
- `GetUserHomeDir` panics when `EnsureUserHomeDir` was never called, and `Logger` and `EnsureLogger` panic when no logger is set.

## Options compared

- **Atomic value (that session's recommendation):** a few lines, and the check-early design stays the same.
- **Mutex:** equally correct, with more code to protect a single value.
- **`sync.Once`:** keeps the first value and the first error forever. go-cliutil's home directory tests each set their own `HOME` in one process, so they would break.
- **Look it up on every `GetUserHomeDir`, ignoring errors:** stores nothing, but could return an empty path and loses the panic when `EnsureUserHomeDir` was never called. A later lookup cannot be guaranteed to succeed: Go reads `HOME` (`USERPROFILE` on Windows) each time, and anything in the process can clear it.

## Draft plan items

Drafted by the same session and never approved. They were removed as plan items because a task with unapproved items cannot be spawned.

1. Calling `EnsureUserHomeDir` and `GetUserHomeDir` from many goroutines causes no data race. Verify: a test in `test/` that fails under `go test -race` before the fix and passes after it.
2. Calling `SetLogger`, `Logger` and `EnsureLogger` from many goroutines causes no data race. Verify: a test in `test/` that fails under `go test -race` before the fix and passes after it.
3. After `EnsureUserHomeDir` fails, `GetUserHomeDir` panics, even if an earlier `EnsureUserHomeDir` succeeded. Verify: a test in `test/`.
4. `EnsureUserHomeDir` looks the home directory up on every call, so a changed `HOME` takes effect. Verify: a test in `test/`.
5. `just ensure-valid` passes.
6. Exclusion: does not change go-dt's exported API or its panic messages.
