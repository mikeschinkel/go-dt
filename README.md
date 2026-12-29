# Domain Types for Go (`dt`)

## Purpose

`dt` provides a **stable, dependency-free foundation** of common domain types for Go—types that are “good enough” for everyone to use, even if not perfect for every use-case.

Software ecosystems thrive when developers can build on shared assumptions instead of constantly reinventing them. `dt` aims to be that shared foundation: a **stake in the ground** for how common types like file paths, identifiers, and URLs that can be used in your packages with the knowledge that other packages can have access to those same types.

We’re not trying to design the ideal type for every situation. We’re trying to make it **easy to agree on something usable** so that code written by different teams and libraries can interoperate seamlessly.

When you write Go code using the standard library, you don’t have to ask whether `string` or `os.FileInfo` will be available to the next developer; they simply are. The goal of `dt` is to bring that same confidence and low-friction usability to domain types that the standard library never standardized.

--- 

## Status

This is **pre-alpha** and in development, thus **subject to change**—though I'm working toward v1.0 with confidence that the architecture is approaching stability. As of December 2025, I'm actively developing and using it in current projects.

If you find value in this project and want to use it, please open a discussion to let me know. If you discover any issues, please open an issue or submit a pull request.

---

## Stability & Compatibility Policy

dt uses explicit stability levels for exported symbols:

- **Stable**: no breaking changes to symbol identity or documented behavior
- **Provisional**: likely safe for production, but may still change as naming/shape matures
- **Experimental**: may change or disappear without notice
- **Deprecated**: scheduled for removal with a published removal floor
- **Obsolete**: retained for compatibility but should not be used
- **Internal**: exported for technical reasons but not part of the public API

Alignment note: OpenTelemetry provides useful prior art for maturity ladders and deprecation floors; this repo borrows vocabulary and minimum floors, but retains symbol-level enforcement goals that OTel does not target for Go API identifiers.

## Deprecation Policy

For Deprecated symbols:

- Minimum removal floor: **2 minor releases or 6 months, whichever is later**
- Required metadata: `RemoveAfter` and `Replacement`
- We meet OTel's minimum and may exceed it; the symbol-level contract is authoritative

## How to Read Contract Blocks

Contract blocks are machine-readable doc comments attached to exported identifiers.

```go
// Filepath represents a filesystem path including a filename.
//
// Contract:
// - Stability: Stable
// - Since: v0.6.0
// - Note: Methods are stable and will not change without a major version.
type Filepath string
```

Deprecated items also include:

```go
// - Deprecated: v0.8.0
// - RemoveAfter: v1.0.0 or 2026-01-01
// - Replacement: dt.NewFilepath
```

## Tooling / CI (planned)

Planned tooling makes contracts enforceable:

- Extract `Contract:` blocks into a generated JSON index
- Validate that Deprecated items include `RemoveAfter` and `Replacement`
- Use `golang.org/x/exp/apidiff` to detect breaking changes
- Fail CI when Stable contracts break without a major version bump

## Rationale

Many Go developers recognize that custom domain types can improve correctness and readability. Yet few actually use them, because in today’s ecosystem doing so requires too much effort.

The barrier is friction. Even simple types like Filename or `DirPath` often demand re-implementing helper methods, sacrificing interoperability with third-party libraries, and working around the standard library’s limited type flexibility.

`dt` envisions a future where that friction is greatly reduced.

---

## Why `dt` Exists

> _"When different packages from different authors both use `dt.Filepath` or `dt.DirPath`, they can exchange values directly. No glue code, no type conversions, and greatly reduced risk of mismatched assumptions."_<br>— The `dt` team

Today, developers who use custom types end up isolated. A package defining its own `FilePath` or `DirPath` cannot interoperate cleanly with others that do the same. Every ecosystem needs a shared vocabulary. 

For Go, we hope that `dt` can be that vocabulary.


---

## The Problem We’re Solving

> Using domain types in Go shouldn’t feel like swimming upstream.

Because the Go standard library works almost exclusively with built-in types (`string`, `int`, etc.), developers are discouraged from introducing semantic wrappers—even when they make code safer and more expressive. `dt` solves this by doing the hard part once, in one place, and promising to keep it stable.

We want to make it **easy and obvious** to choose `dt.Filename` instead of `string`, and to know that everyone else is doing the same.

---

## Our Goal

A community-driven, well-designed set of types that:

* 🧱 Provide **semantic clarity** for common domains _(files, identifiers, URLs, etc.)._
* ⚙️ Work seamlessly with the Go standard library and third-party packages.
* 🔄 Enable **interoperability** across projects and teams.
* 🧭 Are **stable and intuitive**, with minimal learning curve.
* 🌍 Encourage a **shared ecosystem vocabulary**.

Our _reasonable goal_ is broad adoption: if enough developers and library authors agree to depend on `dt`, interoperability naturally follows.

Our **ultimate goal** — _said with a wink_ — is to see the Go team adopt something like `dt` officially, perhaps as `golang.org/x/dt`. Whether or not that ever happens, the mission remains the same: to make domain types first-class citizens in Go.

---

## The Gofmt Analogy

