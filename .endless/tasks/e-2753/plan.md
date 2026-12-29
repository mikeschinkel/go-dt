# Plan: per-OS path segment parsers in go-dt

## API

New file `path_segment_parse.go` in the root package:

```go
// LinuxPathSegmentArgs holds ParseLinuxPathSegment's options; nil means the
// defaults.
type LinuxPathSegmentArgs struct {
	AllowDotSegments bool // accept "." and ".."
}

// DarwinPathSegmentArgs holds ParseDarwinPathSegment's options; nil means the
// defaults.
type DarwinPathSegmentArgs struct {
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
	// WindowsPre11Build selects the rules of versions before Windows 11.
	// Its value is the last Windows 10 build.
	WindowsPre11Build WindowsBuild = 19045
	// Windows11OrLaterBuild selects the rules of Windows 11 and later. Its
	// value is the first Windows 11 build, where those rules begin.
	Windows11OrLaterBuild WindowsBuild = 22000
)

func ParseLinuxPathSegment(s string, args *LinuxPathSegmentArgs) (PathSegment, error)
func ParseDarwinPathSegment(s string, args *DarwinPathSegmentArgs) (PathSegment, error)
func ParseWindowsPathSegment(s string, args *WindowsPathSegmentArgs) (PathSegment, error)
```

Each args struct declares its own fields rather than being defined from a shared unexported type, so `go doc` shows them.

`errors.go` gains `ErrDotSegment`. The other sentinels exist. Every failure returns an empty `PathSegment` and an error wrapping `ErrInvalidPathSegment`, the sentinel of the first rule broken, and the input. The code follows ClearPath and doterr, as `ParseGitObjectID` does.

## Rules

| Rule | Linux | Darwin | Windows |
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

Reserved names, ignoring ASCII case: `CON`, `PRN`, `AUX`, `NUL`, `COM1`-`COM9`, `LPT1`-`LPT9`, `COM` or `LPT` followed by a superscript 1, 2 or 3, `CONIN$` and `CONOUT$`. The bare name is refused for every build. The name followed by an extension, with any spaces before the dot ignored, is refused when the build is below `Windows11OrLaterBuild`.

## The default Windows build

An unexported `hostWindowsBuild()` lives in two build-tagged files. On Windows it calls `RtlGetVersion` in `ntdll.dll` through the standard library's `syscall` package and returns the build number. Elsewhere it returns zero.

`ParseWindowsPathSegment` uses `args.Build` when it is set, otherwise `hostWindowsBuild()`. When both are zero (any other host OS), it applies the rules from before Windows 11, which refuse more.

## dtx

Delete from `dtx/path_segments.go`: `ParseOSPathSegment`, its per-GOOS helper, the Darwin, Linux and Windows types and parsers, and `validateNix`. `URLPathSegment` and `ParseURLPathSegment` stay. Delete `path_segments_test.go`, wherever it is by then, and `FuzzParseOSPathSegment` with its corpus runner.

The test-move task (E-2562) renames that helper to `ParseOSPathSegmentWithOS` and moves its test. Rebase over it if it lands first; the deletion covers either name.

## Tests and docs

- `test/path_segment_parse_test.go`: table tests that run every rule on every host OS, with `Build` set wherever it matters.
- `test/path_segment_parse_windows_test.go`: for each reserved name with an extension, compares what the default parser says with whether Windows creates a real file of that name in a temporary directory. It is written to pass on Windows 11 and on earlier versions, because it checks agreement rather than a fixed answer.
- `test/fuzz_test.go`: a fuzz test over the three parsers, registered in `corpus_test.go`.
- README, PathSegment section: the parsers, the options, choosing a parser for the target rather than the host, and which parser suits which filesystem.
- README, a new "Design Rules" section after "Our Promise", stating Mike's rules for go-dt:
  1. go-dt depends on nothing outside the Go standard library.
  2. Every type is self-contained: using what it provides requires no other package.
  3. go-dt is about types, validating them, and giving each the functionality developers expect, so they rarely need to cast.
  4. When validity depends on something the value cannot say about itself, such as its target OS, the developer chooses the rules. go-dt does not settle on a lowest common denominator, and does not assume the host is the target. Where a default refuses something for safety, an option allows it.

The task's verify suite runs locally and on the `windows` target, the existing Windows Server 2025 VM (`wintest.home`), whose build is above `Windows11OrLaterBuild`. If a Windows 10 VM exists by then, run the Windows test there too; this task does not wait for one.
