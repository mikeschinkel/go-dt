## Decisions taken with Mike while planning (2026-12-04)

- **Join shape (Q1: B).** Every join method family is a variadic `X(elems ...S)` with one type per call, plus `X2`…`X5` with one type parameter per argument. One-element `x.Join(e)` calls, the most common shape across Mike's repos, keep compiling. Only mixed-type calls with two or more arguments move to `Join2`…`Join5`. The URL types change to the same shape so that `Join` means the same thing on every go-dt type. Their E-2743 methods are unreleased (after v0.8.0). Rejected alternatives:
  - copy E-2743's `Join(a, b)` shape, which breaks every one-element call;
  - give the filesystem and URL types different shapes, so `Join` means two things;
  - keep `Join(...any)`, which joins a non-path value through `%s` when the program runs instead of rejecting it when it compiles.
- **Functions named after their result type (Q2: B).** `FilepathJoin(dir, name)` and its siblings stay, so several hundred call sites are untouched. Methods named after the result, such as `dir.JoinFilepath(name)`, are added alongside them so calls can chain. Accepted cost: the methods repeat what the functions do. The receiver table limits them to the receivers each function family is called with.
- **Covered functions (Q3: A, then Q4: C).** Mike first chose to remove the functions the methods cover. During the work it turned out that the non-generic wrappers have outside callers: go-fsfix calls `ChangeFileTimes`, and gomion, go-nextver, doctool and go-doterr call the `*ToTilde` wrappers. My planning search had only looked for the generic names. Mike then asked why the generic functions should go. Generic code needs them: a type-parameter value can't call a method through a union constraint. So no exported function is removed. Instead, `Stat`, `FSStat` and `Chtimes` narrow from `~string` to `pathPart`, which makes `dt.Stat(dt.URL(…))` a compile error; no caller in Mike's repos passes a non-path type. `ToTilde`, `TrimTilde` and `Join`…`Join5` already constrain to go-dt path types, so they stay as they are.
- **Methods that take `any` are in scope.** Mike said so. The five `Contains(any)` methods become generic, like E-2743's `URLSegment.Contains`. Dropping `fmt.Stringer` support is forced, because Go can't put an interface with methods into a type list. A caller passing a Stringer gets a compile error rather than a panic when the program runs, and fixes it by writing `.String()`.

## Decided without asking (listed to Mike)

- `Chtimes` becomes a plain (non-generic) method on the five path types that have `Stat`. Its type parameter existed only to accept any path type.
- `pathPart` is the set of types today's `EntryPath.Join` type switch handles, plus `Filename` and `RelPath`, which currently fall through to `%s`.
- These stay functions:
  - `SplitSegments`, `IndexSegments`, `SliceSegments`, `SliceSegmentsScalar` and `JoinSegments`, which take a plain `string`;
  - `NewHostname` and `NewIPAddress`, which are constructors;
  - `toStrings`, which is unexported;
  - the generics in `doterr.go`, a drop-in copy that changes only with the owner's approval;
  - the generics in `dtx`, which work over arbitrary types.
- `FSReadFile` and `ReadFile`/`WriteFile` are not generic and take no `any`, so they are untouched.

## Interactions

- E-2562 moves the root `*_test.go` files into `test/`. If it lands first, this task's change to `dir_path_test.go` applies to its moved copy, and rebasing resolves the conflict.
- E-2747 (go-dt v0.9.0) is blocked by this task, and its release notes list this task's breaking changes.
