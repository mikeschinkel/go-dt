# Use slash path rules in go-dt's URL types

## Approach

All URL code in go-dt (`url.go`, `url_segment.go`, `url_segments.go`, and the URL
functions in `join.go`) stops using `path/filepath` and stops converting to any
filesystem type. It uses `path` and `net/url` instead, so it behaves the same on
every OS.

### url_segments.go
- `URLSegments.Base` calls `path.Base` instead of `filepath.Base`. The `path/filepath`
  import goes away.
- New numbered generic methods, each argument with its own type parameter
  constrained to `string | URLSegment | URLSegments`, all calling `path.Join` and
  returning `URLSegments`:
  `Join(a, b)`, `Join3(a, b, c)`, `Join4(a, b, c, d)`, `Join5(a, b, c, d, e)`.
  The number counts the arguments passed, not the receiver.
- New variadic generic method `StrictJoin[S string|URLSegment|URLSegments](elems ...S) URLSegments`,
  plus `JoinPath` with the same signature, which calls `StrictJoin`.

### url.go
- New numbered generic methods on `URL`, with the same argument shape and constraint
  as above, calling `url.JoinPath` and returning `(URL, error)`:
  `Join(a, b)`, `Join3(…)`, `Join4(…)`, `Join5(…)`.
- New `URL.StrictJoin[S …](elems ...S) (URL, error)` and `URL.JoinPath` with the same
  signature, which calls `StrictJoin`.
- Doc comments state that the elements must already be percent-encoded (the rule
  `url.JoinPath` documents) and that `..` and `.` are resolved in the path only.

### url_segment.go
- `URLSegment.Contains(part any)` becomes
  `Contains[S string|URLSegment|URLSegments](substr S) bool`, calling
  `strings.Contains` directly, with no `EntryPath` conversion and no runtime type switch.
- `URLSegment.HasDotDotPrefix` is left for E-2740, which removes it.

### join.go
- `URLJoin`…`URLJoin5` keep their names and their one-type-parameter-per-argument shape.
  Their constraint narrows from `~string` to `string | URL | URLSegment | URLSegments`.
  They call `url.JoinPath`, and their return type changes from `URL` to `(URL, error)`.
- `URLSegmentsJoin`…`URLSegmentsJoin5` keep their names and shape. Their constraint
  narrows to `string | URLSegment | URLSegments`, and they call `path.Join`.
- The constraints are unexported interfaces declared in `join.go`, like `joinable`.
- The non-URL functions in `join.go` are unchanged.

### Tests
A new file in the `test/` module, `test/url_join_test.go`, with table-driven tests of:
- `URLSegments.Base`, including a backslash input (`a\b` stays whole);
- `URLSegment.Contains` with `string`, `URLSegment` and `URLSegments` arguments;
- every `URL` and `URLSegments` join method and function: the scheme and host are kept
  (`https://x.com` + `a` gives `https://x.com/a`), `..` is resolved, mixed argument
  types work, and the separator is `/`;
- `URL` joins returning an error for a base that doesn't parse.

The backslash cases only distinguish the fix on Windows. Windows CI comes from the
follow-up tasks below.

### README
The URLSegments and URLSegment sections, and a new URL join subsection, describe the
`/` rules, `Contains`, the numbered `Join` methods, `StrictJoin`/`JoinPath`, the
fixed `URLJoin*`/`URLSegmentsJoin*` functions, and the `(URL, error)` returns.

### Follow-up tasks filed during the work
- gomion: add an OS matrix (including `windows-latest`) to the generated test workflow.
- go-dt: get the whole test suite passing on Windows.
- go-dt: convert the remaining generic functions (the filesystem joins, `Chtimes`,
  `Stat`, `FSStat`, `ToTilde`, `TrimTilde`, …) to generic methods where that fits.
  It blocks release E-2747.
- go-dt: a research task that defines each go-dt type from how it is used, and a docs
  task blocked by it that writes the code comments.

### Release
This task ships in release E-2747 (go-dt v0.9.0) together with E-2740. After approval,
E-2743 is attached to E-2747, and E-2747's plan text is updated to describe this
task's final scope.