As [Rob Pike](https://twitter.com/rob_pike) noted:

> _"Gofmt's style is no one's favorite, yet gofmt is everyone's favorite."_

We believe the same principle could _(should?)_ apply to this Domain Types package:

> _"Types in Domain Types are no one's favorite, yet the Types in Domain Types are everyone's favorite."_

Just as `gofmt` succeeds by being **good enough** rather than perfect, `dt` succeeds by establishing a **shared vocabulary** that everyone can build on. It's not about designing the ideal type for every situation—it's about making it easy to agree on something usable, so developers and libraries can interoperate seamlessly without constant friction.

---

## Our Promise

* 🧩 **Simplicity:** Each type does one thing and does it well.
* 🛠️ **Minimal Logic:** No complex behavior—just useful helpers like `ReadFile()` or `EnsureExists()` that feel native to Go.
* 🧭 **Stability:** After `v1.0.0`, no breaking changes without a major bump.
* 🕰️ **Longevity:** Designed to remain relevant for many years without redesign.
* 🧑‍🤝‍🧑 **Interoperability:** Always safe to use in your own packages and libraries.

---

## Design Rules

These rules decide what belongs in `dt` and how it behaves:

1. **No dependencies.** `dt` depends on nothing outside the Go standard library.
2. **Self-contained types.** Using what a `dt` type provides requires no other package.
3. **Types, their validation and their expected functionality.** `dt` defines types, validates them, and gives each the functionality developers expect of it, so code that uses them rarely needs a type cast.
4. **The developer chooses the rules.** Sometimes a value cannot say which rules apply to it, as a `PathSegment` cannot say which OS it is for. Then the developer chooses, even when that takes a little more work. `dt` does not settle on a lowest common denominator, which would refuse some valid values and accept some invalid ones, and it does not assume that the host OS is the target: the host's rules apply only when the developer names them, as `ParseHostDirPath` does. Where a default refuses something for safety, an option allows it.

---

## Design Choice: Methods Over Package Functions

If you're coming from the Go standard library, you might notice that `dt` frequently uses **methods on types** rather than package-level functions:

```go
// Standard library typically uses package functions
var fp string
...
content, err := os.ReadFile(fp)
dir := filepath.Dir(dp)

// dt typically uses methods
var fp dt.Filepath
...
content, err := fp.ReadFile()
dir := fp.Dir()
```

**This is not a stylistic preference.** It's a pragmatic response to a technical limitation.

Before Go 1.27, Go's generics system **could not express the type relationships needed** to make package functions work ergonomically with domain types. Defaulting to package functions in `dt` would force constant type casting, defeating the impetus behind `dt`, to provide greater type safety that `string` and other built-in types provide without having to constantly cast values from one derived type to another type derived from the same base type:

```go
// A package function approach would require verbose casting
var myPath dt.Filepath
var myDir dt.DirPath
...
myDir = dt.DirPath(filepath.Dir(string(myPath))

// Whereas a method approach is clean and type-safe
var myPath dt.Filepath
var myDir dt.DirPath
...
myDir = myPath.Dir()
```

The method-based approach provides:
- **Type-casting rarely required** – operations are attached to the type for better ergonomics
- **Better discoverability** – IDE autocompletes will shows all available operations
- **Cleaner composition** – Chaining for those who prefer it, e.g.: `dir.Join(file).ReadFile()`
- _And best of all:_ **Type safety** – The Go compiler prevents invalid type compositions

Go 1.27 lets methods have type parameters, so `dt`'s methods now take several go-dt types without a cast, and reject other types at compile time:

```go
var dir dt.DirPath
...
src := dir.Join(dt.PathSegment("src"))                     // one element
main := dir.JoinFilepath2(dt.PathSegment("cmd"), dt.Filename("main.go"))
found := dir.Contains(dt.PathSegment("cmd"))               // no more Contains(any)
```

`dt` keeps its generic package functions, such as `Stat`, `FSStat` and `Chtimes`, for generic code. Go can't call a method through a union constraint, even when every type in the union has that method, but it can pass the value to a generic function:

```go
func touchAll[P dt.DirPath | dt.Filepath](paths []P, t time.Time) (err error) {
    for _, p := range paths {
        // p.Chtimes(t, t) does not compile: P has no methods
        err = dt.Chtimes(p, t, t)
        if err != nil {
            goto end
        }
    }
end:
    return err
}
```

For a detailed technical explanation of this decision, see **[ADR 2025-02-11: Methods Over Package Functions](adrs/adr-2025-11-02-methods-over-package-functions.md)**.

---

## Type Classification

`dt` provides two categories of types:

### Core Types

Domain types that model real-world concepts and are intended to be used as replacements for built-in types like `string`. These represent semantic entities: file paths, identifiers, URLs, versions, and the like.

**Examples:** `Filename`, `Filepath`, `DirPath`, `URL`, `Identifier`, `Version`

### Supplemental Types

Types that provide essential functionality for core types—either as containers or enumerations. These are used alongside core types to enable safe operations and type-safe classification.

**Examples:** `DirEntry` (container), `EntryStatus` (enumeration)

---

## Type Hierarchy

The following diagram shows how `dt` types relate to one another, from broad to narrow:

```
Types
├── Supplemental Types
│   ├── DirEntry (used during directory walking)
│   └── EntryStatus (enumeration: FileEntry, DirEntry, SymlinkEntry, etc.)
└── Core Types (all extend string)
    ├── Identifier (validated identifiers)
    ├── TimeFormat (time layout strings)
    ├── VersionLabel (any version name, such as "latest")
    │   └── Version (leading number, then any suffix)
    ├── EntryPath (generic file or directory path)
    │   ├── DirPath (directory path)
    │   │   ├── TildeDirPath (tilde-prefixed directory path)
    │   │   ├── VolumeName (Windows volume identifier)
    │   │   └── PathSegments
    │   │       └── PathSegment (single path component)
    │   └── Filepath (file path with filename)
    │       ├── RelFilepath (relative file path with traversal protection)
    │       │   └── Filename (filename without path)
    │       │       └── FileExt (file extension with leading period)
    │       └── Filename (filename without path)
    │           └── FileExt (file extension with leading period)
    ├── RelPath (generic relative file or directory path)
    │   ├── PathSegments
    │   │   └── PathSegment (single path component)
    │   └── RelFilepath (relative file path with traversal protection)
    │       └── Filename (filename without path)
    │           └── FileExt (file extension with leading period)
    ├── Hostname (IP address or host domain name)
    │   ├── IPAddress (IPv4 or IPv6 address, canonical text)
    │   │   ├── IPv4Address
    │   │   └── IPv6Address
    │   └── HostDomainName (RFC 1123 host name)
    │       ├── SingleLabelHostname (e.g. localhost)
    │       └── InternetDomain (two or more labels, not special-use)
    ├── DNSName (DNS record names: underscored labels, root dot)
    ├── EmailAddress (local part @ hostname)
    │   └── EmailLocalPart
    ├── EmailDisplayName
    ├── URL (syntactically valid URLs)
    │   ├── URLSegments (URL path components)
    │   │   └── URLSegment (single URL path component)
    │   └── Filename (when used in URL contexts)
    │       └── FileExt
    └── Declared, not yet supported: ScopedIPv6Address, HostPort,
        ServiceName (and PortNumber, a uint16)
```

`Mailbox` is a struct, not a string type: an `EmailDisplayName` plus an
`EmailAddress`.

---

## Parse Functions

Parse functions turn a string into a `dt` type after checking it against the type's rules. A plain conversion, such as `dt.Filename(s)`, checks nothing, so use it only for a value you know is valid, such as a constant:

```go
name, err := dt.ParseHostFilename("config.json", nil)
url, err := dt.ParseURL("https://example.com", nil)
version, err := dt.ParseVersion("1.2.3", nil)
```

Every error wraps a sentinel for the type, such as `ErrInvalidFilename`, and one for the rule the value broke, such as `ErrTooLong`. A parser that has options takes a pointer to an args struct, where `nil` means the defaults.

### Choosing a path parser

Windows, macOS and Linux allow different names, and a path cannot say which OS it is for. So each filesystem path type has four parsers, and you choose:

| Type | Linux | macOS | Windows | The OS the program runs on |
|---|---|---|---|---|
| `Filename` | `ParseLinuxFilename` | `ParseDarwinFilename` | `ParseWindowsFilename` | `ParseHostFilename` |
| `Filepath` | `ParseLinuxFilepath` | `ParseDarwinFilepath` | `ParseWindowsFilepath` | `ParseHostFilepath` |
| `DirPath` | `ParseLinuxDirPath` | `ParseDarwinDirPath` | `ParseWindowsDirPath` | `ParseHostDirPath`, `ParseHostDirPaths` |
| `EntryPath` | `ParseLinuxEntryPath` | `ParseDarwinEntryPath` | `ParseWindowsEntryPath` | `ParseHostEntryPath` |
| `RelFilepath` | `ParseLinuxRelFilepath` | `ParseDarwinRelFilepath` | `ParseWindowsRelFilepath` | `ParseHostRelFilepath` |
| `RelDirPath` | `ParseLinuxRelDirPath` | `ParseDarwinRelDirPath` | `ParseWindowsRelDirPath` | `ParseHostRelDirPath` |
| `PathSegment` | `ParseLinuxPathSegment` | `ParseDarwinPathSegment` | `ParseWindowsPathSegment` | `ParseHostPathSegment` |

- **A path this machine will use:** call the Host parser. It applies the Windows rules on Windows, the macOS rules on macOS and iOS, and the Linux rules on any other OS.
- **A path for another machine,** such as a name in an archive you are building for Windows users: call that OS's parser. It gives the same result wherever the program runs.

### Rules for `Filepath`, `DirPath` and `EntryPath`

- The path is not empty, and may be absolute or relative. It is not cleaned.
- Each segment follows the rules of [`PathSegment`](#pathsegment) for the OS, except that `.` and `..` are allowed. So are repeated separators.
- A `Filepath` must name a file: it does not end in a separator, `.` or `..`.
- The Host parsers expand `~`, alone or before a separator, to the home directory. The others refuse it unless `AllowTilde` is set.
- The length of the whole path is not checked, because the limit depends on how a program opens it.

On Windows, `C:\a`, `\a`, `\\server\share\a` and relative paths may use `/` or `\`. In addition:

| Form | Treatment |
|---|---|
| `C:a` | Refused unless `AllowDriveRelative` is set: it depends on the drive's current directory, and is often a typo for `C:\a` |
| `\\?\C:\a`, `\\?\UNC\server\share\a`, `\\?\Volume{GUID}\a` | Accepted with `\` only. Windows takes these literally, so `.`, `..` and empty segments are refused, while a trailing space or period and a name such as `NUL` are accepted |
| `\\.\pipe\a` | Refused unless `AllowDevicePaths` is set: it names a device |

### Deprecated parsers

`ParseFilepath`, `ParseDirPath`, `ParseDirPaths`, `ParseEntryPath`, `ParseRelFilepath` and `ParseRelDirPath` still work, and call the Host parser of the same name. Run `go fix ./...` to rewrite calls to them.

---

## File Type Semantics

Throughout the `dt` API, the term **"file"** specifically means **regular file**, as determined by `fs.FileMode.IsRegular()`. This aligns with Go standard library conventions.

### What is a "Regular File"?

A regular file is a normal data file—the most common file system entry type. It excludes:
- Directories
- Symbolic links
- Named pipes (FIFOs)
- Unix sockets
- Device files (block or character)
- Other irregular entries

### API Implications

Methods and functions with "File" in their name operate on regular files only:

- `IsFile()` — Returns `true` only for regular files
- `WalkFiles()` — Yields only regular files
- `Filename()` — Available for regular files

To process all entry types including symlinks and special files, use:
- `Walk()` — Yields all entry types
- `Status()` — Classify entry type
- Pattern matching on `EntryStatus` values

### Example: Handling Different Entry Types

```go
func processAllEntries(root dt.DirPath) (err error) {
    for entry := range root.Walk() {
        var status dt.EntryStatus

        status = entry.Status()

        switch status {
        case dt.IsFileEntry:
            // Regular file
            fmt.Println("File:", entry.Filename())

        case dt.IsDirEntry:
            // Directory
            fmt.Println("Dir:", entry.DirPath())

        case dt.IsSymlinkEntry:
            // Symbolic link
            var target dt.EntryPath
            var path dt.EntryPath

            path = entry.EntryPath()
            target, err = path.Readlink()
            if err != nil {
                goto end
            }
            fmt.Println("Symlink:", path, "->", target)

        case dt.IsSocketEntry, dt.IsPipeEntry, dt.IsDeviceEntry:
            // Special file types
            fmt.Println("Special:", entry.EntryPath())

        default:
            // Unknown or error
            fmt.Println("Other:", entry.EntryPath())
        }
    }

end:
    return err
}
```

This distinction ensures type safety and predictable behavior across the API.

---

## Types and APIs

### Filesystem Path Types

Filesystem paths are the core focus of `dt`. They represent locations on the filesystem and provide type-safe operations for reading, writing, and navigation.

#### DirPath

Represents a filesystem directory path (absolute or relative).

**Key Methods:**
- `EnsureExists()` — Create directory and parents if needed; error if path exists as file
- `ReadDir()` — List directory contents
- `Walk()` — Iterate through directory tree with `SkipDir()` support
- `WalkFiles()` — Iterate through regular files only
- `WalkDirs()` — Iterate through directories only
- `Join(elems...)`, `Join2(a, b)` … `Join5(…)` — Join path components; see [Join Methods](#join-methods)
- `JoinFilepath(…)`, `JoinEntryPath(…)` and their numbered forms — Join, returning a `Filepath` or `EntryPath`
- `Contains(substr)` — Check substring presence; `substr` may be a `string` or any go-dt path type
- `Chtimes(atime, mtime)` — Change access and modification times
- `Dir()` — Parent directory
- `Base()` — Directory name as `PathSegment`
- `Clean()` — Normalize path
- `Stat()` — Get file info (follows symlinks)
- `Lstat()` — Get file info without following symlinks
- `Exists()` — Check existence
- `DirFS()` — Convert to `fs.FS`

**Comprehensive Example:**
```go
func processDirPath() (err error) {
    var dir dt.DirPath
    var subDir dt.DirPath
    var configFile dt.Filepath

    dir = dt.DirPath("/home/user/projects")
    err = dir.EnsureExists()
    if err != nil {
        goto end
    }

    // Walk all regular files recursively
    for entry := range dir.WalkFiles() {
        fmt.Println("File:", entry.Filename())
    }

    // Create and navigate subdirectory
    subDir = dir.Join("src", "main")
    err = subDir.EnsureExists()
    if err != nil {
        goto end
    }

    // Work with files in subdirectory
    configFile = subDir.JoinFilepath("config.json")
    err = configFile.WriteFile([]byte("{}"), 0o644)
    if err != nil {
        goto end
    }

end:
    return err
}
```

#### TildeDirPath

Directory path with tilde (`~`) prefix for user home directory expansion.

**Key Methods:**
- `Expand()` — Expand tilde to full path
- `Join(elems...)`, `Join2(a, b)` … `Join5(…)` — Join path components; `TildeEntryPath` has them too

**Package Function:**
- `ParseTildeDirPath(s string)` — Parse string as tilde directory path. What follows `~` must be valid on the OS the program runs on

**Example:**
```go
func processHomePath() (dir dt.DirPath, err error) {
    var tildePath dt.TildeDirPath

    tildePath, err = dt.ParseTildeDirPath("~/projects/go-dt")
    if err != nil {
        goto end
    }

    dir, err = tildePath.Expand()
    if err != nil {
        goto end
    }

    fmt.Println("Expanded path:", dir)

end:
    return dir, err
}
```

**Note:** `Expand()` is not strict about tilde path validity. It will expand any path, including non-tilde paths like `"."`, by resolving them relative to the user's home directory. It only returns an error if the underlying `os.UserHomeDir()` call fails.

#### Filepath

Represents a complete file path including filename and extension.

**Key Methods:**
- `ReadFile()` — Read file contents
- `WriteFile(data, mode)` — Write file
- `Create()` — Create file
- `OpenFile(flag, mode)` — Open with flags
- `Dir()` — Parent directory as `DirPath`
- `Base()` — Filename as `Filename`
- `Ext()` — File extension as `FileExt`
- `Stat()`, `Lstat()` — File info
- `Join(elems...)`, `Join2(a, b)` … `Join5(…)` — Join path components
- `Chtimes(atime, mtime)` — Change access and modification times
- `Exists()` — Check existence
- `CopyTo(dest, opts)` — Copy file to destination with optional settings
- `CopyToDir(dest, opts)` — Copy file to destination directory
- `Remove()` — Delete file

**Comprehensive Example:**
```go
func processFile() (data []byte, err error) {
    var file dt.Filepath
    var dir dt.DirPath

    file = dt.Filepath("/home/user/config.json")

    // Check and read file
    if ok, statErr := file.Exists(); !ok {
        err = statErr
        goto end
    }

    data, err = file.ReadFile()
    if err != nil {
        goto end
    }

    // Get parent directory
    dir = file.Dir()
    fmt.Println("Config location:", dir)

    // Copy to backup
    backup := dir.JoinFilepath("config.json.bak") // or dt.FilepathJoin(dir, "config.json.bak")
    err = file.CopyTo(backup, nil)
    if err != nil {
        goto end
    }

end:
    return data, err
}
```

#### RelFilepath

Represents the path of a file relative to some directory, such as a repository's root. Its parsers refuse a path that could leave that directory:

- It is not empty or absolute, and has no `.` or `..` segment, no empty segment and no trailing separator.
- Each segment follows the rules of [`PathSegment`](#pathsegment) for the OS.
- The separator is `/` on every OS, as in git and `io/fs`. `ParseWindowsRelFilepath` also accepts `\` and returns `/`. The Linux and macOS parsers treat `\` as the ordinary character it is there.

A `RelDirPath`, another name for `PathSegments`, follows the same rules, and `.` alone means the directory itself.

`Join` and `Rel` use the running OS's separator and do not check their result; call `IsLocal()` to check that it stays within the directory.

**Key Methods:**
- `Dir()` — Parent directory
- `Base()` — Filename
- `ValidPath()` — Check path validity
- `Stat(fileSys ...fs.FS)` — Get file info
- `ReadFile(fileSys ...fs.FS)` — Read file contents
- `WriteFile(data, mode)` — Write file
- `Rel(baseDir)` — Get relative path
- `Exists()` — Check existence
- `Status(flags)` — Get entry status
- `Chtimes(atime, mtime)` — Change access and modification times

**Note:** RelFilepath currently has fewer methods than Filepath. This is not a fundamental design constraint—additional methods will be added as use cases arise. The limited method set reflects practical usage patterns rather than architectural limitations.

**Example:**
```go
func processUserFile(userPath string) (data []byte, err error) {
    var relPath dt.RelFilepath

    relPath, err = dt.ParseHostRelFilepath(userPath, nil)
    if err != nil {
        goto end
    }

    data, err = relPath.ReadFile()
    if err != nil {
        goto end
    }

end:
    return data, err
}
```

#### RelPath

Generic relative path that can represent either a file or directory. Similar to `EntryPath` but constrained to relative paths.

**Key Methods:**
- `Dir()` — Parent directory
- `Base()` — Base name as `PathSegment`
- `Stat(fileSys ...fs.FS)` — Get file info
- `Lstat()` — Get file info without following symlinks
- `Status(flags)` — Get entry status
- `Readlink()` — Resolve symlink target
- `VolumeName()` — Get volume name
- `Abs()` — Convert to absolute path
- `Join(elems...)`, `Join2(a, b)` … `Join5(…)` — Join path components
- `JoinRelFilepath(…)` and its numbered forms — Join, returning a `RelFilepath`
- `HasSuffix(suffix)`, `Contains(substr)` — String operations
- `Chtimes(atime, mtime)` — Change access and modification times

**Example:**
```go
func processRelativePath(rel dt.RelPath) (err error) {
    var abs dt.RelPath
    var status dt.EntryStatus

    abs, err = rel.Abs()
    if err != nil {
        goto end
    }

    status, err = abs.Status()
    if err != nil {
        goto end
    }

    fmt.Printf("Path: %s, Type: %s\n", abs, status)

end:
    return err
}
```

#### EntryPath

Generic filesystem entry path that can represent either a file or directory. Use when the type is unknown until runtime.

**Key Methods:**
- `Dir()` — Parent directory
- `Base()` — Base name as `PathSegment`
- `Stat(fileSys ...fs.FS)` — Get file info
- `Lstat()` — Get file info without following symlinks
- `Status(flags ...EntryStatusFlags)` — Get entry type classification
- `Readlink()` — Resolve symlink target
- `VolumeName()` — Get volume name (Windows)
- `Abs()` — Get absolute path
- `Join(elems...)`, `Join2(a, b)` … `Join5(…)` — Join path components
- `JoinDirPath(…)`, `JoinFilepath(…)` and their numbered forms — Join, returning a `DirPath` or `Filepath`
- `HasSuffix(suffix)`, `Contains(substr)` — String operations
- `Chtimes(atime, mtime)` — Change access and modification times
- `EnsureTrailSep()` — Ensure trailing separator
- `IsLocal()` — Whether the path stays within the directory it is evaluated in, per `filepath.IsLocal` (false for empty, absolute, or anything that leads outside it once cleaned, such as `a/../..`). `PathSegment`, `PathSegments`, `RelPath`, `RelFilepath`, `DirPath` and `Filepath` have it too

**Type Checking Pattern:**
```go
func processEntry(ep dt.EntryPath) (err error) {
    var status dt.EntryStatus

    status, err = ep.Status()
    if err != nil {
        goto end
    }

    switch status {
    case dt.IsFileEntry:
        fp := dt.Filepath(ep)
        // Handle regular file
    case dt.IsDirEntry:
        dp := dt.DirPath(ep)
        // Handle directory
    case dt.IsSymlinkEntry:
        var target dt.EntryPath

        target, err = ep.Readlink()
        if err != nil {
            goto end
        }
        // Handle symlink
    case dt.IsSocketEntry, dt.IsPipeEntry, dt.IsDeviceEntry:
        // Handle or skip special types
    }

end:
    return err
}
```

**Note:** EntryPath does not have `IsFile()` or `IsDir()` methods. Use `Status()` for type classification and cast to the appropriate type.

#### Filename

Filename without any path component. It follows the rules of [`PathSegment`](#pathsegment) for the OS, and is never `.` or `..`. Parse one with `ParseLinuxFilename`, `ParseDarwinFilename`, `ParseWindowsFilename` or `ParseHostFilename`.

**Key Methods:**
- `Ext()` — Extension as `FileExt`
- `String()` — Get filename as string

**Example:**
```go
fn := dt.Filename("document.txt")
ext := fn.Ext()        // FileExt(".txt")
name := fn.String()    // "document.txt"
```

#### FileExt

File extension including the leading period.

**Type:** `FileExt` is a bare `string` type with no public methods.

**Usage:**
```go
ext := dt.FileExt(".txt")
name := string(ext)  // Convert to string when needed
```

**Note:** FileExt currently has no methods. Extension validation and manipulation can be done through standard string operations after casting.

### Path Components and Segments

Working with components of filesystem paths.

#### PathSegments

Represents a filesystem path as a string with segment operations.

**Key Methods:**
- `Split()` — Split into `[]PathSegment` using OS separator
- `Segment(index)` — Get segment at index
- `Slice(start, end)` — Get segment slice (supports `end == -1` for "to last")
- `SliceScalar(start, end)` — Get joined substring of segments without intermediate allocations
- `LastIndex(sep)` — Find last occurrence of separator
- `Base()` — Last segment as `PathSegment`
- `CanWrite()` — Whether an existing file can be opened for writing, or a file can be created there; a missing parent directory returns an error matching `ErrDirNotExist` (a relative value resolves against the working directory)
- `IsLocal()` — Whether it stays within the directory it is evaluated in; use `!pss.IsLocal()` to detect a path that leads outside it
- `Join(elems...)`, `Join2(a, b)` … `Join5(…)` — Join path components
- `JoinRelFilepath(…)` and its numbered forms — Join, returning a `RelFilepath`
- `Contains(substr)` — Check substring presence

**Example:**
```go
path := dt.PathSegments("home/user/projects/file.go")
segments := path.Split()                // []PathSegment{"home", "user", ...}
segment := path.Segment(1)              // "user"
slice := path.Slice(0, 3)               // first 3 segments
scalar := path.SliceScalar(0, 3)        // "home/user/projects"
```

#### PathSegment

A single filesystem path component.

**Key Methods:**
- `HasPrefix(prefix)`, `HasSuffix(suffix)` — String prefix/suffix checks
- `TrimPrefix(prefix)`, `TrimSuffix(suffix)` — Remove prefix/suffix
- `Contains(substr)` — Check substring presence
- `JoinPathSegments(…)`, `JoinRelFilepath(…)` and their numbered forms — Join, returning `PathSegments` or a `RelFilepath`

**Parsing:** a `PathSegment` cannot say which OS it is valid for, so there is one parser per OS and you choose. `ParseHostPathSegment` applies the rules of the OS the program runs on. Each of the others works on any host. Each takes a pointer to its own args struct (`nil` means the defaults), and returns a `PathSegment`.

| Parser | Suits names on | Refuses |
|---|---|---|
| `ParseLinuxPathSegment` | ext4, XFS, Btrfs | `/`, NUL, more than 255 bytes |
| `ParseDarwinPathSegment` | APFS | `/`, NUL, invalid UTF-8, more than 255 UTF-16 code units |
| `ParseWindowsPathSegment` | NTFS, FAT, exFAT | control characters, `< > : " / \ \| ? *`, a trailing space or period, reserved device names such as `NUL`, more than 255 UTF-16 code units |

Choose by where the name will be stored, not by the OS your program runs on. A Linux program that writes to a FAT drive, or prepares files for Windows users, needs `ParseWindowsPathSegment`.

- **Empty names, `.` and `..`:** every parser refuses them. `AllowDotSegments` accepts `.` and `..`.
- **Windows version:** before Windows 11, a reserved name with an extension, such as `NUL.txt`, also means the device. Set `Build` to `WindowsPre11Build` or `Windows11OrLaterBuild` to say which rules you want. When unset, it is the running Windows or, on any other OS, the stricter rules from before Windows 11.

```go
ps, err := dt.ParseWindowsPathSegment(name, &dt.WindowsPathSegmentArgs{
    Build: dt.Windows11OrLaterBuild,
})
if errors.Is(err, dt.ErrReservedDeviceName) {
    // name is a device, such as NUL or COM1
}
```

Every error wraps `ErrInvalidPathSegment` and the sentinel of the rule the name broke, such as `ErrDotSegment` or `ErrTooLong`.

### URL Types

Working with URLs and URL components.

#### URL

Represents an absolute Uniform Resource Locator, such as `https://example.com/a`.

`ParseURL(s, args)` requires a scheme, `//` and a host, though a `file` URL needs no host. That refuses `localhost:3000/x`, which `net/url` reads as having the scheme `localhost`. Set `AllowOpaque` to accept URLs such as `mailto:a@example.com`. For a git remote, use [`GitRemoteURL`](#git-types).

**Key Methods:**
- `Parse()` — Parse into `*url.URL` for detailed access
- `GET(client)` — Perform HTTP GET request
- `HTTPGet(client)` — Perform HTTP GET request (alias)
- `Join(elems...)` and its other name `JoinPath(elems...)` — Join any number
  of path elements, all of one type. Returns `(URL, error)`.
- `Join2(a, b)`, `Join3(a, b, c)`, `Join4(…)`, `Join5(…)` — Join path elements
  onto the URL; each argument may be a `string`, `URLSegment` or `URLSegments`,
  mixed freely. Returns `(URL, error)`.

All URL joins use `url.JoinPath`: they keep the scheme, host and query, use
`/` on every OS, resolve `.` and `..` within the path, and return an error
when the base does not parse as a URL. Elements must already be
percent-encoded.

```go
base := dt.URL("https://example.com")
u, err := base.Join2(dt.URLSegments("api/v1"), dt.URLSegment("users"))
// u == "https://example.com/api/v1/users"
```

**Comprehensive Example:**
```go
func fetchData(endpoint string) (body []byte, err error) {
    var apiURL dt.URL
    var resp *http.Response

    apiURL, err = dt.ParseURL(endpoint, nil)
    if err != nil {
        goto end
    }

    resp, err = apiURL.GET(http.DefaultClient)
    if err != nil {
        goto end
    }
    defer resp.Body.Close()

    body, err = io.ReadAll(resp.Body)
    if err != nil {
        goto end
    }

end:
    return body, err
}
```

#### URLSegments

Represents URL path segments (parts separated by `/`). Its methods always use
`/` as the separator, whatever the OS.

`ParseURLSegments(s, args)` checks each segment as `ParseURLSegment` does. One `/` may begin the value and one may end it, but no segment may be empty.

**Key Methods:**
- `Split()` — Split into `[]URLSegment`
- `Segment(index)` — Get segment at index
- `Slice(start, end)` — Get segment slice
- `SliceScalar(start, end, sep)` — Get joined scalar with custom separator
- `LastIndex(sep)` — Find last occurrence of separator
- `Base()` — Last segment as `URLSegment` (follows `path.Base`)
- `Join(elems...)` and its other name `JoinPath(elems...)` — Join any number
  of elements, all of one type, with `path.Join`
- `Join2(a, b)`, `Join3(…)`, `Join4(…)`, `Join5(…)` — Join with `path.Join`;
  each argument may be a `string`, `URLSegment` or `URLSegments`, mixed freely

**Example:**
```go
segments := dt.URLSegments("api/v1/users/123")
all := segments.Split()                     // []URLSegment{"api", "v1", "users", "123"}
middle := segments.Slice(1, 3)              // []URLSegment{"v1", "users"}
scalar := segments.SliceScalar(1, 3, "/")   // "v1/users"
last := segments.Base()                     // "123"
joined := segments.Join2(dt.URLSegment("posts"), "7") // "api/v1/users/123/posts/7"
```

#### URLSegment

A single URL path component, semantically different from a `PathSegment`.

`ParseURLSegment(s, args)` accepts the characters RFC 3986 allows in a path segment, with anything else percent-encoded. It refuses `.` and `..`, also written as `%2e`, because joining resolves them; set `AllowDotSegments` to accept them.

**Key Methods:**
- `Contains(substr)` — Report whether `substr` is within the segment; `substr`
  may be a `string`, `URLSegment` or `URLSegments` with no cast. Filesystem
  types are a compile error.
- `JoinURLSegments(elems...)`, `JoinURLSegments2(a, b)` … `JoinURLSegments5(…)`
  — Join with `path.Join`, returning `URLSegments`

### Helper Types

#### Identifier

A short name for something, such as a variable, a column or a record. Kinds of name differ in the characters they allow, and a value cannot say which kind it is, so you choose a parser:

| Parser | Accepts | Examples |
|---|---|---|
| `ParseSimpleIdentifier` | A letter or `_`, then letters, digits or `_` | `user_id`, `größe` |
| `ParseDashDotIdentifier` | A letter, digit or `_`, then letters, digits, `_`, `-` or `.` | `plan-17`, `v1.2.3`, a UUID |

Letters and digits are Unicode's, as in Go. Set `ASCIIOnly` for a name bound for somewhere that allows only ASCII.

```go
id, err := dt.ParseDashDotIdentifier("plan-17", nil)
column, err := dt.ParseSimpleIdentifier(name, &dt.SimpleIdentifierArgs{ASCIIOnly: true})
```

#### Version Types

Two types, checked only against rules every version scheme satisfies, so
neither knows any one scheme's rules. Converting a
`Version` to a `VersionLabel` is a plain type conversion and always gives a
valid value. Each `Parse*` function takes a pointer to an (as yet empty)
`Args` struct, `nil` for the defaults, so adding an option never changes its
signature. A parse error wraps the type's sentinel (`ErrInvalidVersion`,
`ErrInvalidVersionLabel`), the fault's sentinel (`ErrEmpty`,
`ErrInvalidUTF8`, `ErrControlCharacter`, `ErrSurroundingWhitespace`,
`ErrMissingLeadingDigit`, `ErrNumberTooLarge`, `ErrVersionWildcard`) and the
input.

#### Version

A software version: an optional lowercase `v`, then a number, then anything.
SemVer (`v1.0.0-rc.1+build.5`), PEP 440 (`1!2.0`), Debian (`1:2.30-1`), git
(`2.50.1 (Apple Git-155)`, `2.45.1.windows.1`), OpenSSL (`1.1.1w`), Java
(`17.0.2+8`) and calendar versions (`2024.10`) are all Versions.

The methods read the text in three positions:

- the **epoch**, a number followed by `:` (Debian, RPM, pacman) or `!`
  (PEP 440);
- the **release numbers**, the dot-separated numbers after the `v` and the
  epoch, stopping at the first part that is not a number;
- the **suffix**, everything after the release numbers.

These are positions, not meanings: `Major()` is the first release number,
whether or not the product calls it its major version.

```go
v, err := dt.ParseVersion("1:2.30-1", nil)
v.Epoch()                         // 1
v.Major(), v.Minor(), v.Patch()   // 2, 30, 0
v.Numbers()                       // [2 30]: its length tells 1 from 1.0
v.Suffix()                        // "-1"
```

`ParseVersion` rejects text with no digit after the `v` or after an epoch
(`latest`, `V1.0`, `1:`), an epoch or release number above `math.MaxInt32`
on every platform, and a wildcard part right after the release numbers
(`1.2.x`, `1.2.*`, `2.x-dev`), since a wildcard makes the text a range. Text
that breaks these rules is a `VersionLabel`, or a type of the caller's own.

**Key Methods:** `Epoch()`, `Major()`, `Minor()`, `Patch()` (0 when absent),
`Numbers()`, `Suffix()`, `Validate()`, `Valid()`

#### VersionLabel

Any non-empty, valid UTF-8 text with no control characters and no surrounding
whitespace, such as `latest`, `stable`, `go1.22` or the Subversion revision
`r1234`. A label has no parts.

**Key Methods:** `Validate()`, `Valid()`

#### TimeFormat

Time layout string for use with `time.Parse()` and `time.Format()`.

#### VolumeName

Mounted volume name, primarily for Windows support (e.g., `C:`).

### Host, IP and DNS Types

Each type takes its name from the RFC that defines the term, and its doc
comment lists what it rejects and why. Converting up the family
(`InternetDomain` → `HostDomainName` → `Hostname`) is a plain type conversion;
converting sideways can fail, so it is a `To*` method returning an error.

Input that some RFC allows but a type deliberately rejects (an IPv6 zone, a
label such as `-bad-`, a trailing root dot on a host name) fails with the
type's `ErrInvalid*` sentinel joined with `ErrUnsupportedSyntax`.

#### Hostname

The host part of a URL or email address without brackets: an `IPAddress` or a
`HostDomainName`, as `url.URL.Hostname()` and `os.Hostname()` return it.

```go
h, err := dt.ParseHostname("example.com", nil)
ip, ok := h.IPAddress()              // "", false
d, ok := h.InternetDomain()          // "example.com", true
dn, err := h.ToDNSName()             // fails for an IP address
h = dt.NewHostname(dt.SingleLabelHostname("localhost")) // a plain string does not compile
```

**Key Methods:** `IPAddress()`, `HostDomainName()`, `SingleLabelHostname()`,
`InternetDomain()` (each returns the narrower type and a bool), `ToDNSName()`

#### IPAddress, IPv4Address, IPv6Address

IP addresses stored as `net/netip`'s canonical text, so `==` works across
spellings: `ParseIPv6Address("2001:DB8::0:1")` returns `"2001:db8::1"`. Zones
(`fe80::1%en0`) are rejected. An IPv4-mapped address is an `IPv6Address`.

**Key Methods:** `IPAddress.IPv4Address()`, `IPAddress.IPv6Address()`;
`NewIPAddress` converts either member.

#### HostDomainName and SingleLabelHostname

`HostDomainName` is RFC 1123's "host domain name": letters, digits and
interior hyphens, digit-first labels allowed, final label not all digits, no
trailing dot. `SingleLabelHostname` (RFC 6762) holds one label, such as
`localhost`.

#### InternetDomain

A host domain name of two or more labels, such as `example.com`, that is not
under a special-use suffix (`test`, `localhost`, `invalid`, `local`,
`home.arpa`).

```go
d, err := dt.ParseInternetDomain("example.com", nil)
d, err = dt.ParseInternetDomain("foo.cromulent", &dt.InternetDomainArgs{
    PublicSuffixClassifier: classifier, // rejects unlisted and bare public suffixes
    IDNAConverter:          converter,  // converts Unicode names to A-labels
    RejectedSuffixes:       []dt.HostDomainName{"lan", "corp"},
})
```

`dt` stays dependency-free: it declares the `PublicSuffixClassifier` and
`IDNAConverter` hooks (with `ClassifyPublicSuffixFunc` and
`ToASCIIHostDomainNameFunc` adapters) and leaves the implementation, such as
`golang.org/x/net/publicsuffix` and `golang.org/x/net/idna`, to the caller.
[Adapters over `golang.org/x/net`](#adapters-over-golangorgxnet) shows both,
ready to copy.

IDNA stands for "Internationalized Domain Names in Applications" (RFC 5890
through RFC 5894): the standard that lets a domain name hold non-ASCII
letters, as in `bücher.example`. DNS carries only ASCII, so IDNA encodes each
such label as an ASCII "A-label" beginning `xn--`: `xn--bcher-kva.example`.
Without an `IDNAConverter`, the Parse functions reject a non-ASCII host name.

##### Adapters over `golang.org/x/net`

go-dt ships no implementation of either hook. Copy the two adapters below into
your own code instead. `golang.org/x/net/publicsuffix` imports
`net/http/cookiejar` for a single declaration, which pulls `net/http` and
`crypto/tls` into every program that imports it, and `golang.org/x/net/idna`
depends on `golang.org/x/text`'s normalization and bidi tables. Shipping the
adapters would hand those dependencies to every go-dt consumer, whether or not
it uses them. As the Go proverb says, "a little copying is better than a little
dependency."

The `PublicSuffixClassifier` adapter maps `publicsuffix.PublicSuffix`'s `icann`
flag to a `PublicSuffixKind`. `icann` is true for an ICANN suffix (`co.uk`), and
false both for a private-section suffix (`github.io`) and for a top-level label
the list does not hold (`cromulent`); only a private suffix contains a dot.

```go
import (
	"strings"

	"github.com/mikeschinkel/go-dt"
	"golang.org/x/net/publicsuffix"
)

// classifyPublicSuffix implements dt.PublicSuffixClassifier, through
// dt.ClassifyPublicSuffixFunc, over golang.org/x/net/publicsuffix. That package
// reports icann false both for a private-section suffix ("github.io") and for
// an unlisted top-level label ("cromulent"); only a private suffix holds a dot.
func classifyPublicSuffix(domain dt.HostDomainName) (suffix dt.HostDomainName, kind dt.PublicSuffixKind) {
	s, icann := publicsuffix.PublicSuffix(string(domain))
	suffix = dt.HostDomainName(s)
	switch {
	case icann:
		kind = dt.ICANNPublicSuffix
	case strings.Contains(s, "."):
		kind = dt.PrivatePublicSuffix
	default:
		kind = dt.UnlistedPublicSuffix
	}
	return suffix, kind
}
```

The `IDNAConverter` adapter uses `idna.Lookup`, which applies RFC 5891 section
5 to a name that already exists. `idna.Registration` applies the stricter rules
of RFC 5891 section 4, for registering a new name.

```go
import (
	"github.com/mikeschinkel/go-dt"
	"golang.org/x/net/idna"
)

// toASCIIHostDomainName implements dt.IDNAConverter, through
// dt.ToASCIIHostDomainNameFunc, over golang.org/x/net/idna. idna.Lookup applies
// RFC 5891 section 5, for looking up a name that already exists; use
// idna.Registration (RFC 5891 section 4) to apply the stricter rules for
// registering a new one.
func toASCIIHostDomainName(name string) (hdn dt.HostDomainName, err error) {
	var ascii string
	ascii, err = idna.Lookup.ToASCII(name)
	if err != nil {
		goto end
	}
	hdn = dt.HostDomainName(ascii)
end:
	return hdn, err
}
```

Wrap each in its `Func` type to pass it to a Parse function:

```go
args := &dt.InternetDomainArgs{
    PublicSuffixClassifier: dt.ClassifyPublicSuffixFunc(classifyPublicSuffix),
    IDNAConverter:          dt.ToASCIIHostDomainNameFunc(toASCIIHostDomainName),
}
d, err := dt.ParseInternetDomain("bücher.de", args)
// "xn--bcher-kva.de"
d, err = dt.ParseInternetDomain("bücher.example", args)
// fails with ErrUnlistedPublicSuffix: "example" (RFC 2606) is on no list
args.AcceptedSuffixes = []dt.HostDomainName{"example"}
d, err = dt.ParseInternetDomain("bücher.example", args)
// "xn--bcher-kva.example"
```

The [`examples/hook_adapters`](examples/hook_adapters) module holds the same
code, so `just examples` compile-checks it against go-dt and `golang.org/x/net`;
`go run .` there parses a few domains through both adapters.

#### DNSName

The name of a DNS record or zone, such as `_dmarc.example.com` or
`example.com.`: `HostDomainName`'s syntax plus underscored labels (RFC 8552) and
a trailing root dot. **Key Method:** `ToHostname()`, which fails for either.

#### Declared, not yet supported

`ScopedIPv6Address`, `HostPort`, `PortNumber` and `ServiceName` are declared so
they show in godoc; their `Parse*` functions return `ErrNotYetSupported`, and
their doc comments record the open questions.

### Email Types

#### EmailAddress and EmailLocalPart

RFC 5322's addr-spec: an `EmailLocalPart` (dot-atom, or quoted-string with its
quotes kept), `@`, and a `Hostname`. An IP host is bracketed, and a bare IP
after the `@` is stored bracketed.

```go
ea, err := dt.ParseEmailAddress(`"john doe"@example.com`, nil) // round-trips unchanged
ea, err = dt.ParseEmailAddress("user@192.0.2.1", nil)          // "user@[192.0.2.1]"
ea.LocalPart()                                                // EmailLocalPart
ea.Hostname()                                                 // "192.0.2.1"
```

A UTF-8 local part fails with `ErrSMTPUTF8NotAllowed` unless
`EmailAddressArgs.AllowSMTPUTF8` is set.

**Key Methods:** `LocalPart()`, `Hostname()`, `Equals()` (host compared
case-insensitively), `RequiresSMTPUTF8()`, `Validate()`

#### Mailbox and EmailDisplayName

RFC 5322's mailbox: a struct of `DisplayName EmailDisplayName` and
`Email EmailAddress`. Build one with `ParseMailbox` or a struct literal, and
check a literal with `Validate()`.

```go
mb, err := dt.ParseMailbox("John Doe <john@example.com>", nil)
mb = dt.Mailbox{DisplayName: "John Doe", Email: "john@example.com"}
err = mb.Validate()
mb.String() // "John Doe <john@example.com>", unquoted, as git wants it
```

### Directory Entry and Status

#### DirEntry

Represents a filesystem entry encountered during directory walking.

**Key Methods:**
- `Name()` — Entry name as `PathSegment`
- `Filename()` — Filename as `Filename` (if file)
- `DirPath()` — Full path as `DirPath`
- `Filepath()` — Full path as `Filepath` (if file)
- `Status()` — Entry type as `EntryStatus`
- `IsFile()`, `IsDir()`, `IsSymlink()` — Type checks
- `Info()` — Get underlying `fs.FileInfo`

#### EntryStatus

Enumeration classifying filesystem entries:
- `FileEntry` — Regular file
- `DirEntry` — Directory
- `SymlinkEntry` — Symbolic link
- `UnknownEntry` — Other or unknown type

### Git Types

Types for the names git uses, following the terms in [gitrevisions(7)](https://git-scm.com/docs/gitrevisions) and [git-check-ref-format(1)](https://git-scm.com/docs/git-check-ref-format). Each has a `ParseGit<Type>` function and a `Validate()` method that apply the same rules. Every error wraps the type's `ErrInvalidGit<Type>` sentinel and the sentinel of the rule that failed. The rules are written in Go: `dt` never runs git.

| Type | Holds | Rules |
|---|---|---|
| `GitRef` | A full refname: `refs/heads/main`, `refs/tags/v1.0.0` | Begins with `refs/` and passes `git check-ref-format`. `HEAD`, `FETCH_HEAD`, `ORIG_HEAD` and `MERGE_HEAD` are revisions, not refs. |
| `GitBranchName` | A short branch name: `main`, `feature/login` | `refs/heads/<name>` is a valid `GitRef`, and the name does not begin with `-` and is not `HEAD` (as `git check-ref-format --branch`). |
| `GitTagName` | A short tag name: `v1.0.0` | `refs/tags/<name>` is a valid `GitRef`, and the name does not begin with `-` and is not `HEAD`. |
| `GitRemoteName` | A remote's name: `origin` | `refs/remotes/<name>/test` is a valid `GitRef`, as git checks it. |
| `GitRemoteURL` | What `git remote get-url` prints: a URL, `git@github.com:org/repo.git` or a local path | A URL has a scheme git handles itself (`ssh`, `git`, `http`, `https`, `ftp`, `ftps`, `file`, `git+ssh`, `ssh+git`). No control characters, no leading or trailing whitespace, and no leading `-`, also in the user or host. `<helper>::<address>` and other schemes are refused, because git runs a separate program for them. |
| `GitRevision` | Any expression naming one object: `HEAD~1`, `main^{tree}`, `v1:path`, `@{upstream}` | Not empty, no control characters, no leading or trailing space, does not begin with `-`. The gitrevisions(7) grammar is left to git, which reports a malformed revision when it uses one. |
| `GitObjectID` | A full object name | Exactly 40 (SHA-1) or 64 (SHA-256) lowercase hex digits. |
| `GitShortObjectID` | A full or shortened object name, as `git rev-parse --short` prints | 4 to 64 lowercase hex digits. |

The ref rules `GitRef`, `GitBranchName`, `GitTagName` and `GitRemoteName` apply: no path component is empty (a leading, trailing or doubled `/`), begins with `.` or ends with `.lock`; no `..` or `@{` anywhere; no control characters, space, `~`, `^`, `:`, `?`, `*`, `[` or `\`; and no trailing `.`. (git also rejects a refname of exactly `@`, which no name these types check can be.)

`ParseGitObjectID` and `ParseGitShortObjectID` take a pointer to an args struct (`nil` means the defaults). git accepts uppercase hex but always prints lowercase, so both reject uppercase unless `AllowUppercaseHex` is set, and then store the value in lowercase, so `==` compares IDs reliably.

**Conversions:**
- Upward, by plain cast, since every value is valid in the wider type: `GitObjectID` → `GitShortObjectID` → `GitRevision`, and `GitRef` → `GitRevision`.
- `GitBranchName.ToRef()` and `GitTagName.ToRef()` return the full ref (`refs/heads/<name>`, `refs/tags/<name>`) and never fail.
- `GitRef.ToBranchName()` and `GitRef.ToTagName()` return the short name, or an error wrapping `ErrNotBranchRef` or `ErrNotTagRef` when the ref is under another namespace.

Casting a short branch or tag name straight to `GitRevision` can resolve to a different ref: git looks a short name up in a fixed order, and with a tag and a branch both named `main`, the tag wins. Use `ToRef()` to name exactly one ref.

`GitRevisionTypes` is the union constraint `GitRevision | GitObjectID | GitShortObjectID | GitRef | GitBranchName | GitTagName`, so a generic function can accept any of them and convert each as it needs (a branch name to its full ref, for example). Its name is provisional.

```go
branch, err := dt.ParseGitBranchName("feature/login")
if err != nil {
    return err
}
ref := branch.ToRef()          // refs/heads/feature/login
rev := dt.GitRevision(ref)     // safe: a full ref is unambiguous

id, err := dt.ParseGitObjectID(s, &dt.GitObjectIDArgs{AllowUppercaseHex: true})
```

---

## Generic Segment Operations

These functions work with any string type and separator, providing zero-cost abstractions for delimited string manipulation.

### SplitSegments

```go
func SplitSegments[S ~string](s, sep string) []S
```

Splits a string by separator into typed segments. Pre-counts separators for optimal memory allocation.

**Example:**
```go
func example() {
    segments := dt.SplitSegments[dt.PathSegment]("home/user/projects", "/")
    // segments = []PathSegment{"home", "user", "projects"}
}
```

### IndexSegments

```go
func IndexSegments[S ~string](s, sep string, index int) S
```

Returns the segment at the given index. Returns empty string if index is out of bounds or negative.

**Example:**
```go
func example() {
    segment := dt.IndexSegments[dt.PathSegment]("home/user/projects", "/", 1)
    // segment = "user"
}
```

### SliceSegments

```go
func SliceSegments[S ~string](s, sep string, start, end int) []S
```

Returns a slice of segments from `start` (inclusive) to `end` (exclusive). Supports `end == -1` to mean "to the last segment". Returns empty slice if indices are invalid.

**Example:**
```go
func example() {
    segments := dt.SliceSegments[dt.PathSegment]("home/user/projects/file.go", "/", 1, 3)
    // segments = []PathSegment{"user", "projects"}
}
```

### SliceSegmentsScalar

```go
func SliceSegmentsScalar[S ~string](s, sep string, start, end int) S
```

Like `SliceSegments`, but returns a joined scalar string instead of a slice. **Zero heap allocations** — uses single-pass byte position tracking, ideal for extracting contiguous segment ranges.

**Performance Note:** This function is optimized for memory efficiency with exactly one pass through the input string without creating intermediate data structures.

**Example:**
```go
func example() {
    result := dt.SliceSegmentsScalar[dt.PathSegment]("home/user/projects/file.go", "/", 1, 3)
    // result = "user/projects" (no intermediate allocations)
}
```

### JoinSegments

```go
func JoinSegments[S ~string](ss []S, sep string) S
```

Joins a slice of segments with a separator. Pre-calculates required capacity for minimal allocations.

**Example:**
```go
func example() {
    segments := []dt.PathSegment{"home", "user", "projects"}
    result := dt.JoinSegments(segments, "/")
    // result = "home/user/projects"
}
```

---

## Join Methods

Every join method family has the same shape:

- `X(elems...)` takes any number of elements, all of one type.
- `X2(a, b)`, `X3(a, b, c)`, `X4(…)` and `X5(…)` give each argument its own type, so one call can mix types. The number counts the arguments passed, not the receiver.

A family named `Join` returns the receiver's type; a family named after a type, such as `JoinFilepath`, returns that type. The filesystem and tilde types join with `filepath.Join`, and accept a `string`, `PathSegment`, `PathSegments`, `Filename`, `RelFilepath`, `RelPath`, `DirPath`, `Filepath` or `EntryPath`. The URL types accept a `string`, `URLSegment` or `URLSegments`.

| Receiver         | Families                                |
|------------------|-----------------------------------------|
| `DirPath`        | `Join`, `JoinFilepath`, `JoinEntryPath` |
| `Filepath`       | `Join`                                  |
| `EntryPath`      | `Join`, `JoinDirPath`, `JoinFilepath`   |
| `RelPath`        | `Join`, `JoinRelFilepath`               |
| `PathSegments`   | `Join`, `JoinRelFilepath`               |
| `PathSegment`    | `JoinPathSegments`, `JoinRelFilepath`   |
| `TildeDirPath`   | `Join`                                  |
| `TildeEntryPath` | `Join`                                  |
| `URL`            | `Join` (also named `JoinPath`)          |
| `URLSegments`    | `Join` (also named `JoinPath`)          |
| `URLSegment`     | `JoinURLSegments`                       |

```go
dir := dt.DirPath("/home/user")
src := dir.Join("src", "main")                                   // DirPath
cfg := dir.JoinFilepath2(dt.PathSegment(".config"), dt.Filename("app.json")) // Filepath
rel := dt.PathSegments("docs").JoinRelFilepath("index.md")      // RelFilepath
```

### Breaking changes in v0.9.0

- `DirPath`, `Filepath`, `EntryPath` and `RelPath`: `Join(elems ...any)` became `Join[S](elems ...S)`. A call that mixes argument types moves to `Join2`…`Join5`.
- `HasDotDotPrefix` was removed from `EntryPath`, `DirPath`, `Filepath`, `PathSegment` and `URLSegment`, and `Escapes` from `PathSegments`. Call `!x.IsLocal()` on the filesystem types; it also catches paths such as `a/../../b`, and is true for absolute and empty paths. `URLSegment` has no replacement method: compare with `".."`, which `ParseURLSegment` refuses by default.
- `EntryPath`, `DirPath`, `RelPath`, `PathSegment`, `PathSegments` and `URLSegment`: `Contains(any)` became generic. It no longer accepts a `fmt.Stringer`; pass `x.String()` instead. `URLSegment.Contains` accepts only a `string`, `URLSegment` or `URLSegments`.
- `URLJoin`…`URLJoin5` return `(URL, error)` instead of `URL`, and keep the `//` after the scheme. They accept only a `string` or a URL type, and `URLSegmentsJoin`…`URLSegmentsJoin5` only a `string`, `URLSegment` or `URLSegments`.
- The options types lost their `Parse` prefix: `ParseEmailAddressArgs`, `ParseGitObjectIDArgs`, `ParseGitShortObjectIDArgs`, `ParseHostnameArgs`, `ParseInternetDomainArgs`, `ParseMailboxArgs`, `ParseVersionArgs` and `ParseVersionLabelArgs` became `EmailAddressArgs`, `GitObjectIDArgs` and so on.
- `Stat`, `FSStat` and `Chtimes` accept a `string` or a go-dt path type instead of any `~string` type.
- `ParseURL`, `ParseURLSegment` and `ParseURLSegments` take a second parameter, for options, and check their input. Pass `nil` for the defaults. For a git remote, call `ParseGitRemoteURL` instead of `ParseURL`.
- `ParseIdentifier` was removed. Call `ParseSimpleIdentifier` or `ParseDashDotIdentifier`.
- `ParsePathSegments` was removed. It checked nothing, so convert with `dt.PathSegments(s)`, or call a `RelDirPath` parser to check the path.
- `ParseFilepath`, `ParseDirPath`, `ParseDirPaths`, `ParseEntryPath`, `ParseRelFilepath` and `ParseRelDirPath` are deprecated and stricter. `ParseFilepath` now refuses an empty path and expands `~`. `go fix` replaces each with the Host parser it calls; see [Choosing a path parser](#choosing-a-path-parser).
- The tilde parsers check the rest of the path, and their errors wrap a sentinel for the type as well as `ErrNotTildePath` or `ErrEmpty`.

## Type-Safe Join Functions

`dt` provides generic join functions for safely combining path and URL components with type preservation. The filesystem and path segment functions accept any string-like types; the URL functions accept only `string` and the URL types.

### Filesystem Path Join Functions

```go
// Generic join functions for any string-like types
func DirPathJoin[T1, T2 ~string](a T1, b T2) DirPath
func DirPathJoin3[T1, T2, T3 ~string](a T1, b T2, c T3) DirPath
func DirPathJoin4[T1, T2, T3, T4 ~string](a T1, b T2, c T3, d T4) DirPath
func DirPathJoin5[T1, T2, T3, T4, T5 ~string](a T1, b T2, c T3, d T4, e T5) DirPath

func FilepathJoin[T1, T2 ~string](a T1, b T2) Filepath
func FilepathJoin3[T1, T2, T3 ~string](a T1, b T2, c T3) Filepath
func FilepathJoin4[T1, T2, T3, T4 ~string](a T1, b T2, c T3, d T4) Filepath
func FilepathJoin5[T1, T2, T3, T4, T5 ~string](a T1, b T2, c T3, d T4, e T5) Filepath

func RelFilepathJoin[T1, T2 ~string](a T1, b T2) RelFilepath
func RelFilepathJoin3[T1, T2, T3 ~string](a T1, b T2, c T3) RelFilepath
func RelFilepathJoin4[T1, T2, T3, T4 ~string](a T1, b T2, c T3, d T4) RelFilepath
func RelFilepathJoin5[T1, T2, T3, T4, T5 ~string](a T1, b T2, c T3, d T4, e T5) RelFilepath

func EntryPathJoin[T1, T2 ~string](a T1, b T2) EntryPath
func EntryPathJoin3[T1, T2, T3 ~string](a T1, b T2, c T3) EntryPath
func EntryPathJoin4[T1, T2, T3, T4 ~string](a T1, b T2, c T3, d T4) EntryPath
func EntryPathJoin5[T1, T2, T3, T4, T5 ~string](a T1, b T2, c T3, d T4, e T5) EntryPath
```

### Path Segment Join Functions

```go
func PathSegmentsJoin[T1, T2 ~string](a T1, b T2) PathSegments
func PathSegmentsJoin3[T1, T2, T3 ~string](a T1, b T2, c T3) PathSegments
```

### URL Join Functions

Each argument of `URLJoin*` may be a `string`, `URL`, `URLSegment` or
`URLSegments`; each argument of `URLSegmentsJoin*` may be a `string`,
`URLSegment` or `URLSegments`. Filesystem types are a compile error.
`URLJoin*` use `url.JoinPath` (see [URL](#url)) and return `(URL, error)`;
`URLSegmentsJoin*` use `path.Join`. Both use `/` on every OS.

```go
func URLJoin[T1, T2 urlJoinable](a T1, b T2) (URL, error)
func URLJoin3[T1, T2, T3 urlJoinable](a T1, b T2, c T3) (URL, error)
func URLJoin4[T1, T2, T3, T4 urlJoinable](a T1, b T2, c T3, d T4) (URL, error)
func URLJoin5[T1, T2, T3, T4, T5 urlJoinable](a T1, b T2, c T3, d T4, e T5) (URL, error)

func URLSegmentsJoin[T1, T2 urlPathPart](a T1, b T2) URLSegments
func URLSegmentsJoin3[T1, T2, T3 urlPathPart](a T1, b T2, c T3) URLSegments
func URLSegmentsJoin4[T1, T2, T3, T4 urlPathPart](a T1, b T2, c T3, d T4) URLSegments
func URLSegmentsJoin5[T1, T2, T3, T4, T5 urlPathPart](a T1, b T2, c T3, d T4, e T5) URLSegments
```

**Example:**
```go
func buildPaths() {
    baseDir := dt.DirPath("/home/user")

    // Join accepts any string-like types
    subDir := dt.DirPathJoin(baseDir, "projects")
    configFile := dt.FilepathJoin(baseDir, "config.json") // or baseDir.JoinFilepath("config.json")

    // Fixed-arity versions for multiple components
    logFile := dt.FilepathJoin3(baseDir, "logs", "app.log")
}
```

---

## OS Wrapper Functions

`dt` wraps common `os` package functions with type safety.

### Directory Operations

```go
func MkdirAll(path dt.DirPath, perm os.FileMode) error
func MkdirTemp(dir dt.DirPath, pattern string) (dt.DirPath, error)
func RemoveAll(path dt.DirPath) error
```

### File Operations

```go
func CreateFile(path dt.Filepath) (*os.File, error)
func CreateTemp(dir dt.DirPath, pattern string) (*os.File, error)
func ReadFile(path dt.Filepath) ([]byte, error)
func WriteFile(path dt.Filepath, data []byte, perm os.FileMode) error
```

### Working Directory and Home

```go
func Getwd() (dt.DirPath, error)
func TempDir() dt.DirPath
func UserHomeDir() (dt.DirPath, error)
func UserConfigDir() (dt.DirPath, error)
func UserCacheDir() (dt.DirPath, error)
```

### Filesystem Introspection

```go
func DirFS(path dt.DirPath) fs.FS
```

**Example:**
```go
func setupApplicationDirs() (err error) {
    var homeDir dt.DirPath
    var configDir dt.DirPath

    homeDir, err = dt.UserHomeDir()
    if err != nil {
        goto end
    }

    configDir = dt.DirPathJoin(homeDir, ".config", "myapp")
    err = dt.MkdirAll(configDir, 0o755)
    if err != nil {
        goto end
    }

    tempDir, err := dt.MkdirTemp(dt.TempDir(), "myapp-*")
    if err != nil {
        goto end
    }
    defer dt.RemoveAll(tempDir)

end:
    return err
}
```

---

## Error Handling

`dt` uses the structured error system from the `doterr` package internally. We recommend you use `doterr` as well for consistent error handling throughout your applications.

**Reference:** See [`go-doterr`](https://github.com/mikeschinkel/go-doterr) for complete documentation on structured error metadata and chaining.

---

## Utility Functions

### File Status Checking

```go
func CanWrite(path dt.EntryPath) (bool, error)
func Stat[T pathPart](entry T) (os.FileInfo, error)       // also FSStat(fileSys, entry)
func StatFile(path dt.Filepath) (os.FileInfo, error)
func StatDir(path dt.DirPath) (os.FileInfo, error)
```

`pathPart` is a `string` or any go-dt path type. Each path type also has `Stat` and `Chtimes` methods; the functions serve generic code, which can't call those methods through a union constraint.

### File Time Operations

```go
func Chtimes[T pathPart](path T, atime, mtime time.Time) error
func ChangeFileTimes(path dt.Filepath, atime, mtime time.Time) error
func ChangeDirTimes(path dt.DirPath, atime, mtime time.Time) error
```

### Time Formatting Utilities

```go
func ParseTimeDurationEx(duration string) (time.Duration, error)
```

### Logging

```go
func Logger() *slog.Logger
func SetLogger(logger *slog.Logger)
func EnsureLogger()
func LogOnError(err error)
func CloseOrLog(closer io.Closer)
```

**Example:**
```go
func checkFileAccess(filePath dt.Filepath) (err error) {
    var info os.FileInfo
    var canWrite bool

    canWrite, err = dt.CanWrite(dt.EntryPath(filePath))
    if err != nil {
        goto end
    }

    info, err = dt.StatFile(filePath)
    if err != nil {
        goto end
    }

    fmt.Printf("File: %s, Writable: %v, Size: %d\n",
        filePath, canWrite, info.Size())

end:
    return err
}
```

---

## Companion Packages

### dtx (Experimental Extensions)

Experimental types and utilities under evaluation for potential inclusion in the main `dt` package. Safe for production use with strong compatibility guarantees, though subject to evolution when necessary.

**Key Features:**
- `GetWorkingDir()` — OS-aware working directory detection with hint support
- `IsZero()`, `IsNil()`, `IsNilable()`, `IsNilableKind()` — Type introspection helpers
- `Must()` — Panic on error helper for fail-fast patterns
- `Panicf()` — Formatted panic function
- `AssertType()` — Safe type assertion with panic fallback
- `TempTestDir()`, `SetTestEnv()` — Testing and environment helpers
- `EntryStatusError()` — Convert `EntryStatus` to error types

**Package:** [`go-dt/dtx`](dtx)

### dtglob (Glob Patterns)

Pattern-based file operations with glob-style matching and bulk copy operations.

**Key Features:**
- `Glob` — Type-safe glob pattern representation
- `GlobRule` — Single file copy operation specification
- `GlobRules` — Container for multiple rules with batch `CopyTo()` operation

**Package:** `go-dt/dtglob` _(if available in your installation)_

### appinfo (Application Metadata)

Standard interface for describing application metadata across the ecosystem.

**Key Features:**
- `AppInfo` interface — Contract for application metadata including name, version, config paths
- `New(Args)` — Create concrete `AppInfo` implementations
- Test helpers for verifying `AppInfo` implementations

**Package:** `go-dt/appinfo`

---

## Local Development

This repository holds several Go modules: the root `go-dt`, the publishable nested modules `dtx`, `appinfo` and `dtglob`, and the test and example modules beside them. The publishable modules require a **published** go-dt version and carry no `replace` directive, because a consumer never sees a replace — only the require — and a replace would let a wrong require go unnoticed.

To build every module from the code on disk, create a Go workspace:

```sh
just work
```

`just work` writes a `go.work` listing every directory that holds a `go.mod`, so it needs no edit when a module is added. Re-run it after adding one.

`go.work` is not committed (it is in `.gitignore`). CI builds and tests with `GOWORK=off`, against the versions each `go.mod` requires, so a change in a nested module that depends on an unpublished root change fails in CI until that root version is tagged and required. To see what CI sees locally, prefix a command with `GOWORK=off`:

```sh
cd dtx && GOWORK=off go test ./...
```

Each test or example module keeps exactly one `replace`, pointing at the module it tests, so CI tests the commit's code rather than the last published tag. `just tidy` runs `go mod tidy` in every module with `GOWORK=off`, and CI fails when any `go.mod` is not tidy.

Run `just` to list the other recipes (`test`, `test-all`, `lint`, `vet`, `examples`, `ci`, …).

---

## Objections

### Why do we need Domain Types at all?!?

| |                                                                                                                                                                                                                                                                         |
| --- |-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| **Short answer** | Shared types reduce friction and make codebases interoperate.                                                                                                                                                                                                           |
| **Longer answer** | When two packages both use a domain type like `dt.DirPath` they exchange values without constant type casting.<br> Using a 3rd package eliminates _dreaded_ import cycles. <br/>Using `dt` saves time, reduces bugs, and makes APIs easier to compose across teams. |
| **<nobr>Minimal adoption</nobr>** | Use a single type (for example `dt.Filepath`) at package boundaries.                                                                                                                                                                                                    |
| **<nobr>Compatibility angle</nobr>** | Stable shared types are a stronger guarantee than ad-hoc local types that can drift or be renamed.                                                                                                                                                                      |

### Why not define my own types per package?

| |                                                                                                                                                                                                                                                                                                                                                          |
| --- |----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| **Short answer** | You lose the **key benefit** of domains types: _interoperability._                                                                                                                                                                                                                                                                                       |
| **Longer answer** | Local types fracture the ecosystem because each package invents its own names and helpers.<br>Local types require constant type casting across packages. <br>`dt` aims to be the **stable**, no _(other)_ dependency. shared vocabulary. <br>You often **must** create your own 3rd package **to avoid import cycles** anyway, why not use `dt` instead? |
| **<nobr>Minimal adoption</nobr>** | Use `dt` types at package boundaries, keep internals local.                                                                                                                                                                                                                                                                                              |
| **<nobr>Compatibility angle</nobr>** | Shared stable types reduce breakage at integration points.                                                                                                                                                                                                                                                                                               |

### This is overkill for small libraries.

| | |
| --- | --- |
| **Short answer** | Small libraries benefit most from stable compatibility signals. |
| **Longer answer** | Small teams often ship faster and have fewer release resources, so breaking changes are more costly.<br>A small set of stable types reduces downstream churn. |
| **<nobr>Minimal adoption</nobr>** | Use only 1-2 core types and ignore the rest. |
| **<nobr>Compatibility angle</nobr>** | A tiny stable surface is easier to preserve than a large, implicit one. |

### Why not just use plain strings?

| |                                                                                                                                                                                                                                                                                           |
| --- |-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| **Short answer** | Types encode intent and reduce mistakes.                                                                                                                                                                                                                                                  |
| **Longer answer** | `string` does not tell readers or tooling whether the value is a filename, a URL, or an identifier.<br>`dt` types make intent explicit and enable safe helper methods.<br>Validating `Parse<type>()(<type>,error)` funcs for each type make baked-in assumptions explicit and actionable. |
| **<nobr>Minimal adoption</nobr>** | Replace only the most error-prone `string` fields in public APIs.                                                                                                                                                                                                                         |
| **<nobr>Compatibility angle</nobr>** | Stable types keep public contracts clear even as internals change.                                                                                                                                                                                                                        |

### I do not want to teach new developers a new way.

| |                                                                                                                                                              |
| --- |--------------------------------------------------------------------------------------------------------------------------------------------------------------|
| **Short answer** | Use a small set and let [tooling](https://github.com/mikeschinkel/gomion) teach the rest.                                                                    |
| **Longer answer** | A handful of domain types is easy and obvious to learn. <br>Method-based API are discoverable in IDEs.<br>Linters can enforce conventions at the boundaries. |
| **<nobr>Minimal adoption</nobr>** | Use only the types that already map to your domain language.<br>Start with `dt.DirPath` and `dt.Filepath`, for example.                                      |
| **<nobr>Compatibility angle</nobr>** | Clear, stable types reduce downstream friction and support burden.                                                                                           |

## Governance & Community

`dt` is **very** open to collaboration; we are actively seeking it. Our intention is to recruit enough active contributors that governance can eventually move to a dedicated GitHub organization. The aim is a community-led defacto-standard that remains practical, stable, and inclusive.

If you share this vision — whether as a library author, contributor, or just a developer who’s tired of having to use a `string` type instead of a bespoke domain type becausthe friction is just too great — start or join a discussion and/or submit a pull requestto help drive what `dt` can become.

---

## License

MIT License — see [LICENSE](LICENSE) for details.
