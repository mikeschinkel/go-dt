## Decisions made with Mike while planning (2026-12-05)

- **Existing-file test (Mike chose "B2").** The permission bits only settle a "no", and only on Windows, where the read-only attribute stops every writer, administrators included. Everywhere else the file is opened for writing to confirm.
  - Rejected: settling "no" from the caller's owner, group or other bit on every OS. An ACL that grants write while the bits deny it would report a wrong `false`, and the owner and group lookup needs `syscall.Stat_t`, which splits the code by OS.
  - Rejected: always opening. That also opens read-only files on Windows, where a file another process holds without sharing reports a failure.
  - Rejected: bits alone and `access(2)`. Bits alone answer wrongly for non-owners, root, ACLs and read-only mounts. `access(2)` adds a module dependency and checks the real UID, not the effective one.
- **Missing parent directory (Mike chose "C").** Return `(false, err)` so the caller can tell why the answer is no. The sentinel is the existing `ErrDirNotExist`, so `errors.go` gets no new export.
  - Rejected: `(false, nil)`, which hides the reason.
  - Rejected: walking up to the nearest existing ancestor, which would change what `CanWrite` answers.

## Decided by the planning session, not objected to

- **Denials are answers, not errors.** Permission denied or a read-only filesystem returns `(false, nil)`. That is what the commented-out branch intended, and a non-writable directory currently returns an error instead of `false`.
- **Not a breaking change.** Mike holds that a bugfix correcting a wrong answer is not breaking, so the type stays `bugfix`.

## Known caller

go-cfgstore's `createLogger` calls `logDir.CanWrite()`, ignores the error, and falls back to a temp directory when the answer is false. Every behavior change here keeps that working.
