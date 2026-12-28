## Objective

Give go-dt parsers that validate a single path segment against the naming rules of an OS the developer chooses, and remove dtx's OS segment parsers, which they replace.

## What a session needs to start

- dtx's `ParseOSPathSegment`, `ParseDarwinPathSegment`, `ParseLinuxPathSegment` and `ParseWindowsPathSegment` (dtx/path_segments.go) count length in runes, miss some reserved Windows names, return plain string errors on Linux and macOS, and return a value together with an error for a trailing space or period on Windows. Nothing outside dtx calls them.
- Mike, 2026-12-28, set the direction:
  - go-dt has no dependencies, and its types work without another package.
  - A `PathSegment` cannot say which OS it is valid for, and no single rule set fits every developer. The developer chooses the rules, even when that means more work.
  - The rules cannot be assumed from `GOOS`, because software may be preparing names for another OS.
  - One parser per OS, each returning `PathSegment`; no per-OS segment types.
  - One Windows parser, not two. The Windows version is an argument that defaults to the running Windows, read with `RtlGetVersion` in go-dt's own code rather than by importing `golang.org/x/sys/windows`.
  - `.` and `..` are refused by default for safety, with an argument that allows them.
  - It ships in go-dt v0.9.0, which another project is waiting for.

## Success criteria

- go-dt validates a segment for Linux, macOS or Windows from any host OS, with tests in the `test/` module.
- dtx no longer has OS segment parsers or types.
