Decided by Mike on 2026-11-14 while planning the go-goutil extraction (E-2608, "Q3: B"): a module path is a go-dt type, not a goutil one. The question was first raised in the superseded E-2557 and carried into E-2608's open questions.

Today gomion's gommod/goutils declares `type ModulePath string` with IsRoot (empty means the repo-root module), LooksPublishable (first path element contains a dot) and an unexported maybeLocalPath; gomion uses it 62 times. E-2608 moves that package into go-goutil, and E-2612's NewGoMod takes a module path, so both expect the type to exist here first.

Rules a module path obeys (from E-2557's analysis): for `go get` to fetch it the first element must contain a dot, because it is read as a host (`github.com/mikeschinkel/go-dt` fetches; `myorg/mylib` fails with "malformed module path: missing dot in first path element"; stdlib paths such as `net/http` are the deliberate exception); a major version 2 or higher appears as a `/vN` suffix that matches the tag (`/v1` and `/v0` are invalid). go-dt has no dependencies, so validation is written by hand rather than through x/mod's module.CheckPath. Mike's earlier position: Go-related types are admissible in go-dt, since Go's own stdlib carries Go AST types.



What goutil's consumers use on the type today, which the go-dt type (or goutil functions over it) must still offer: IsRoot, true for the empty path, which gomion uses to mean the repo-root module; LooksPublishable, true when the first path element contains a dot; and an unexported maybeLocalPath that treats an absolute or tilde path as a local directory rather than a module path. gomion's E-2601 and go-goutil's E-2608 (plan item 2) depend on this task publishing first.
