# Fix data races in go-dt's home directory and logger

## Tests first

Write the tests before the fix, run them with `go test -race`, and confirm that
each concurrency test reports a data race.

- `test/homedir/homedir_test.go`, a package of its own in the `test/` module.
  `test/err_kv_test.go` relies on `EnsureUserHomeDir` never having run in its
  test binary, so the home directory tests cannot share that binary.
  - Many goroutines call `EnsureUserHomeDir` and `GetUserHomeDir`.
  - Set the home directory variable, call `EnsureUserHomeDir`, change it, call
    again, and expect `GetUserHomeDir` to return the new value.
  - After a success, clear the variable, and expect `EnsureUserHomeDir` to
    return `ErrAccessingUserHomeDir` and `GetUserHomeDir` to panic.
  - Set both `HOME` and `USERPROFILE`, so the tests also work on Windows.
- `test/logger_test.go`
  - Many goroutines call `SetLogger`, `Logger` and `EnsureLogger`.
  - Many goroutines call `SetLogger` and `LogOnErr`, which reaches `Logf`.
  - After `SetLogger(nil)`, `Logger` and `EnsureLogger` panic.
  - Discard the standard `log` output during the `Logf` test and restore it.
    Clear the logger when each test ends.

## The fix

- `user_home_dir.go`: hold `userHomeDir` in an `atomic.Pointer[DirPath]`.
  `EnsureUserHomeDir` calls `UserHomeDir` every time and stores the result,
  including the empty path a failed lookup returns. `GetUserHomeDir` loads the
  pointer once and panics when it is nil or the path is empty.
- `logger.go`: hold `logger` in an `atomic.Pointer[slog.Logger]`. `SetLogger`
  stores, `EnsureLogger` loads once, panics on nil and returns what it loaded,
  and `Logger` returns `EnsureLogger()`.
- `util.go`: `Logf` loads the logger once, then checks and uses that value.
- Add a short doc comment to `EnsureUserHomeDir`, `GetUserHomeDir`,
  `SetLogger`, `Logger`, `EnsureLogger` and `Logf` saying that each is safe for
  concurrent use.

## Verification

Run the new tests under `go test -race` with `GOWORK=off`, then
`just ensure-valid`. Show Mike the diff and the before and after race output.
