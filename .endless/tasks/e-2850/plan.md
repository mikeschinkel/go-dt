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
