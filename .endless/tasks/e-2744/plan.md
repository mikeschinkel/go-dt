# Plan: enforce each go-dt type's rules in its parser

"Family" below means four parsers for one type: `ParseLinuxX`, `ParseDarwinX`, `ParseWindowsX` and `ParseHostX`. The first three give the same result on every host. `ParseHostX` applies the rules of the OS the program runs on: Windows rules on Windows, Darwin rules on macOS and iOS, Linux rules everywhere else.

## API

| Type | Parsers | Args structs |
|---|---|---|
| `Filename` | family | `LinuxFilenameArgs`, `DarwinFilenameArgs`, `WindowsFilenameArgs` (`Build`), `HostFilenameArgs` |
| `RelFilepath`, `RelDirPath` | family each | `LinuxRelPathArgs`, `DarwinRelPathArgs`, `WindowsRelPathArgs` (`Build`), `HostRelPathArgs` |
| `Filepath`, `DirPath`, `EntryPath` | family each | `LinuxPathArgs` and `DarwinPathArgs` (`AllowTilde`), `WindowsPathArgs` (`AllowTilde`, `AllowDriveRelative`, `AllowDevicePaths`, `Build`), `HostPathArgs` (`AllowDriveRelative`, `AllowDevicePaths`) |
| `PathSegment` | adds `ParseHostPathSegment` | `HostPathSegmentArgs` (`AllowDotSegments`) |
| `[]DirPath` | `ParseHostDirPaths` | `HostPathArgs` |
| `URL` | `ParseURL(s, args)` | `URLArgs` (`AllowOpaque`) |
| `URLSegment`, `URLSegments` | `ParseURLSegment(s, args)`, `ParseURLSegments(s, args)` | `URLSegmentArgs`, `URLSegmentsArgs` (`AllowDotSegments`) |
| `GitRemoteURL` (new) | `ParseGitRemoteURL(s)`, `Validate()` | none, like the other git name types |
| `Identifier` | `ParseSimpleIdentifier`, `ParseDashDotIdentifier` | `SimpleIdentifierArgs`, `DashDotIdentifierArgs` (`ASCIIOnly`) |

Every args parameter is a pointer, and nil means the defaults. Each struct declares its own fields so `go doc` shows them. A struct with no fields today exists so an option can be added without changing a signature. The three absolute-or-relative path types share one args struct per OS.

`errors.go` gains a sentinel for each type that lacks one (`ErrInvalidFilename`, `ErrInvalidDirPath`, `ErrInvalidEntryPath`, `ErrInvalidURL`, `ErrInvalidGitRemoteURL`) and one for each new rule that has none, such as a drive-relative path, a device path, an incomplete UNC path, a trailing separator, an absolute path where a relative one is needed, a missing scheme and a missing host.

## Rules

### Filename

One path segment, checked by the segment rules for the OS in `path_segment_parse.go`. `.` and `..` are always refused.

### Filepath, DirPath and EntryPath

- Not empty. Absolute or relative. The parsers do not clean the path.
- Every segment follows the segment rules for the OS. `.` and `..` are allowed, and so are repeated separators.
- `DirPath` and `EntryPath` may end in a separator. A `Filepath` may not, and its last segment may not be `.` or `..`.
- `~` alone, or `~` followed by a separator: the Host parsers expand it to the home directory; the others refuse it unless `AllowTilde` is set. `~name` is an ordinary name.
- The length of the whole path is not checked.

Windows adds a split of the volume from the rest, written in Go with no use of `path/filepath`, whose behavior follows the host:

