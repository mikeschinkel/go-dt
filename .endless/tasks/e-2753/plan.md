# Plan: per-OS path segment parsers in go-dt

## API

New file `path_segment_parse.go` in the root package:

```go
// PathSegmentArgs holds the options for ParseLinuxPathSegment and
// ParseMacOSPathSegment; nil means the defaults.
type PathSegmentArgs struct {
	AllowDotSegments bool // accept "." and ".."
}

// WindowsPathSegmentArgs holds ParseWindowsPathSegment's options; nil means
// the defaults.
type WindowsPathSegmentArgs struct {
	AllowDotSegments bool         // accept "." and ".."
	Build            WindowsBuild // zero means the running Windows
}

// WindowsBuild is a Windows build number, as RtlGetVersion reports it.
type WindowsBuild uint32

const (
	Windows10Build WindowsBuild = 10240 // first Windows 10 release
	Windows11Build WindowsBuild = 22000 // first Windows 11 release
)

func ParseLinuxPathSegment(s string, args *PathSegmentArgs) (PathSegment, error)
func ParseMacOSPathSegment(s string, args *PathSegmentArgs) (PathSegment, error)
func ParseWindowsPathSegment(s string, args *WindowsPathSegmentArgs) (PathSegment, error)
```

`errors.go` gains `ErrDotSegment`. The other sentinels exist. Every failure returns an empty `PathSegment` and an error wrapping `ErrInvalidPathSegment`, the sentinel of the first rule broken, and the input. The code follows ClearPath and doterr, as `ParseGitObjectID` does.

## Rules

| Rule | Linux | macOS | Windows |
|---|---|---|---|
| Empty | `ErrEmpty` | `ErrEmpty` | `ErrEmpty` |
| `.` and `..`, unless allowed | `ErrDotSegment` | `ErrDotSegment` | `ErrDotSegment` |
| `/` | `ErrContainsSlash` | `ErrContainsSlash` | `ErrInvalidCharacter` |
| NUL | `ErrControlCharacter` | `ErrControlCharacter` | `ErrControlCharacter` |
| Other control characters below 0x20 | allowed | allowed | `ErrControlCharacter` |
| `< > : " \ \| ? *` | allowed | allowed | `ErrInvalidCharacter` |
| Invalid UTF-8 | allowed | `ErrInvalidUTF8` | not checked |
| Trailing space or period | allowed | allowed | `ErrTrailingSpace`, `ErrTrailingPeriod` |
| Reserved device name | none | none | `ErrReservedDeviceName` |
| Longer than 255 | bytes | UTF-16 units | UTF-16 units |

With `AllowDotSegments`, Windows accepts exactly `.` and `..`; `...` still fails as a trailing period.

Reserved names, ignoring ASCII case: `CON`, `PRN`, `AUX`, `NUL`, `COM1`-`COM9`, `LPT1`-`LPT9`, `COM` or `LPT` followed by a superscript 1, 2 or 3, `CONIN$` and `CONOUT$`. The bare name is refused for every build. The name followed by an extension, with any spaces before the dot ignored, is refused when the build is below `Windows11Build`.

## The default Windows build

An unexported `hostWindowsBuild()` lives in two build-tagged files. On Windows it calls `RtlGetVersion` in `ntdll.dll` through the standard library's `syscall` package and returns the build number. Elsewhere it returns zero.

`ParseWindowsPathSegment` uses `args.Build` when it is set, otherwise `hostWindowsBuild()`. When both are zero (any other host OS), it applies the rules from before Windows 11, which refuse more.

## dtx

Delete from `dtx/path_segments.go`: `ParseOSPathSegment`, its per-GOOS helper, the Darwin, Linux and Windows types and parsers, and `validateNix`. `URLPathSegment` and `ParseURLPathSegment` stay. Delete `path_segments_test.go`, wherever it is by then, and `FuzzParseOSPathSegment` with its corpus runner.

The test-move task (E-2562) renames that helper to `ParseOSPathSegmentWithOS` and moves its test. Rebase over it if it lands first; the deletion covers either name.

## Tests and docs

- `test/path_segment_parse_test.go`: table tests that run every rule on every host OS, with `Build` set wherever it matters.
- `test/path_segment_parse_windows_test.go`: for each reserved name with an extension, compares what the default parser says with whether Windows creates a real file of that name in a temporary directory. It passes on Windows 11 and on earlier versions, because it checks agreement rather than a fixed answer.
- `test/fuzz_test.go`: a fuzz test over the three parsers, registered in `corpus_test.go`.
- README, PathSegment section: the parsers, the options, choosing a parser for the target rather than the host, and which parser suits which filesystem.

The task's verify suite runs locally and on the `windows` target, the existing Windows 11 VM. If a Windows 10 VM exists by then, run the Windows test there too; this task does not wait for one.
