## Objective
Decide, for each of go-dt's remaining generic functions, whether it should become a generic method on the type it serves, and convert those that should.

## What a session needs to start
- Go 1.27 supports generic methods. A generic method can't satisfy an interface, and an interface method can't have type parameters.
- E-2743 did this for the URL types: numbered `Join`..`Join5` methods give each argument its own type parameter, so callers can mix types without casts, plus a variadic `StrictJoin`/`JoinPath`. It kept the `URLJoin*`/`URLSegmentsJoin*` functions.
- Candidates include the filesystem joins in `join.go` (`Join*`, `DirPathJoin*`, `FilepathJoin*`, `RelFilepathJoin*`, `EntryPathJoin*`, `PathSegmentsJoin*`, `TildeDirPathJoin`, `TildeEntryPathJoin`), `Chtimes`, `Stat`, `FSStat`, `ToTilde` and `TrimTilde`. The filesystem types already have `Join(elems ...any)` methods.
- Mike, 2026-12-04: go-dt methods take go-dt types, not `string`, so callers never write `string(x)` casts. The number in a numbered method counts the arguments passed, not the receiver.

## Success criteria
- Each candidate is either converted or recorded as staying a function, with the reason.