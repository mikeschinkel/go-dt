# Convert go-dt's generic functions to generic methods

## Approach

Go 1.27 allows type parameters on methods. This task does three things:

- It gives every join method one shape, with a type parameter per argument.
- It replaces each method that takes `any` with a generic method.
- It removes the exported functions that methods now cover.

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

`DirPath`, `Filepath`, `EntryPath`, `RelPath` and `RelFilepath` each gain `Chtimes(atime, mtime time.Time) error`, which calls `os.Chtimes`.

### Functions removed

These exported functions are removed:

- in `join.go`: `Join`, `Join3`, `Join4`, `Join5` and the `joinable` constraint
- in `stat.go`: `Stat`, `StatFile` and `StatDir`
- in `io_fs.go`: `FSStat`, `FSStatFile` and `FSStatDir`
- in `chtimes.go`: `Chtimes`, `ChangeFileTimes` and `ChangeDirTimes`
- in `tilde.go`: `ToTilde`, `DirPathToTilde`, `FilepathToTilde`, `EntryPathToTilde` and `TrimTilde`

`ToTilde` and `TrimTilde` become the unexported helpers `toTilde` and `trimTilde`, which the existing `ToTilde`/`TrimTilde` methods call. `stat.go` and `chtimes.go` are deleted once they are empty. The panic messages that name `dt.ToTilde()` name the method instead. `tilde_test.go` calls `EntryPath.ToTilde` rather than the removed function.

### Callers inside go-dt

`EntryPath`'s default-filename join and `examples/basic_usage` keep compiling. Every in-repo call to a removed function or a changed method moves to the new API, including:

- the `test/` module's join, URL and fuzz tests;
- `test/url_compilefail_test.go`, whose compile-fail case moves to `Join2`.

### Tests

The `test/` module gets table-driven tests:

- for each join family on each receiver in the table above: a one-element `X(e)`, a same-type variadic call, and mixed types through `X2`…`X5`;
- for `Contains` on all five receivers, with each argument type;
- for `Chtimes` on each receiver, using a go-fsfix fixture;
- confirming `URL.Join` (variadic) and `URL.Join2` keep the scheme, host and query, and return an error for a base that doesn't parse.

A compile-fail case confirms that a non-path argument, such as an `int`, is rejected by `DirPath.Join` and `DirPath.Contains`.

### README

These sections are updated:

- the "Go's generics (as of Go 1.25)" passage, which now says Go 1.27 generic methods replace `any`;
- each type's method list, covering the join families, `Contains` and `Chtimes`;
- the URL join subsection, covering `Join`/`JoinPath` (variadic), `Join2`…`Join5` and the removed `StrictJoin`;
- the examples that use `FilepathJoin`, which also show the `JoinFilepath` method.

A list of removed functions and their replacements is added for the release notes of go-dt v0.9.0 (E-2747).
