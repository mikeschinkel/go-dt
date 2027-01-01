# Why this approach

Mike chose, in this task's planning session, to keep looking the home directory
up on every `EnsureUserHomeDir` call and to store the result in an atomic value.

## Findings

- A scratch test under `go test -race` reproduced the races in the home
  directory, in `SetLogger` with `Logger` and `EnsureLogger`, and in `SetLogger`
  with `LogOnErr`. The last goes through `Logf` in `util.go`, which reads the
  logger directly and which the first draft of this analysis missed.
- No other package variable in go-dt is written after startup.

## Options for a repeated EnsureUserHomeDir call

- **Chosen: look up every time, store atomically.** A changed `HOME` takes
  effect at the next call, which go-cliutil's home directory tests rely on, and
  a failed call makes the next `GetUserHomeDir` panic, which Mike said is by
  design. Accepted cost: if `HOME` changes while two calls overlap, the older
  value can be the one that stays stored.
- **Lock across the lookup and the store.** Prevents that overlap case, but
  `GetUserHomeDir` could wait on a lookup in progress.
- **`sync.Once`.** Makes a first failure permanent and ignores a changed `HOME`.
- **Keep the first success, retry until then.** Ignores a changed `HOME` and
  hides a later failure.
- **Store nothing, look up in `GetUserHomeDir`, ignore errors.** Can return an
  empty path, because Go reads `HOME` (`USERPROFILE` on Windows) each time and
  anything in the process can clear it. Loses the panic when
  `EnsureUserHomeDir` was never called.

## Logger

`SetLogger` only replaces a value, with no lookup to coordinate, so an
`atomic.Pointer[slog.Logger]` is enough.

## Type

It stays a bugfix: it removes races and keeps the behavior.
