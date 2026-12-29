## Objective

Let code that uses go-dt move to a renamed or removed API by running `go fix`.

## What a session needs to start

- Mike raised this on 2026-12-28 while planning E-2744, whose stricter and per-OS parsers break callers, and asked for it to be its own task.
- `go fix` rewrites calls to a function, and uses of a type alias, marked `//go:fix inline`. Tried with Go 1.27.3 on two small modules:
  - A deprecated `ParseRelDirPath` whose body converts its input was rewritten at the caller to the conversion, followed by `, nil`.
  - A deprecated one-argument wrapper was rewritten to the new function with `nil` args.
  - A type alias was rewritten to the type it names.
  - Once the old function was gone, `go fix` failed because the caller no longer compiled. It failed the same way when a parameter was added to an existing function.
- So the old name has to stay in a release as a wrapper for callers to be migrated.
- README.md has a Deprecation Policy section that sets how long a deprecated symbol stays and what metadata it needs.
