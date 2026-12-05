# Convert go-dt's generic functions to generic methods

## Approach

Go 1.27 allows type parameters on methods. This task does three things:

- It gives every join method one shape, with a type parameter per argument.
- It replaces each method that takes `any` with a generic method.
- It narrows `Stat`, `FSStat` and `Chtimes` from `~string` to go-dt path types.

### Shared constraint

`join.go` declares an unexported constraint `pathPart`:
`string | PathSegment | PathSegments | Filename | RelFilepath | RelPath | DirPath | Filepath | EntryPath`.
The URL types keep their existing `urlPathPart` (`string | URLSegment | URLSegments`).

### One join shape for every type

Each join method family `X` on a receiver has six methods:

- `X[S C](elems ...S) R` is variadic, and every element in one call has the same type.
- `X2`, `X3`, `X4` and `X5` give each argument its own type parameter, so one call can mix types. The number counts the arguments passed, not the receiver.

`C` is `pathPart` for the filesystem and tilde types and `urlPathPart` for the URL types. All filesystem and tilde joins call `filepath.Join`. `URLSegments` and `URLSegment` call `path.Join`. `URL` calls `url.JoinPath` and returns `(R, error)`.

The `Join` family returns the receiver's type. A family named after a different type returns that type, for example `JoinFilepath`. The receivers and their families:

| Receiver         | Families                                     |
|------------------|----------------------------------------------|
| `DirPath`        | `Join`, `JoinFilepath`, `JoinEntryPath`      |
| `Filepath`       | `Join`                                       |
| `EntryPath`      | `Join`, `JoinDirPath`, `JoinFilepath`        |
| `RelPath`        | `Join`, `JoinRelFilepath`                    |
| `PathSegments`   | `Join`, `JoinRelFilepath`                    |
| `PathSegment`    | `JoinPathSegments`, `JoinRelFilepath`        |
| `TildeDirPath`   | `Join`                                       |
| `TildeEntryPath` | `Join`                                       |
| `URL`            | `Join`                                       |
| `URLSegments`    | `Join`                                       |
| `URLSegment`     | `JoinURLSegments`                            |

Changes to existing methods:

- `Join(elems ...any)` on `DirPath`, `Filepath`, `EntryPath` and `RelPath` becomes the generic variadic `Join`. The runtime type switch in `EntryPath.Join` goes away.
- On `URL` and `URLSegments`, E-2743's two-argument `Join(a, b)` becomes `Join2`, and `Join3`, `Join4` and `Join5` stay. `StrictJoin` is removed, and its variadic job becomes `Join`. `JoinPath` stays as another name for `Join`, matching the standard library's `(*url.URL).JoinPath`. None of these have been released: they landed after v0.8.0.

### Functions named after their result type stay

These functions stay, with their names and `~string` constraints unchanged:

- `DirPathJoin*`, `FilepathJoin*`, `RelFilepathJoin*`, `EntryPathJoin*` and `PathSegmentsJoin*`
- `TildeDirPathJoin` and `TildeEntryPathJoin`
- `URLJoin*` and `URLSegmentsJoin*`

The methods above sit alongside them.

### `Contains` becomes generic

`Contains(any)` on `EntryPath`, `DirPath`, `RelPath`, `PathSegment` and `PathSegments` becomes `Contains[S pathPart](substr S) bool`, which calls `strings.Contains` directly. The `fmt.Stringer` case and the panic on unsupported types go away.

### `Chtimes` methods

`DirPath`, `Filepath`, `EntryPath`, `RelPath` and `RelFilepath` each gain `Chtimes(atime, mtime time.Time) error`, which calls the `Chtimes` function.

### Generic functions stay, with narrowed constraints

No exported function is removed. Generic code needs the generic functions: a value whose type is a type parameter can't call a method through a union constraint such as `DirPath | Filepath`, but it can be passed to `dt.Chtimes`.

- `Stat`, `FSStat` and `Chtimes` take `[T pathPart]` instead of `[T ~string]`, so `dt.Stat(dt.URL(…))` no longer compiles.
- `ToTilde`, `TrimTilde` and `Join`…`Join5` keep their constraints, which already name only go-dt path types.
- The non-generic wrappers stay: `StatFile`, `StatDir`, `FSStatFile`, `FSStatDir`, `ChangeFileTimes`, `ChangeDirTimes`, `DirPathToTilde`, `FilepathToTilde` and `EntryPathToTilde`.

### Callers inside go-dt

Every in-repo call to a changed method moves to the new API, including:

- the `test/` module's join and URL tests, and `dir_path_test.go`;
- `test/url_compilefail_test.go`, whose compile-fail case moves to `Join2`.

### Tests

The `test/` module gets table-driven tests:

- for each join family on each receiver in the table above: a one-element `X(e)`, a same-type variadic call, and mixed types through `X2`…`X5`;
- for `Contains` on all five receivers, with each argument type;
- for `Chtimes` on each receiver, using a go-fsfix fixture;
- confirming `URL.Join` (variadic) and `URL.Join2` keep the scheme, host and query, and return an error for a base that doesn't parse.

A compile-fail case confirms that a non-path argument is rejected by `DirPath.Join`, `DirPath.Contains`, `Stat` and `Chtimes`.

### README

These sections are updated:

- the "Go's generics (as of Go 1.25)" passage, which now says Go 1.27 generic methods replace `any`;
- each type's method list, covering the join families, `Contains` and `Chtimes`;
- the URL join subsection, covering `Join`/`JoinPath` (variadic), `Join2`…`Join5` and the removed `StrictJoin`;
- a note that generic code calls the generic functions, because it can't call a method through a union constraint;
- the examples that use `FilepathJoin`, which also show the `JoinFilepath` method.

A list of breaking changes is added for the release notes of go-dt v0.9.0 (E-2747).