- `C:\x`, `\x`, `\\server\share\x` and relative paths, with `/` or `\` as the separator. A UNC path needs both server and share.
- `C:x` and `C:` only with `AllowDriveRelative`.
- `\\?\C:\`, `\\?\UNC\server\share\` and `\\?\Volume{GUID}\` with `\` only. Windows takes what follows literally, so `.` and `..` are refused, while a trailing space, a trailing period and a device name are accepted. The character and length rules still apply.
- `\\.\` device paths only with `AllowDevicePaths`.

### RelFilepath and RelDirPath

- Relative: no leading separator, and on Windows no drive, UNC, `\\?\` or `\\.\` prefix.
- No `.` or `..` segment, no empty segment and no trailing separator, which is the form `fs.ValidPath` requires. `RelDirPath` also accepts `.` alone, for the base itself.
- Not empty. Every segment follows the segment rules for the OS.
- The Windows parser accepts `/` and `\` and stores `/`. The Linux and Darwin parsers treat `\` as an ordinary character.
- A leading `~` is an ordinary character.

### Tilde types

`ParseTildeEntryPath`, `ParseTildeDirPath` and `ParseTildeFilepath` keep their names and signatures. What follows `~` must pass the path rules of the host.

### URL types

- `ParseURL`: `url.Parse` accepts it, and it has a scheme, `//`, and a host unless the scheme is `file`. `AllowOpaque` also accepts absolute URLs without `//`, such as `mailto:`.
- `ParseURLSegment`: one or more characters RFC 3986 allows in a path segment, with valid percent-encoding. `.` and `..`, also when spelled with `%2e`, need `AllowDotSegments`.
- `ParseURLSegments`: segments separated by `/`, each following those rules. One leading and one trailing `/` are allowed; an empty segment between them is not.

### GitRemoteURL

Holds what `git remote get-url` returns, in one of these forms:

- A URL whose scheme is `ssh`, `git`, `http`, `https`, `ftp`, `ftps` or `file`, or the older `git+ssh` and `ssh+git`.
- `[user@]host:path`, which git recognizes only when no `/` comes before the first colon.
- A local path. A single letter, a colon and a separator, such as `C:\repo`, counts as a local path.

It refuses an empty string, control characters, surrounding whitespace, a leading `-` (also on the host), and `helper::address`, which wraps `ErrUnsupportedSyntax`.

### Identifier

- Simple: a letter or `_`, then letters, digits or `_`.
- DashDot: a letter, digit or `_`, then letters, digits, `_`, `-` or `.`.
- Letters and digits are those of `unicode.IsLetter` and `unicode.IsDigit`, as in Go; `ASCIIOnly` limits them to ASCII.

## Old names

`ParseFilepath`, `ParseDirPath`, `ParseDirPaths`, `ParseEntryPath`, `ParseRelFilepath` and `ParseRelDirPath` become one-line wrappers that return the Host version with nil args. Each carries `//go:fix inline`, a `Deprecated:` paragraph naming the replacement, and the README's contract block with `RemoveAfter`, computed from the floor in the README's Deprecation Policy.

`ParsePathSegments` and `ParseIdentifier` are removed. `dtx.URLPathSegment` and `dtx.ParseURLPathSegment` are removed too.

go-dt's own code, tests and examples call the new names, so lint reports no deprecated use outside the wrappers' own tests.

## Files

- `path_segment_parse.go`: `ParseHostPathSegment`; the rule checks are reused, not copied.
- New files for the path, relative path and filename parsers, and for `GitRemoteURL`.
- `filepath.go`, `dir_path.go`, `dir_entry.go`, `rel_filepath.go`: the wrappers.
- `url.go`, `url_segment.go`, `url_segments.go`, `identifier.go`, `tilde_entry_path.go`, `errors.go`, `types.go` (the stray `Filename` and `Identifier` comments move to their types).
- `dtx/path_segments.go`.

## Tests

- Table tests in the `test/` module for every rule above, on both sides of each limit, checking the value, the type's sentinel and the rule's sentinel.
- Host parser tests compare with the matching per-OS parser for `runtime.GOOS`.
- `FuzzParsePathSegments` becomes `FuzzPerOSPathSegmentParsers` in `test/fuzz_test.go` and `test/corpus_test.go`. New fuzz tests cover the path, relative path, URL, git remote and identifier parsers, and are registered with the corpus tests. For the relative parsers, the property is that no accepted value leaves its base on that OS.
- A test module outside go-dt's API runs `go fix` over calls to each wrapper and compiles the result.
- The verify suite runs locally and on the `windows` target.

The test-move task (E-2562) moves root-level test files. If it lands first, rebase and edit the files where they are.

## Docs

README: the parser tables, which parser to choose, the rules for each type, `GitRemoteURL` under Git Types, the Parse Functions section without `ParseFilename` or its claim that parsers are casts, and the breaking-changes list for v0.9.0. The README's rule on choosing rules gains the Host parsers: the host's rules apply only when the developer names them.

The release notes material goes in this task's outcome: each removed, deprecated or stricter parser, with what callers do instead.
