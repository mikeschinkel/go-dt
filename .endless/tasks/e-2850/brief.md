## Objective

Make go-dt's home directory and logger safe to use from several goroutines at once, and plan that fix with Mike in this task's session. It ships in go-dt v0.9.1 (E-2849).

## Circumstances

- `EnsureUserHomeDir` is designed to be called early in an app, which refuses to run if it returns an error. After that, `GetUserHomeDir` is freely available with no error to check. Mike: the implementation overlooked races.
- A Javert session reported it. Javert's command-line tests run several commands at once in one process, each calling `EnsureUserHomeDir` through go-cliutil's `Initialize`, and `go test -race` reports 12 races there. A real command calls it once per process.
- `userHomeDir` in `user_home_dir.go` is written and read with no synchronization. A scratch test reproduced the race against v0.9.0.
- `logger` in `logger.go` has the same pattern: `SetLogger` writes it, and `Logger` and `EnsureLogger` read it. This was found by reading the code, not reproduced.
- An unrelated session (E-2747, the v0.9.0 release) drafted an approach and plan items. The approach is in this task's analysis, for discussion. Mike has not approved it or the items.

## What Mike has said

- Discuss how to fix it before fixing it. Mike raised locks, `sync.Once`, or checking once at the start and ignoring later errors, the last only if a later lookup can be guaranteed not to fail.
- `GetUserHomeDir` panicking after a failed `EnsureUserHomeDir` is by design. An app should not be able to silently ignore the failure, and the panic tells the developer they did it wrong.
- One task fixes both the home directory and the logger. The Javert session's prompt is not authoritative, so its not asking for something is no reason to leave it out.
- Breakage in Javert from moving to v0.9.x is Javert's concern, not this task's.

## Success criteria

- Concurrent use of either one reports no data race under `go test -race`.
- The fix can be released as go-dt v0.9.1.
