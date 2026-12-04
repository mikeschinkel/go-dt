# E-2751 findings: what each go-dt type means, from its uses

Six parallel passes read go-dt's own code (doc comments, Parse/Validate functions, methods, README, tests) and every use in the 490 tracked Go files that import go-dt: go-pkgs siblings, gomion, xmlui, endless and go-cli. Each entry below gives a **proposed definition**, the **evidence it rests on** (`path:line`), **contradicting uses**, and, where the evidence leaves a real choice, an **open question for Mike**. Unprefixed paths are relative to the go-dt repo. The main session confirmed the headline claims (URLSegment, URL, Expand, CopyToDir, RelFilepath.ToSlash) against the source.

## Cross-cutting findings

1. **Enforced vs assumed is the main gap.** Many Parse functions check only "not empty": ParseURLSegment, ParseDirPath, ParseEntryPath, ParseIdentifier. Some check nothing at all: ParseURL and ParseFilepath (each a TODO), ParseRelDirPath and ParsePathSegments. ParseFilename doesn't exist, although the README shows it. So most definitions are today only doc comments and naming, and the proposed definitions describe intent, not behavior.
2. **Callers cast and rarely parse.** For example there are 219 `dt.DirPath(` casts against 20 `ParseDirPath` calls. Only 2 of 87 RelFilepath conversions parse. go-gitutil never calls a `ParseGit*` or Validate. Values from CLI flags, env vars, git output and directory names enter the types unchecked. That is how the contradictions below arise.
3. **The separator is unsettled for relative path types.** `ParseRelFilepath` uses `fs.ValidPath` (`/` only). RelFilepath's methods, the Join helpers and `PathSegments.Split` use the OS separator. `URLSegment.HasDotDotPrefix` routes through EntryPath and so uses the OS separator too. Callers do both: gomion appends `"/"`, and go-nextver calls `FromSlash` first.
4. **"Single segment" types are single in every caller, but nothing enforces it.**
   - **URLSegment:** every caller uses exactly one segment (Mike's guess holds). The stricter `dtx.URLPathSegment`, which does reject `/`, has zero callers.
   - **PathSegment:** never multi-segment in callers either, but `"."` is used as one.
   - **Filename:** always a single element in callers, and the extension is optional.
5. **Absolute or relative.** DirPath, Filepath and EntryPath are documented and tested as "absolute or relative", and go-dt never cleans them or makes them absolute. RelFilepath can escape its base: go-dt's own `Rel()` returns `../x`. Only Parse and ValidPath reject `..`.
6. **Zero-caller and declared-but-unimplemented types.**
   - **Declared but unimplemented:** HostPort, PortNumber, ServiceName and ScopedIPv6Address. Each Parse returns ErrNotYetSupported.
   - **Network and email types with zero callers:** every one except InternetDomain and Mailbox.
   - **Others with zero callers:** VersionLabel, the Parse*Args structs, GitShortObjectID, GitRevisionTypes, RelPath, EntryStatusFlags, dtx.EntryPaths, dtx.URLPathSegment and the Darwin/Linux/Windows PathSegment types, dt.Config (duplicated by cliutil.Config), and appinfo.Test (ships in the non-test build).
7. **Not types at all:** `dt.TestSegment`, `dtx.Key` and `dtx.Value` are test fixtures in `_test` packages. Drop them from any inventory.

## Bugs found in passing (not definition questions; listed so Mike can decide whether to file them)

| Where | Bug |
|---|---|
| go-dt `entry_path_ext.go` | `Expand`/`Normalize`: `"../foo"` becomes `Abs("..")`, because `filepath.Dir` runs on the input; `"..foo"` takes the same branch. DirPathScanner depends on it. |
| go-dt `filepath_ext.go` | `Filepath.CopyToDir` checks the *source's* status, not the destination's, so copying a regular file always returns ErrIsADirectory. |
| go-dt `rel_filepath.go` | `RelFilepath.ToSlash(baseDir)` ignores its receiver and returns `baseDir`. |
| go-dt `RelPath.Abs()` | Returns an absolute path typed as `RelPath`. |
| go-dt dtx DirPathScanner | `NewDirPathScanner` drops Logger and ignores `args.DirPath`. On a walk error it calls `de.DirPath()` on a nil entry and panics. gomion is exposed on a permission-denied directory. |
| go-dt `dtx.SafeMap` | `Len`, `ToMap` and `Clone` read without the lock, so they race with Set and Delete. |
| go-dt `dtglob` | An optional GlobRule swallows *every* error, not just "no match". `computeDestPath` breaks on patterns like `src/*/**`. |
| go-dt `dtx.ParseWindowsPathSegment` | Returns a value and an error together when the input ends in a space or a period. |
| go-dt `dtx.NewStringBuilder` | Returns a copied `strings.Builder`, which fails if the copy is taken after writing starts. |
| go-gitutil `repo.go` | Stores `"HEAD"` in a GitBranchName when HEAD is detached, a value Validate rejects. |
| go-gitutil `repo.go`, `repo_core.go` | `%(refname:short)` / `symbolic-ref --short` yield `heads/main` when a tag `main` exists. `ToRef()` then gives `refs/heads/heads/main`. |
| go-gitutil `repo_core.go` | Casts `branch.<b>.remote` to GitRemoteName unchecked. It can be `.` or a URL. |
| go-gitutil / gomion `CurrentRemoteURL` | Stores scp-style `git@host:org/repo.git` in dt.URL. `url.Parse` rejects it, so `URL.Parse`/`Join` fail. |
| xmlui `minion/demos.go` | `dt.InternetDomain(dirName)` holds a `url.URL.Host` value (localhost, an IP, host:port) that InternetDomain rejects. |
| xmlui `minion/parse.go` | Parses the tag from `raw.Source.Branch`. |
| gomion `gompkg/commit_plan.go` | The error branch after `ParseRelDirPath` can never run. |
| go-goutil `verify.go` | Stores a possibly absolute DirPath as RelDirPath. |
| go-dt README / godoc | Shows a non-existent `ParseFilename`. Misstates the EntryStatus constant and DirEntry method names. The DirEntry doc comment sits above `ParseEntryPath` instead of the type. |

## Decisions the docs task needs from Mike (details in each entry)

- **Separator:** is the canonical separator for RelFilepath and PathSegments/RelDirPath `/` or the OS separator?
- **Escaping:** may `Rel`/`Join` return an escaping RelFilepath, or should they return an error?
- **URLSegment:** should ParseURLSegment reject `/` (and fold in or drop dtx.URLPathSegment)? Should HasDotDotPrefix become `== ".."`?
- **URL:** is it absolute-only? Do scp-style git remotes belong in it, or in a separate GitRemoteURL type?
- **Identifier:** is it a programming-language identifier (enforce it, and move gomion IDs and git refs elsewhere) or an opaque ID token? go-dt currently describes it three different ways.
- **Version:** is `""` a documented "absent" value (as callers use it), or should those fields be `*dt.Version`?
- **DirPath:** absolute or relative as now, or absolute after Parse? Is a trailing separator forbidden except on roots?
- **RelDirPath vs PathSegments:** keep RelDirPath as an alias, make it a distinct validated type, or drop one name?
- **PathSegment:** is `"."` valid?
- **Tilde types:** is a TildeDirPath "a display form that may lack `~`" (what `ToTilde(OrFullPath)` returns), or should OrFullPath return a DirPath?
- **Network types:** whether to add `example`, `onion`, `alt` and `internal` to the special-use list. Whether DNSName accepts a `*` label or drops its x509 reference. Whether Hostname lower-cases names.
- **Git:** should GitRemoteName reject a leading `-`?
- **Dead types:** delete or keep the zero-caller types listed in point 6.

---

## Absolute and general filesystem paths

Paths below: go-dt files are relative to the go-dt worktree root
(`go-dt`); caller paths are relative
to ``.

**Key answer for the family.** No type in this family is absolute-only. go-dt documents and tests
DirPath, Filepath and EntryPath as "absolute **or** relative" (`dir_path.go`, `filepath.go`,
README.md, `test/dirpath_test.go` "valid relative path" passes). The only validation is
`ParseEntryPath`/`ParseDirPath`, which rejects `""` (ErrEmpty) and expands `~` / `~/…`.
It does **not** clean, make absolute, strip a trailing separator or resolve `.`
(`dir_entry.go`; `ParseDirPath(".")` returns `"."`). `ParseFilepath` does no checking at all;
it is a cast with a `// TODO Add some validation here` comment (`filepath.go`). Normalization is opt-in, through
`Clean()`, `Abs()` and `Expand()`/`Normalize()`. `Expand` = tilde expansion + `Clean` + `Abs`
(`entry_path_ext.go`). Callers know this: they routinely call `.Clean().Abs()` or
`.Abs()` right after parsing (`gomion/gommod/gompkg/engine.go`,
`go-pkgs/go-gitutil/cached_worktree.go`). That `dtx` comment "DirPath values are assumed to
already satisfy their normalization invariants" (`dtx/dir_paths.go`) refers to invariants
that nothing defines or enforces.

---

### dt.DirPath
- **Proposed definition:** A non-empty OS-native path to a directory, absolute or relative,
  as given (not cleaned). A root (`/`, `C:\`) is the only value that should end in a separator. It
  may be `.`. `~` should not appear: a literal leading `~/` is expanded at parse time, and a
  value that keeps it unexpanded is a TildeDirPath. Case is preserved. The zero value means "unset".
- **Rests on:**
  - Enforced: `ParseDirPath` → `ParseEntryPath` (`dir_path.go`, `dir_entry.go`)
    rejects only `""` and expands `~`/`~/x` to an absolute home path. `~noslash` is kept literally
    (`test/dirpath_test.go`).
  - Assumed: doc "absolute or relative … zero value is valid but does not refer to any real
    directory" (`dir_path.go`). Tests use relative values `"a/b"` (`dir_path_test.go`)
    and fuzz seeds with trailing slashes, `//`, `..` and `./` (`test/fuzz_test.go`), which
    are checked only for "no panic".
  - No trailing separator assumed: `EnsureTrailSep()` exists (`dir_path_ext.go`) and callers
    add one before a prefix test, because `HasPrefix` is a plain string prefix
    (`dir_path.go`): `go-pkgs/go-gitutil/cached_worktree.go`,
    `gomion/gommod/gitutils/cached_worktree.go`, `go-cli/go-nextver/nextver/gitutils/repo.go`,
    `xmlui/localsvr/xmluisvr/minion/site_installer.go`. `go-pkgs/go-cliutil/writer.go`
    appends `"/"` to a DirPath. The one deliberate trailing-separator value is a volume root
    (`go-pkgs/go-cfgstore/cstest/cstest.go`).
  - Callers: 1039 refs / 280 files. Literals are almost all absolute (`/home/user/repos/myrepo`
    etc.). 20 `dt.ParseDirPath(` calls vs 219 raw `dt.DirPath(` casts. Casts take raw CLI flags
    and env vars without checking: `endless/internal/dbcontext/dbcontext.go`,
    `xmlui/cli/xmluicli/clicmds/serve_web.go`.
- **Contradicting uses:**
  - Relative values: `go-pkgs/go-fsfix/test/fsfix_test.go` (`"my-repo/.git"`,
    `"internal/widgets"`). `gomion/gommod/gompkg/init.go` and `engine.go` parse `"."`.
    These fit the doc, but they mean DirPath overlaps RelDirPath.
  - The type carries tilde handling: `IsTidlePath()` (sic) and `TrimTilde()` (`dir_path_ext.go`).
    Ten caller `.Expand()` calls, e.g. `gomion/gommod/gomcfg/commit_plan_v1.go`, which casts a
    DirPath to EntryPath to expand it.
  - Bug: `Expand`/`Normalize` turn `"../foo"` into `Abs("..")` and `"..foo"` into cwd, because
    `case s[:2] == ".."` runs `filepath.Dir(s)` (`entry_path_ext.go`). The tests have no
    `..` case (`entry_path_test.go`).
  - `Normalize()` doc says it "returns an absolute directory path" (`dir_path_ext.go`), but
    `ParseDirPath` does not, and `dtx.DirPathScanner.Scan` relies on Normalize.
- **Open question for Mike:** Should DirPath stay "absolute or relative" with RelDirPath as an
  opt-in narrowing, or should it become absolute-after-Parse (ParseDirPath = Expand)? Should a
  trailing separator be forbidden except on roots, so that `HasPrefix` can be made
  segment-aware?

### dt.Filepath
- **Proposed definition:** A non-empty OS-native path to a (regular) file, absolute or relative,
  whose last element is a Filename. It is not cleaned. It may also be an `fs.FS`-relative path
  (slash-separated, no leading `/`) when used with the `fileSys ...fs.FS` methods.
- **Rests on:**
  - Enforced: nothing. `ParseFilepath` is a cast with a TODO (`filepath.go`).
  - Assumed: "an absolute or relativate filepath with filename including extension if
    applicable" (`filepath.go`). `Base()` returns a Filename and `Dir()` a DirPath
    (`filepath.go`). `ReadFile(fileSys...)` and `Stat(fileSys...)` pass the path to an fs.FS
    (`filepath.go`). `ValidPath()` uses `fs.ValidPath`, which rejects absolute paths
    (`filepath.go`).
  - Callers: 345 refs / 142 files. 13 `ParseFilepath` calls, all on config or CLI strings, e.g.
    `xmlui/localsvr/xmluisvr/parse.go`, `gomion/gommod/gompkg/init.go`. 41 raw casts.
- **Contradicting uses:**
  - `dt.Filepath("op").LookPath()` (`go-pkgs/go-secrets/resolve.go`) uses a bare command name
    as a Filepath.
  - `xmlui/.../duckdb.go` and `sqlite3.go` parse a DB connection string as a Filepath.
  - `Filepath.HasSuffix(suffix DirPath)` (`filepath.go`) takes a DirPath as the suffix, so the
    types do not line up.
  - Bug: `CopyToDir` stats the **source** rather than `dest`. A regular-file source therefore
    always returns ErrIsADirectory (`filepath_ext.go`).

### dt.Filename
- **Proposed definition:** One path element naming a file. It contains no separator and is not
  `""`, `.` or `..`. An extension is optional (`"gomion"`, `"index"` are valid). Case is
  preserved.
- **Rests on:**
  - Enforced: nothing. There is no Parse function, although README.md shows
    `dt.ParseFilename("config.json")`, which does not exist.
  - Assumed: README "Filename without any path component" (README.md). go-dt builds a
    Filename only through `filepath.Base` (`filepath.go`, `rel_filepath.go`,
    `dir_entry.go`), so go-dt-made values never contain a separator.
  - Callers: 45 refs / 20 files, nearly all constants: `"go.mod"`, `".gitignore"`, `"index"`,
    `"staged.patch"`, and `ExeName` values without an extension (`gomion/gommod/gomion/const.go`,
    `go-pkgs/go-cliutil/cmd_runner.go` via `filepath.Base(os.Args[0])`). No caller value with
    a separator was found.
- **Contradicting uses:**
  - `Filename.ReadFile` / `OpenFile` (`filename.go`) open the name relative to the cwd, so
    a Filename acts as a relative path there.
  - `go-pkgs/go-gitutil/const.go` puts `dt.Filename | dt.RelFilepath` in one constraint and
    casts a Filename to EntryPath (``).
  - README.md lists a `String()` method that does not exist.

### dt.EntryPath
- **Proposed definition:** The same shape as DirPath/Filepath (non-empty, OS-native, absolute or
  relative, not cleaned), for an entry whose kind (file, dir or other) is unknown or does not
  matter. It is the common base type that DirPath and Filepath convert to and from.
- **Rests on:**
  - Enforced: `ParseEntryPath` rejects only `""` and expands tildes (`dir_entry.go`).
  - Assumed: "EntryPath can be a Filepath or a DirPath" (`entry_path.go`). Most DirPath and
    Filepath methods delegate through `EntryPath(x)` (`dir_path.go`, `filepath.go`).
  - Callers: 25 refs / 11 files. `ParseEntryPath` has 0 caller uses.
- **Contradicting uses:**
  - URL request paths: `xmlui/localsvr/xmluisvr/server_handlers.go` store `r.URL.Path`
    (leading `/`, slash-separated) as an EntryPath and then join it under webroot. That value
    looks absolute but is used as relative.
  - Gitignore patterns with a trailing `/`: `go-pkgs/go-gitutil/const.go` (`ps + "/"`).
  - A DB connection string: `xmlui/localsvr/xmluisvr/dbpkg/database.go`.
  - README.md says EntryPath has no `IsFile()`/`IsDir()`, but both exist
    (`entry_path_ext.go`).

### dt.DirEntry
- **Proposed definition:** One entry yielded by a directory walk. `Root` is the walked DirPath
  exactly as passed (absolute or relative). `Rel` is the entry's path relative to Root, always
  relative, with `"."` for the root itself. `Entry` is the underlying fs.DirEntry, and is nil when
  the walk reports an error before reading the entry.
- **Rests on:** Field docs (`dir_entry.go`). `WalkDir` yields the root with `Rel "."`
  (`walk_dir.go`), but `DirPath.Walk`/`WalkFS` does not yield the root
  (`dir_path_ext.go`). `DirPath()`, `Filepath()`, `Filename()` and `PathSegment()` panic
  on the wrong kind (`dir_entry.go`). Callers: 11 refs / 6 files, all as walk loop
  variables (e.g. `xmlui/localsvr/xmluisvr/minion/demos.go`,
  `gomion/gommod/gompkg/find_go_mods.go`).
- **Contradicting uses:**
  - The type's doc comment (`dir_entry.go`) sits above `ParseEntryPath`, not above
    `type DirEntry`, so godoc shows no doc for DirEntry.
  - `NewDirEntry` (`dir_entry.go`, used by `DirPathRead`) sets `Rel = entry.Name()`, which
    is consistent.
  - The two walkers disagree about yielding the root.
  - README.md lists `Name()`, `Status()`, `IsSymlink()` and `Info()`, none of which
    exist.

### dt.EntryStatus
- **Proposed definition:** A closed enum that classifies what a path refers to. The zero value
  means invalid/uninitialized. `IsEntryError` means a non-ENOENT error occurred and is
  accompanied by an error. `IsMissingEntry` means it does not exist (with no error). The remaining
  values are file, dir, symlink (only returned under DontFollowSymlinks), socket, pipe, device and
  unclassified.
- **Rests on:** `entry_status.go`. `GetEntryStatus` (`entry_path_ext.go`).
  `Status` maps ErrNotExist to IsMissingEntry with a nil error (`entry_path_ext.go`).
  Callers: 8 refs / 8 files, e.g. `go-pkgs/go-logutil/writers.go`,
  `gomion/gommod/gomtui/types.go`.
- **Contradicting uses:**
  - `dtx.EntryStatusError` (`dtx/entry_status.go`) has no case for IsSymlinkEntry or
    IsEntryError, so they fall through to "unclassified".
  - README.md gives the constant names as `FileEntry`, `DirEntry`, `SymlinkEntry` and
    `UnknownEntry`. The real names are `IsFileEntry` etc., and no "Unknown" constant exists.

### dt.EntryStatusFlags
- **Proposed definition:** A bit set of options for `Status`. The zero value means follow
  symlinks (os.Stat). The only defined bit is `DontFollowSymlinks` (os.Lstat).
- **Rests on:** `entry_path_ext.go`. Only `flags[0]` is consulted, so further variadic
  flags are ignored (`entry_path_ext.go`). **Zero callers.**
- **Contradicting uses:** None found.

### dt.EntryModeFunc
- **Proposed definition:** A callback that, given a destination EntryPath, returns the permission
  bits to create it with. 0 means "preserve the source's mode".
- **Rests on:** `copy_options.go`. Applied in `CopyTo` (`filepath_ext.go`).
  `UnixModeFunc` returns 0755 for directories and 0644 otherwise (`copy_options.go`).
  Callers: 2 refs / 1 file (`xmlui/localsvr/xmluisvr/minion/copy_job.go`).
- **Contradicting uses:** `UnixModeFunc` detects a directory by `HasSuffix("/")`, which hardcodes
  `/` (wrong on Windows), on a path type that otherwise carries no trailing separator. `CopyTo`
  only ever passes a file destination, so the directory branch is dead there.

### dt.CopyOptions
- **Proposed definition:** Options for `Filepath.CopyTo` / `CopyToDir` / `dtglob.GlobRules.CopyTo`.
  `Overwrite` allows replacing an existing destination. `DestModeFunc` picks the destination
  mode (nil = preserve the source). Nil `*CopyOptions` = the zero value.
- **Rests on:** `copy_options.go`, `filepath_ext.go`, `dtglob/copy.go`.
  Callers: 2 refs / 2 files (`xmlui/mcpsvr/xmluimcp/mcppkg/analytics.go`,
  `xmlui/localsvr/xmluisvr/minion/copy_job.go`).
- **Contradicting uses:** None in callers. The CopyToDir bug is described under Filepath.

### dt.FilepathGetter
- **Proposed definition:** An interface for a value that knows the file it is backed by, such as
  a log handler's output file.
- **Rests on:** `filepath.go`. Implemented by `go-pkgs/go-logutil/json_file_logger.go`
  and type-asserted at ``. There is a test double at `xmlui/mcpsvr/test/server_test.go`.
  3 refs / 2 files.
- **Contradicting uses:** None found.

### dt.UserHomeDir / GetUserHomeDir / Getwd / TempDir / UserConfigDir / UserCacheDir
- No types of their own. All return DirPath cast from `os.*` (`os.go`), so in practice those
  values are absolute and cleaned, without a trailing separator. `GetUserHomeDir` panics unless
  `EnsureUserHomeDir` ran first (`user_home_dir.go`).

### dtx.DirPaths
- **Proposed definition:** An ordered list of DirPath with `Unique()` (exact string equality) and
  `Join(sep)`.
- **Rests on:** `dtx/dir_paths.go`. Callers: 1 (`gomion/gommod/gompkg/find_go_mods.go`,
  for a message). Because DirPath is not normalized, `Unique` treats `a/`, `a` and `./a` as
  distinct, despite its doc comment's assumption.
- **Contradicting uses:** None found.

### dtx.EntryPaths
- **Proposed definition:** An ordered list of EntryPath, with `Unique`, `DirPaths()` and
  `Filepaths()` (unchecked casts).
- **Rests on:** `dtx/entry_paths.go`. **Zero callers.**
- **Contradicting uses:** None found.

### dtx.DirPathScanner / dtx.DirPathScannerArgs
- **Proposed definition:** A recursive walker over one DirPath. The DirPath is normalized to
  absolute (`Normalize`) and the walker yields absolute EntryPaths of regular files (or all
  non-dir entries if `IncludeNonRegularFiles`), filtered by `SkipPaths` (base names that prune
  descent), `SkipDirFunc`, `SkipEntryFunc` and an optional `ParseEntryFunc` transform. Results are
  collected and/or written per `MatchBehavior`.
- **Rests on:** `dtx/dir_path_scanner.go`. Callers: no direct type references.
  `NewDirPathScanner` is used once (`gomion/gommod/gompkg/find_go_mods.go`).
- **Contradicting uses / defects:**
  - `NewDirPathScanner` ignores `args.DirPath` (it uses its `dp` parameter) and never copies
    `args.Logger` (`dir_path_scanner.go`).
  - On a walk error it calls `de.DirPath()`, which panics when `Entry` is nil
    (`dir_path_scanner.go` with `dir_entry.go`). gomion passes a Writer, so a
    permission-denied directory would panic.
  - `SkipDirFunc` returning true means "don't emit this dir", not "don't descend". gomion returns
    true for every directory and calls `de.SkipDir()` itself to prune
    (`find_go_mods.go`).
  - Comments still say "go.mod" (`,:127,:181`), left over from gomion. The `TOOD` mentions a
    `ds.DirPaths` field that does not exist (``).

### dtx.SkipEntryFunc
- **Proposed definition:** `func(root DirPath, de *DirEntry) bool`, a predicate where true means
  exclude this entry from the results. It may call `de.SkipDir()` to prune.
- **Rests on:** `dtx/dir_path_scanner.go`. Used in gomion `find_go_mods.go` via the
  Args fields. 0 named references.
- **Contradicting uses:** None found beyond the SkipDirFunc naming issue above.

### dtx.ParseEntryFunc
- **Proposed definition:** `func(entry EntryPath, root DirPath, de DirEntry) EntryPath`, which
  maps each matched (absolute) entry path to the path to report, e.g. to its parent dir.
- **Rests on:** `dtx/dir_path_scanner.go`. 1 ref (`gomion/gommod/gompkg/find_go_mods.go`,
  passed through). The archived use returned `ep.Dir()` (`gomion/gommod/gomcmds/.archive/scan_cmd.go`).
- **Contradicting uses:** None found. The name "Parse" is a misnomer; it is a transform.

### dtx.EntryStatus
- Not a distinct type. dtx has only the function `EntryStatusError(dt.EntryStatus) error`
  (`dtx/entry_status.go`); see dt.EntryStatus for its missing cases.
## Relative paths, segments and tilde paths

Paths are relative to the go-dt worktree `go-dt` unless they start with a project name (`gomion/`, `go-pkgs/`, `xmlui/`, `go-cli/`).

**Separators across the family.** No type in this family picks one separator consistently:

| Type | go-dt enforces | go-dt methods assume | callers store |
|---|---|---|---|
| RelFilepath | `/` only (`fs.ValidPath` in `ParseRelFilepath`) | OS (`filepath.Dir/Base/Rel/Join`) | mostly `/` (git output), some OS (`filepath.Join`) |
| RelPath | nothing | OS (built by `filepath.Join` in WalkDir) | OS (only through `DirEntry.Rel`) |
| PathSegments / RelDirPath | nothing | OS (`Split`, `Segment`, `Normalize`, `Escapes`, `ParentPath`) | both: gomion hard-codes `"/"`; go-goutil tests use `FromSlash` |
| PathSegment | nothing | n/a | no separator in practice |
| Tilde* | OS (Windows converts `/` to `\`; Unix rejects `~\`) | OS (`"~"+os.PathSeparator`) | OS |

**Evidence for the open tasks.**

- **ParsePathSegments validates nothing.** `dir_path.go` is `// TODO: Add validation` and returns `PathSegments(s), nil`. `ParseRelDirPath` (`dir_path.go`) only delegates to it. The function has 0 callers. `ParseRelDirPath` has 1, at `gomion/gommod/gompkg/commit_plan.go`, which wraps its error in `dt.ErrInvalidRelDirPath`, a branch that can never run. `errors.go` defines `ErrInvalidRelDirPath` ("invalid relative directory segment") and makes `ErrInvalidPathSegments` an alias of it. go-dt itself never returns that sentinel.
- **IsLocal.** No caller uses `filepath.IsLocal` (0 hits), and go-dt does not use it either. The "may not escape" checks are scattered:
  - `ParseRelFilepath` and `RelFilepath.ValidPath()` use `fs.ValidPath` (`rel_filepath.go`), which is slash-only and not OS-aware. On Windows it accepts `a\..\..\x`, and it rejects `./a`, `a/` and `a//b`.
  - `PathSegments.Escapes()` (`path_segments.go`) is a prefix check only. It misses `a/../../x`, absolute paths, and `../` written with `/` on Windows.
  - `EntryPath.HasDotDotPrefix()` (`entry_path_ext.go`) does the same prefix check. go-fsfix calls it (`go-pkgs/go-fsfix/root_fixture.go`) on a PathSegments instead of using `Escapes()`.
  - Callers: `Escapes()` 1 (`go-cli/go-nextver/nextver/analyzer.go`), `ValidPath()` 1 (`go-pkgs/go-cfgstore/config_store.go`), `ParseRelFilepath` 2 (gomion `parse.go`, `plan_takes.go`).
  - `filepath.IsLocal` would fit what callers want: it is OS-aware, catches `..` anywhere and rejects absolute paths and reserved names.

### dt.RelFilepath
- **Proposed definition:** A path to a file, relative to some base directory the context implies (usually a repo or module root). It is never absolute, never empty, and never escapes its base through `..`. In stored and serialized form it uses `/` (the `io/fs` form), and the methods convert to the OS form when they touch the disk. The last element names a file, never a directory.
- **Rests on:**
  - `rel_filepath.go`: `ParseRelFilepath` rejects empty values and anything that fails `fs.ValidPath`. That means no leading `/`, no `.` or `..` elements, no empty elements, no trailing `/`. This is the only enforcement, and it is slash-only.
  - `rel_filepath.go`: the doc comment says "relativate filepath with filename including extension".
  - `README.md` says it "validates that the path does not attempt to escape ... using `../`". Only the Parse function and `ValidPath()` do that. A plain conversion does not.
  - Callers: 469 refs in 112 files. Of the 87 conversions `dt.RelFilepath(x)` in 43 files, nearly all are unvalidated, and most hold git output (always `/`). Examples: `go-pkgs/go-gitutil/staged.go`, `file_status.go`, `diff_parser.go`, `repo.go`, and the gomion copies in `gomion/gommod/gitutils/`. The literals in tests and examples (`"cmd/main.go"`, `"gommod/run.go"`) are all slash-form and local.
  - Only 2 callers go through `ParseRelFilepath`.
- **Contradicting uses:**
  - go-dt itself can produce escaping values:
    - `RelFilepath.Rel()` (`rel_filepath.go`) and `Filepath.Rel()` (`filepath.go`) return `filepath.Rel` output, which can be `../x`.
    - `RelFilepathJoin*` (`join.go`) use `filepath.Join`, so on Windows they give OS separators and accept `..`.
  - Methods are OS-form, Parse is slash-form. `Dir()` returns an absolute-capable `DirPath`, not a `RelDirPath`.
  - Bug: `ToSlash(baseDir)` (`rel_filepath.go`) ignores its receiver and returns `baseDir` converted.
  - Directories stored as RelFilepath:
    - teatree folder nodes: `go-pkgs/go-tealeaves/teatree/file_tree.go`.
    - the root node, whose path is `","` or `RootPath`: `file_tree.go`.
    - `gomion/gommod/gompkg/gomion_dir.go`: `RelFilepath(gomionDir.Base())`, where `.gomion` is a directory.
    - `file_intent_model.go` converts `file.Path` into a `RelDirPath`.
  - Empty values: `RelFilepath("")` at `gomion/gommod/gomtui/file_intent_tree.go` and `file_intent_tree_model.go`.
  - OS-form values from `filepath.Join`: `gomion/gommod/gomcmds/test/repo_test.go`.
  - Fuzzers feed arbitrary strings in: `go-pkgs/go-fsfix/test/fuzz_test.go`.
- **Open question for Mike:** Is the canonical form `/` (to match `fs.ValidPath` and git) or OS (to match the methods and Join)? And should `Rel()`/`Join` be allowed to return an escaping RelFilepath, or should they return an error?

### dt.RelPath
- **Proposed definition:** A relative path to an entry of unknown kind (file or directory) below a walk root. It uses OS separators, and `.` means the root itself.
- **Rests on:**
  - `rel_path.go`: "can be a RelFilepath or a PathSegments".
  - `dir_entry.go`: `DirEntry.Rel` is documented as "relative to the fs.FS root / Root. It is always relative." go-dt builds it with `filepath.Join` (`dir_path_ext.go`, `walk_dir.go`), so it is OS-form.
  - It has no Parse function and no validation.
  - It has **0 direct caller references**. Callers reach it only through `DirEntry.Rel`, at about 10 sites, for example:
    - `gomion/gommod/gomcfg/commit_plan_v1.go` (`entry.Rel.Dir()`)
    - `go-pkgs/go-goutil/find_nested_modules.go`, which compares to `"."` and converts to RelDirPath/RelFilepath.
- **Contradicting uses:**
  - `RelPath.Abs()` (`rel_path.go`) returns an absolute path typed as `RelPath`.
  - `Readlink()` (`rel_path.go`) can return an absolute target as `RelPath`.
  - The README example (`README.md`) stores the result of `Abs()` in a RelPath.
- **Open question for Mike:** Should RelPath stay public, given that it has no direct users and only serves as the type of `DirEntry.Rel`? And should `Abs()` return `EntryPath`?

### dt.PathSegments
- **Proposed definition:** One or more filesystem path elements joined by a separator, describing a location relative to some base. It is not absolute (no leading separator or volume). The empty string and `.` both mean "the base itself". A trailing separator is tolerated. Leading `..` is possible, and `Escapes()` detects it.
- **Rests on:**
  - `path_segments.go`: "one or more path segments for a filesystem path".
  - `Split/Segment/Slice` use the OS separator (`path_segments.go`).
  - `IsRoot()` treats `""` and `"."` as root (`path_segments_ext.go`), and `test` asserts that `"/"` is not root (`path_segments_ext_test.go`).
  - `Escapes()` exists, so `..` values are expected but flagged.
  - `Normalize()` strips a leading `./`.
  - Producers: `DirPath.Rel`, `EntryPath.Rel`, `TrimTilde` (`dir_path.go`, `entry_path.go`, `tilde.go`).
  - It has no validation (see the open-task note above).
  - Callers: 92 refs in 39 files, for example:
    - fixture dir names (`go-pkgs/go-fsfix/dir_fixture.go`)
    - `LogPath = "logs"` in five apps
    - status/exclude scopes (`go-pkgs/go-gitutil/status.go`)
    - module rel dirs (`go-cli/go-nextver/nextver/analyzer.go`)
- **Contradicting uses:**
  - Tag-name prefixes typed as PathSegments: `go-pkgs/go-gitutil/repo.go` (`Tags(prefix)`) and `gomion/gommod/gompkg/require_check.go`. These are git ref prefixes, not filesystem paths.
  - Slash form hard-coded in callers: `gomion/gommod/gogit/module_scope.go` (`PathSegments(ModulePath) + "/"`), `module_with_state.go`, and `repo_setup_go_min.go` (`path.Join`). This contradicts the OS-separator `Split`.
  - `go-cli/go-nextver/nextver/result.go` calls `.FromSlash()` before joining, which treats the stored value as slash-form.
  - A leading-`/` strip workaround: `go-pkgs/go-cfgstore/cstest/cstest.go`. Its Windows branch can store `\foo` (`cstest.go`).
  - `DirPath.TrimPrefix` (`dir_path.go`) returns a RelDirPath that keeps a leading separator (`/a/b` minus `/a` gives `/b`).
- **Open question for Mike:** Is the separator OS or `/`? The `ToSlash`/`FromSlash` methods allow either, but `Split` assumes OS.

### dt.RelDirPath
- **Proposed definition:** The same type as PathSegments (`type RelDirPath = PathSegments`, an alias rather than a distinct type). It is the name to use when the value means "a directory relative to a repo or module root, with `""` meaning the root".
- **Rests on:**
  - `path_segments.go` (the alias).
  - `PathSegments.ErrKV()` uses the key `"rel_dirpath"` (`path_segments.go`).
  - `ErrInvalidPathSegments = ErrInvalidRelDirPath` (`errors.go`).
  - Callers: 130 refs in 45 files, overwhelmingly gomion and go-gitutil module paths with the comment `// "" for root`. Examples: `gomion/gommod/gogit/module_scope.go`, `go-pkgs/go-goutil/module_info.go`, `go-pkgs/go-goutil/verify_types.go`.
  - Usage differs by role: callers say RelDirPath for "module/dir relative to root" and PathSegments for "bag of segments" (fixture names, exclude lists, tag prefixes). The compiler does not enforce that split.
- **Contradicting uses:**
  - `go-pkgs/go-goutil/verify.go` stores `RelDirPath(moduleDir)` where `moduleDir` is a `DirPath` from `args.Modules[0]`, which may be absolute.
  - `gomion/gommod/gompkg/module_status.go` gets RelDirPath from `DirPathJoin(...)`.
  - Trailing slashes appear in caller data (`go-pkgs/go-gitutil/test/ignored_test.go` `"x.cache/"`, `create_test.go` `"skip2/"`).
  - Both separator forms appear: `go-pkgs/go-goutil/test/find_nested_modules_test.go` uses `FromSlash`, while gomion uses `/`.
- **Open question for Mike:** Should RelDirPath become a distinct type (directory, relative, may not escape), leaving PathSegments as the generic, unvalidated one? Or should one of the two names go away?

### dt.PathSegment
- **Proposed definition:** Exactly one path element: non-empty and containing no separator (`/`, or `\` on Windows). `.` is allowed, since callers use it to mean "the base dir itself". `..` should be rejected. The value is typically a fixed directory or file name, an app slug, or a config-dir name.
- **Rests on:**
  - `README.md`: "single path component".
  - `dtx.ParseOSPathSegment` returns `dt.PathSegment` and rejects `/` (and, on Windows, `\` and `:`) (`dtx/path_segments.go`).
  - The producers `DirPath.Base()`, `EntryPath.Base()`, `RelPath.Base()` and `DirEntry.PathSegment()` all yield a single element.
  - No dt-level validation exists.
  - Callers: 102 refs in 44 files, all single names:
    - `AppSlug`, `ConfigSlug` (`go-pkgs/go-cfgstore/config_dir.go`, five app `const.go` files)
    - `DotGitPath = ".git"`, `".gomion"`, `".archive"`
    - the `skipPaths()` list (`gomion/gommod/gompkg/find_go_mods.go`)
    - `EnsureDirs([]PathSegment{"demos"})`
    - go-cfgstore's test helper `validateUsername` rejects `/` and `\` in a PathSegment (`go-pkgs/go-cfgstore/cstest/dirs_provider.go`), which matches this definition.
  - No caller was found storing a multi-segment value.
- **Contradicting uses:**
  - go-dt's own methods treat it as a path: `TrimPrefix(DirPath)`, `MkdirAll`, `WriteFile`, `Status`, `Exists` and `RelFilepath()` (`path_segment.go`) operate on it as a cwd-relative path.
  - `RelFilepath.Split(sep)` takes any separator. `filepath.Base` can yield `"/"` or `"."`.
  - `"."` as a value: `xmlui/localsvr/xmluisvr/localsvr/const.go` (`WebrootPath`, `DBRootPath`).
  - URL and git parts typed as PathSegment: `xmlui/localsvr/xmluisvr/minion/demos.go` stores the GitHub org, repo, branch, tag and hash split from a URL path. Branch names may contain `/`. These are URLSegment or GitBranchName values.
  - `gomion/gommod/gomtui/file_intent_tree.go` stores `rootName` (a display label) in `teatree.BuildFileTreeArgs.RootPath dt.PathSegment`.
- **Open question for Mike:** Should `.` be a valid PathSegment (it is used as one), or should those constants become RelDirPath `""`?

### dt.TestSegment
- **Proposed definition:** Not a go-dt type. It is declared in `segments_test.go` in `package dt_test`, as a dummy `~string` for exercising the generic `SplitSegments` and related functions. It is not exported from `dt`.
- **Rests on:** `segments_test.go`. 0 callers.
- **Contradicting uses:** None found. Under ED-1650 it should move to `test/`, but that is out of scope here.

### dtx.DarwinPathSegment, dtx.LinuxPathSegment, dtx.WindowsPathSegment
- **Proposed definition:** A single path element that is valid on the named OS.
  - Darwin and Linux: non-empty, no `/`, no NUL, at most 255 runes. `.` and `..` are currently allowed.
  - Windows: non-empty, no control characters, none of `<>:"/\|?*`, no trailing space or period, not a reserved device name, at most 255 runes.
- **Rests on:**
  - `dtx/path_segments.go`. The file's own comment at line 13 says "AFAIK this is not in use anywhere".
  - `dtx/path_segments_test.go` covers `/`, `:` and empty only.
  - **0 callers** for all three types.
- **Contradicting uses:**
  - `validateNix` returns plain `errors.New` strings, not doterr sentinels (``). Windows uses `dt.Err*`.
  - `ParseWindowsPathSegment` does not `goto end` after the trailing-space or trailing-period errors (``), so it returns a non-empty value **and** an error.
  - `..` passes the Darwin and Linux validation but fails Windows, by way of the trailing-period rule.

### dt.TildeEntryPath
- **Proposed definition:** A home-relative path to an entry of unknown kind. It is exactly `~`, or `~` followed by the OS separator and an optional rest (`/` on Unix; `\` on Windows, which also accepts and normalizes `/`). Expanding it replaces `~` with the user's home directory.
- **Rests on:**
  - `tilde_entry_path.go`: `ParseTildeEntryPath` checks only the first two bytes. Its `// TODO: Add more validation` leaves the rest unchecked, so `..`, `//` and trailing separators all pass. `tilde_test.go` asserts that `~//deep//path` is kept as-is.
  - `ToTilde` (`tilde.go`) produces the form `"~"+os.PathSeparator+rel`.
  - `ParseEntryPath` uses `ParseTildeEntryPath` to detect tilde input (`dir_entry.go`).
  - Callers: 1 ref (`go-pkgs/go-doterr/cmd/sync-doterr/syncdoterr/to_tilde.go`).
- **Contradicting uses:** That caller builds it with `EntryPathToTilde(..., dt.OrFullPath)`. With `OrFullPath`, `ToTilde` returns the **untouched absolute path** typed as TildeEntryPath when the path is outside HOME (`tilde.go`). go-dt's own API therefore produces values that `ParseTildeEntryPath` would reject. `OrEmptyString` produces `""`, which Parse also rejects.

### dt.TildeDirPath
- **Proposed definition:** Same as TildeEntryPath, with the target being a directory. go-dt does not check the "directory" part.
- **Rests on:**
  - `tilde_dir_path.go` delegates to `ParseTildeEntryPath`.
  - `README.md`: "Directory path with tilde (~) prefix".
  - `DirPath.IsTidlePath()` (misspelled, `dir_path_ext.go`) and `DirPath.ToTilde`.
  - Tests: `tilde_dir_path_test.go`, `test/fuzz_tilde_dir_path_test.go`.
  - Callers: 6 refs in 3 files, all in gomion: `gomion/gommod/gompkg/discover_requires.go` (a JSON field `path`), `module_spec.go`, `module.go`.
- **Contradicting uses:**
  - Every caller producer uses `ToTilde(dt.OrFullPath)` (`gomion/gommod/gompkg/module_spec.go`), so repos outside HOME are stored, and serialized to JSON, as absolute non-tilde paths typed TildeDirPath.
  - `TildeDirPathJoin` (`join.go`) uses `filepath.Join`, which cleans `~/..` into `.` and can also drop the tilde form.
  - `dtx.TildeDirPaths.Unique` assumes "normalization invariants" (`dtx/tilde_dir_paths.go`) that Parse does not establish: `~/a` and `~//a` compare unequal.
  - `go-cli/go-nextver/nextver/analyzer.go` calls `DirPath.ToTilde()` with no option, so it is pinned to an older API.
- **Open question for Mike:** With `OrFullPath`, is a TildeDirPath "a display form that may or may not start with `~`"? If so, the Parse function is too strict. Or should `OrFullPath` return a `DirPath` instead?

### dt.TildeFilepath
- **Proposed definition:** Same as TildeEntryPath, with the target being a file.
- **Rests on:** `tilde_filepath.go` (delegates to TildeEntryPath) and `FilepathToTilde` / `Filepath.ToTilde`. It has **0 callers**.
- **Contradicting uses:** None from callers. It shares the `OrFullPath` and `OrEmptyString` issue above.

### dt.TildeOption
- **Proposed definition:** The policy `ToTilde` applies when the path is not under HOME, or is relative:
  - `OrEmptyString`: return `""`.
  - `OrFullPath`: return the input unchanged.
  - `OrPanic`: panic.
  - The zero value `UnspecifiedTildeOption` is invalid and panics.
- **Rests on:**
  - `tilde.go`: `String()`, the constants, and the panic on an unspecified option.
  - `tilde_test.go`: relative paths go down the "outside" branch too.
  - Callers: 0 refs to the type name. 4 use `dt.OrFullPath` (gomion `module_spec.go`, `commit_target_model.go`; `go-cli/go-nextver/nextver/cli.go`; sync-doterr `to_tilde.go`). None use `OrEmptyString` or `OrPanic`.
- **Contradicting uses:** None, but every caller passes `OrFullPath`, which is the option that breaks the Tilde* types' Parse contract.

### dtx.TildeDirPaths
- **Proposed definition:** A slice of `dt.TildeDirPath` with set-style helpers. It currently has only order-preserving `Unique()`.
- **Rests on:** `dtx/tilde_dir_paths.go`. Callers: 1, `gomion/gommod/gompkg/discover_requires.go`, a conversion used to dedupe.
- **Contradicting uses:** `Unique()` compares strings exactly, but nothing normalizes TildeDirPath values (see TildeDirPath above). The single caller's values may also be absolute paths (`OrFullPath`).
## URLs, identifiers and versions

Paths below are relative to the go-dt worktree
`go-dt` unless absolute.
Abbreviations: `xmlui/minion` = `xmlui/localsvr/xmluisvr/minion`,
`gompkg` = `gomion/gommod/gompkg`.

### dt.URL
- **Proposed definition:** An absolute URL with a scheme and (for hierarchical schemes) a host,
  such as `https://github.com/org/repo`, that `net/url.Parse` accepts. Not empty, not a relative
  reference. Today go-dt enforces nothing, so the honest current definition is "a string the
  caller believes is a URL"; scp-style git remotes (`git@host:org/repo.git`) are stored in it but
  are not URLs by its own doc comment.
- **Rests on:**
  - ENFORCES: nothing. `url.go` `ParseURL` just converts, with a TODO asking whether it
    must accept `git@hithub.com:org/repo.git` and whether a separate `dt.HTTPURL` is needed.
    No `Validate`/`Valid` method; no `ErrInvalidURL` sentinel.
  - ASSUMES: `url.go` "syntactically valid ... would be parsed without error by
    net/url.URL.Parse()". `url.Parse` accepts `""`, `"foo bar"`, `"/a/b"` (checked), so even that
    would admit relative refs and empty. `GET`/`HTTPGet` (`url.go`) and README's
    `fetchData` example (README.md) assume an absolute http(s) URL. `Join*`
    (`url.go`, `join.go`) use `url.JoinPath`, keep scheme/host/query, and error
    when the base does not parse; tests use only `https://x.com...` bases
    (`test/url_join_test.go`, `131-135`).
  - Callers (24 refs / 17 files): all literal values are absolute https
    (`GitHubRepoURL` consts in gomion `gomion/const.go`, xmlui cli/mcp `const.go`, go-stash
    `const.go`; `appinfo/app_info.go` `InfoURL`); downloads
    (`xmlui/minion/site_installer.go`), manifest `Schema` (`xmlui/minion/parse.go`),
    demo source URL validated by `url.Parse` *before* the cast (`xmlui/minion/demo_source.go`).
- **Contradicting uses:**
  - Git remote URLs: `go-gitutil/repo.go` and gomion `gitutils/repo.go`
    `CurrentRemoteURL` put `git remote get-url` output into `dt.URL` via `ParseURL`. That output is
    often scp-style `git@github.com:org/repo.git`, which `url.Parse` rejects ("first path segment
    in URL cannot contain colon", verified) and so `URL.Parse()`/`Join` fail on it. Consumers:
    `gompkg/build_dependency_tree.go`, `gompkg/repo_node.go` ("Git remote URL").
  - `xmlui/minion/demo_source.go` `urlToSlug` discards `Parse()`'s error and dereferences
    the result: relies on every `dt.URL` being parseable, which nothing guarantees.
  - `xmlui/minion/site_installer.go` builds a URL with `fmt.Sprintf` + cast rather than `Join`.
- **Open question for Mike:** Does `dt.URL` include scp-style git remotes (then it is not a
  `net/url` URL and the doc comment and `Join` are wrong for them), or should git remotes get
  their own type (e.g. `dt.GitRemoteURL`) and `ParseURL` require scheme + `url.Parse` success?
  And absolute-only, or relative references too?

### dt.URLSegment
- **Proposed definition:** Exactly one segment of a URL path: non-empty, no `/`, already
  percent-encoded, `\` an ordinary character; `.`/`..` allowed as values. This is what callers
  use it for (slugs, last path component), but go-dt neither states nor enforces "no `/`".
- **Rests on:**
  - ENFORCES: only non-empty (`url_segment.go`, `ErrInvalidURLSegment`+`ErrEmpty`).
  - ASSUMES: `url_segment.go` "a segment of a URL's path. It always uses "/" as its
    separator" — the second sentence only makes sense if it may contain separators.
    README.md "single URL path component". `URLSegments.Split/Segment/Slice/Base`
    (`url_segments.go`) return `URLSegment` values produced by splitting on `/`, so every
    value go-dt itself produces is single-segment. The compile-fail and join tests use
    single-segment values (`test/url_join_test.go`, `58`).
  - Callers (14 refs / 7 files), all single-segment in intent:
    `xmlui/minion/parse.go` slug from manifest via `ParseURLSegment`;
    `xmlui/minion/demo_source.go` last path part, or host; `site_installer.go` text
    after last `/` of `owner/repo`; `gompkg/module_path.go` + `module.go`
    `ModulePath.Split("/")` elements.
- **Contradicting uses:**
  - `url_segment.go` `HasDotDotPrefix` delegates to `EntryPath`, which tests for `".."` or
    `".." + os.PathSeparator` (`entry_path_ext.go`): it presumes the value can contain a
    separator, and uses the OS one (`\` on Windows), contradicting "always uses /" (E-2743 missed
    it).
  - `url_join_test.go` passes `URLSegments("foo/bar")` to `URLSegment.Contains`, and
    `urlPathPart` (`join.go`) treats `URLSegment` and `URLSegments` interchangeably; nothing
    stops `URLSegment("a/b")`.
  - `xmlui/minion/parse.go` accepts any non-empty slug, including one with `/`; the slug then
    becomes a filesystem directory name, `dt.DirPathJoin3(ConfigDir, DemosPath, Manifest.Slug)`
    (`xmlui/minion/site_installer.go`) — a `/` would nest directories, and a URL type is used
    as a filesystem segment.
  - `gompkg/module_path.go` `Split(sep string)` takes any separator, so with a sep other than
    `/` it would yield "segments" containing `/` (only caller passes `"/"`).
  - `xmlui/minion/demo_source.go` falls back to the host (`example.com`, possibly with
    `:port`) as a "URL segment".
- **Open question for Mike:** Should `ParseURLSegment` reject `/` (as `dtx.ParseURLPathSegment`
  already does), and should `HasDotDotPrefix` become `== ".."`?

### dt.URLSegments
- **Proposed definition:** One or more URL path segments joined by `/` (any OS), relative: no
  scheme, host, query or fragment; non-empty; percent-encoded. A leading or trailing `/` is
  tolerated, not canonical (`path.Join` in `Join*` strips the trailing one).
- **Rests on:**
  - ENFORCES: only non-empty (`url_segments.go`).
  - ASSUMES: `url_segments.go` "one or more segments of a URL's path, separated by "/"
    whatever the OS". `Base` follows `path.Base` (tests: `"api/v1/"`→`v1`, `"/"`→`/`, `""`→`.`,
    `test/url_join_test.go`). `Join*` use `path.Join`, which cleans and resolves `..`
    (`url_segments.go`, test line 106). README examples are all relative
    (`"api/v1/users/123"`, README.md). Nothing addresses `?` or `#`; `path.Join` would treat
    them as literal characters.
  - Callers (3 refs / 3 files): only xmlui `Repo` = GitHub `owner/repo`
    (`xmlui/minion/types.go`, `parse.go`, `demo_source.go`).
- **Contradicting uses:**
  - go-dt's own tests treat `""` as a usable value (`url_segments_test.go`) although
    `ParseURLSegments` rejects it.
  - Callers format it into URLs with `fmt.Sprintf("https://github.com/%s/archive/...")`
    (`xmlui/minion/demo_source.go`, `site_installer.go`) rather than `URL.Join`, and
    re-split it by hand (`site_installer.go`) rather than `Base()`.
- **Open question for Mike:** Leading `/` allowed (absolute path part) or not? Is `"/"` a valid
  value?

### dtx.URLPathSegment
- **Proposed definition:** One RFC 3986 URL path segment: non-empty, no `/`, valid
  percent-encoding (`url.PathUnescape` succeeds), at most 255 runes. Effectively the validated
  form of `dt.URLSegment`.
- **Rests on:** ENFORCES all of the above: `dtx/path_segments.go`. Errors are wrapped with
  `dt.ErrInvalidPathSegment` (a filesystem sentinel), not `ErrInvalidURLSegment`. Declared as
  `type URLPathSegment dt.PathSegment` (line 45), i.e. based on the filesystem segment type.
  `dtx/path_segments.go` "AFAIK this is not in use anywhere".
- **Contradicting uses:** Zero callers. It duplicates `dt.URLSegment` with stricter rules, so the
  two disagree on whether `a/b` is a segment.
- **Open question for Mike:** Fold its rules into `dt.ParseURLSegment` and drop it, or keep it?

### dt.Identifier
- **Proposed definition (from callers):** A short, non-empty, opaque name or ID token — record IDs
  (`plan-1712345678`), SQLite pragma names, git refs — with no fixed character set. go-dt's own
  stale text claims a Go-style identifier (letter or `_`, then letters/digits/`_`), but no caller
  fits that for all values and nothing enforces it.
- **Rests on:**
  - ENFORCES: only non-empty (`identifier.go`, `ErrInvalidIdentifier`+`ErrEmpty`). No
    `Validate`, no doc comment on the type, no tests.
  - ASSUMES, three incompatible statements: orphaned comment `types.go` "has a letter or
    underscore, then letters, digits, or underscores" (attached to nothing); go-pkgs CLAUDE.md
    "Valid Go-style identifier"; README.md "validated identifiers suitable for Git
    references, semantic version components", example `dt.Identifier("v1.2.3")`.
  - Callers (52 refs / 11 files): gomion record IDs `cand-%d`, `plan-%d`, `snap-%d`
    (`gompkg/commit_candidate.go`, `staging_plan.go`, `staging_snapshot.go`; field
    comments say "UUID"), also read back from filenames (`commit_candidate.go`); SQLite pragma
    names `journal_mode` etc. (`xmlui/.../sqlite3pkg/pragma_value.go`); git branch/tag/ref
    (`xmlui/minion/types.go`, `demos.go`, `parse.go`).
- **Contradicting uses:**
  - `-` in IDs (`cand-…`, UUIDs) and `.` in tags (`v1.2.3`) break the Go-identifier reading.
  - Git branches can contain `/` (`feature/x`), which `dt.GitBranchName` (`git_branch_name.go`)
    now models properly; xmlui still uses `Identifier` for branch/tag/ref and mixes it with
    `dt.PathSegment` for the same values (`xmlui/minion/demos.go`).
  - Bug noticed in passing: `xmlui/minion/parse.go` parses the *tag* from `raw.Source.Branch`.
- **Open question for Mike:** Is `Identifier` meant to be a programming-language identifier (then
  enforce the `types.go` rule and move gomion IDs and git refs to other types), or a generic
  opaque ID token (then drop the `types.go` comment and README's "validated" claim)?

### dt.Version
- **Proposed definition:** (already well defined and enforced) A software version under no
  particular scheme: optional lowercase `v`, optional epoch (`N:` or `N!`), dot-separated ASCII
  release numbers each <= MaxInt32, then any unchecked suffix; non-empty, valid UTF-8, no control
  characters, no surrounding whitespace, no wildcard part right after the numbers. Text kept
  as given.
- **Rests on:**
  - ENFORCES: `version.go` (`ParseVersion`, `Validate`, `Valid`); full valid and
    invalid tables in `test/version_test.go` (e.g. `V1.0`, `latest`, `1.2.x`, `" 1.2"`
    rejected; `2.50.1 (Apple Git-155)`, `1.1.1w`, `1!2.0` accepted).
  - ASSUMES: `version.go` doc; README.md. Methods return positions, not semantics.
  - Not semver: semver checks live in go-versions. `go-versions/version.go` `versions.Version`
    is a `dt.Version` + a `Scheme` + parsed detail; `versions.Parse` calls `dt.Version.Validate`
    first; schemes (`semver.go`, `pep440.go`, `git.go`, `npm.go`) take `dt.Version`
    as input. So `dt.Version` = scheme-free text; `versions.Version` = text interpreted by a scheme.
  - Callers (70 refs / 33 files): Go module versions from `go.mod`
    (`go-goutil/module.go`, gomion `goutils/module.go`, go-nextver
    `modutils/module.go`), app versions `dt.Version(versionString)` = `"v0.0.0-dev"`
    (gomion/xmlui/go-stash `const.go`), Go directive `"1.27.0"` (`go-goutil/gomod.go`), tags
    (`gompkg/require_check.go`).
- **Contradicting uses:**
  - Empty `dt.Version` used as "absent", which `ParseVersion` rejects: `go-goutil/gomod.go`
    (empty `New.Version` = directory replace, empty `Old.Version` = all versions),
    `gompkg/require_check.go` returns `""` for "no tag", and every `dt.Version(rep.Old.Version)`
    cast from `golang.org/x/mod` replace lines can be empty.
  - Outside go-versions, every caller casts (`dt.Version(x)`) instead of calling `ParseVersion`;
    none validates.
- **Open question for Mike:** Is the zero `Version` ("") an accepted "absent" value (document it,
  as `versions.Version` does for its zero value), or should those fields be `*dt.Version`?

### dt.VersionLabel
- **Proposed definition:** (already defined and enforced) Any name for a software version, numeric
  or not (`latest`, `go1.22`, `r1234`, `1.2.x`): non-empty, valid UTF-8, no control characters,
  no surrounding whitespace. Superset of `Version`; no parts.
- **Rests on:** ENFORCES `version_label.go`; tests `test/version_test.go`;
  README.md.
- **Contradicting uses:** None found. Zero callers.

### dt.ParseVersionArgs
- **Proposed definition:** Empty options struct for `ParseVersion`, reserved so options can be
  added without a signature change; nil means defaults.
- **Rests on:** `version.go`; README.md. Tests pass both `nil` and `&dt.ParseVersionArgs{}`
  (`test/version_test.go`).
- **Contradicting uses:** None. Zero callers construct it; all external callers pass `nil`
  (go-versions `default_grammar.go`, `json.go`, `npm.go`, `pep440_specifiers.go`).

### dt.ParseVersionLabelArgs
- **Proposed definition:** Same role for `ParseVersionLabel`.
- **Rests on:** `version_label.go`.
- **Contradicting uses:** None. Zero callers (and `ParseVersionLabel` itself has none outside go-dt).
## Git names and revisions

Shared context. go-dt's git types are new (E-2599, commit 3faca52). They have
full doc comments, `Parse*`/`Validate()` functions for every string type, a
README table (README.md) and tests (test/git_types_test.go). The
rules are written in Go and dt never runs git. Every caller outside go-dt is in
**go-gitutil**. gomion and endless do not reference any `dt.Git*` type. gomion
has its own unrelated `gitutils.GitRef` (see GitRef below). **No caller anywhere
calls a `ParseGit*` or `Validate()` method.** Every caller value is a plain cast,
usually of git's own output.

### dt.GitRef
- **Proposed definition:** a full refname that begins with `refs/` and passes `git check-ref-format` with no options, such as `refs/heads/main`, `refs/tags/v1`, `refs/remotes/origin/main`. The value is never a short name. It is never `HEAD`, `FETCH_HEAD` or a similar name, which are revisions. Case is significant, and the value is never empty.
- **Rests on:** git_ref.go (doc),  (Validate enforces non-empty, the `refs/` prefix and every check-ref-format rule),  (rules per component), test/git_types_test.go (`HEAD`, `FETCH_HEAD`, etc. rejected as ErrNotUnderRefs; `refs/heads/HEAD` accepted). Callers (2 refs in 2 files) only cast git output and then convert it to a short branch name: go-gitutil/repo_core.go (`branch.<b>.merge` config), worktree.go (the `branch refs/heads/x` line of `worktree list --porcelain`).
- **Contradicting uses:** none in dt callers. Naming clash: gomion/gommod/gitutils/repo.go declares its own `type GitRef string` that holds *short* branch names ( strips `refs/heads/`). It also holds `HEAD` when HEAD is detached, because  reads `rev-parse --abbrev-ref HEAD` and  tests `r.Branch == "HEAD"`. That is the opposite of dt.GitRef's meaning. Any migration of gomion to go-dt must map that type to GitBranchName, not GitRef.
- Note: repo_core.go errors whenever `branch.<b>.merge` is not under `refs/heads/`, for example an upstream of `refs/pull/1/head` or a tag. `Open` then fails instead of reporting that no upstream exists.

### dt.GitBranchName
- **Proposed definition:** the short name of a local branch, meaning the part after `refs/heads/`, such as `main` or `feature/login`. The value is valid when `refs/heads/<name>` is a valid GitRef, it does not begin with `-`, and it is not `HEAD` (`git check-ref-format --branch`). It is not a remote-tracking name (`origin/main`), not a full ref, and not a disambiguated short form (`heads/main`). Validation cannot detect any of these, because each one is also a syntactically valid branch name.
- **Rests on:** git_branch_name.go (doc and Validate via validateGitRefName with headRules), git_ref.go,  (`ToBranchName` strips exactly `refs/heads/`), git_branch_name.go (`ToRef` prepends `refs/heads/`). The README warns that a short name cast to GitRevision is ambiguous (README.md). Tests are at test/git_types_test.go. Callers: 16 refs in 5 files, all in go-gitutil. Repo.Branch, InitArgs.Branch, CloneArgs.Branch, AddWorktreeArgs.Branch and Worktree.Branch all hold short names (worktree.go says `e.g. "main"`). GitRemote.Branch (git_remote.go) holds the branch name *on the remote* (from `branch.<b>.merge`), not `origin/main`. Only `String()` joins it as `origin/main`, and that string never goes back into the type. branchExists (worktree.go) prepends `refs/heads/` itself.
- **Contradicting uses:**
  - go-gitutil/repo.go: `CommitsOnBranch` sets `current = "HEAD"` in a `dt.GitBranchName` variable when HEAD is detached. `HEAD` is exactly what Validate rejects (ErrIsHEAD).
  - go-gitutil/repo.go (`Branches`, `--format=%(refname:short)`) and repo_core.go (`currentBranch`, `symbolic-ref --short`) can return `heads/main`. I checked this with git: when a tag `main` exists, both print `heads/main`. The cast stores `heads/main` as the branch name, but `ToRef()` then yields `refs/heads/heads/main`, a branch that does not exist. Reading `%(refname:lstrip=2)` or `symbolic-ref HEAD` followed by `GitRef.ToBranchName()` avoids this.
  - Callers use the empty string to mean "detached" or "none" (repo_core.go, ; worktree.go; create.go). Validate rejects an empty name, so the zero value is an out-of-band sentinel. This is the usual convention, but no doc comment says so.
  - repo.go builds `current..branch` from short names, which has the tag-shadowing ambiguity that README.md warns about.
- **Open question for Mike:** should the type document that a value from `%(refname:short)` or `--short` is not safe to store? Alternatively, should go-gitutil be required to source branch names from full refs through `ToBranchName()`?

### dt.GitTagName
- **Proposed definition:** the short name of a tag, meaning the part after `refs/tags/`, such as `v1.2.3` or `gommod/v1.0.0`. The value is valid when `refs/tags/<name>` is a valid GitRef, it does not begin with `-`, and it is not `HEAD`. Slashes are allowed. The value never includes `refs/tags/` or the `^{}` peel suffix.
- **Rests on:** git_tag_name.go,  (`ToRef`), git_ref.go (`ToTagName`), test/git_types_test.go. Callers: 21 refs in 2 files. go-gitutil/repo.go casts `git tag --list` lines. repo.go (RemoteTags) skips `^{}` lines and strips `refs/tags/` by hand before the cast. staged.go casts `git describe --tags --abbrev=0` output. repo.go documents `"v1.2.3" or "gommod/v1.0.0"`. PushTag and DeleteRemoteTag (repo.go, ) correctly use `tag.ToRef()`.
- **Contradicting uses:** none that break the definition. Two usage notes go against the README's guidance. repo.go casts a short tag to `dt.GitRevision(tag)`, and repo.go/:807 concatenate short tags into `a..b` ranges. Both use the ambiguous short form, and README.md says to use `ToRef()`. In addition, RemoteTags (repo.go) re-implements `GitRef.ToTagName()` with string operations.

### dt.GitRemoteName
- **Proposed definition:** the name of a configured remote, such as `origin` or `upstream`. The value is valid when `refs/remotes/<name>/test` is a valid GitRef. Slashes and `HEAD` are therefore allowed, and the leading-`-` rule does not apply, matching git. The value is never a URL and never `.`.
- **Rests on:** git_remote_name.go (Validate calls validateGitRefName with headRules=false), test/git_types_test.go (`a/b` and `HEAD` accepted). Callers: 12 refs in 4 files. go-gitutil/const.go (`DefaultRemote = "origin"`). repo.go (remoteName falls back to DefaultRemote when the field is empty).
- **Contradicting uses:** go-gitutil/repo_core.go casts the raw `branch.<b>.remote` config value. git allows that value to be `.` (a local upstream) or a URL. `.` fails Validate (ErrRefComponentLeadingDot). A URL fails too, either on `:` or on an empty component from `//`. Neither case is guarded. The empty string again serves as "none" (repo.go).
- **Open question for Mike:** git accepts a remote name that begins with `-`, so GitRemoteName does too. go-gitutil then passes it unguarded to `git push <remote>` and `git fetch --tags <remote>` with no `--`, where git would read it as an option. Should GitRemoteName reject a leading `-` as Branch and Tag do, even though git itself allows such a name?

### dt.GitRevision
- **Proposed definition:** any gitrevisions(7) expression that names one object, such as `HEAD~1`, `main^{tree}`, `v1:path`, `@{u}`, a ref, a short name or a hex ID. dt enforces only that the value is safe to pass as an argument: it is not empty, has no control characters, has no leading or trailing space, and does not begin with `-`. The grammar is left to git. A range (`A..B`, `^A`) is not a GitRevision.
- **Rests on:** git_revision.go (doc),  (Validate), README.md, test/git_types_test.go. Callers: 17 refs in 5 files, all go-gitutil method parameters (RevParse, Checkout, CommitDiff, TreeEntry, AddDetachedWorktree, AddWorktreeArgs.Base, CreateTagArgs.Commit, FilesChangedArgs.CommitHash). Literal `"HEAD"` is used as the default (repo.go). RevParse passes `--end-of-options` (repo_core.go).
- **Contradicting uses:** no stored value contradicts the definition. Callers build ranges from GitRevisions by string concatenation: repo.go `fromRef..toRef` in DiffNameStatus, DiffStatRange and DiffNumStat, and  `rev^..rev`. The resulting ranges stay untyped strings, which matches the doc's statement that ranges have no type. Parameter names `fromRef`/`toRef` (repo.go) and `CommitHash` suggest narrower types than GitRevision, but those names are only labels.

### dt.GitRevisionTypes
- **Proposed definition:** the union constraint `GitRevision | GitObjectID | GitShortObjectID | GitRef | GitBranchName | GitTagName`, for generic functions that accept anything naming one object. GitRemoteName is rightly excluded. The name is marked provisional.
- **Rests on:** git_revision.go, README.md, test/git_types_test.go.
- **Contradicting uses:** none. **Zero callers.**

### dt.GitObjectID
- **Proposed definition:** a full object name of exactly 40 (SHA-1) or 64 (SHA-256) lowercase hex digits. The value is never abbreviated. Uppercase input is accepted only through `ParseGitObjectID` with `AllowUppercaseHex`, which lowercases it. The value names any object type (commit, tree, blob or tag).
- **Rests on:** git_object_id.go,  (length and hex enforced, lowercase enforced by default, `Validate` uses the defaults), README.md, , test/git_types_test.go (`abcd` rejected with ErrObjectIDLength). Callers: 9 refs in 5 files, every one a cast of git output that is always full and lowercase. Sources: `rev-parse --verify` (repo_core.go), `%H` in log (repo.go, field doc at  says "Full commit ID"), the ls-tree object column (read_side.go), and porcelain `HEAD <sha>` (worktree.go).
- **Contradicting uses:** none found. No abbreviated SHA is stored anywhere. The only exception is that Worktree.HEAD stays empty for a bare-repo entry, the usual zero-value "none".

### dt.GitShortObjectID
- **Proposed definition:** 4 to 64 lowercase hex digits, as `git rev-parse --short` prints them. The value is either a full ID or a prefix that is unique only relative to one repository at one moment.
- **Rests on:** git_object_id.go, , test/git_types_test.go.
- **Contradicting uses:** none. **Zero callers.**

### dt.ParseGitObjectIDArgs / dt.ParseGitShortObjectIDArgs
- **Proposed definition:** option structs for the two parsers, where nil means the defaults. Each has a single field, `AllowUppercaseHex`, which accepts A-F and stores the value lowercased.
- **Rests on:** git_object_id.go, test/git_types_test.go.
- **Contradicting uses:** none. **Zero callers.** Note that the two structs are identical, one per parser.
## Hosts, network addresses and email

Paths below are relative to the go-dt worktree
`go-dt` unless absolute.
Caller counts (refs/files): InternetDomain 4/2, Mailbox 12/5. Every other type in this family
has **zero callers** outside go-dt, so go-dt's own Parse functions and `test/*_test.go` are
nearly all the evidence. All the string types are plain `string` kinds, so a conversion such as
`dt.InternetDomain("x")` skips every check. Only EmailAddress and Mailbox have `Validate()`.

### How the four name types differ (summary)

| | Hostname | HostDomainName | DNSName | InternetDomain |
|---|---|---|---|---|
| IP literal (bare, unbracketed) | yes, canonicalised | no (`1.2.3.4` fails ErrNumericFinalLabel) | no | no |
| Brackets `[::1]`, IPv6 zone | rejected | n/a | n/a | n/a |
| Single label (`localhost`) | yes | yes | yes | **rejected** (ErrSingleLabel) |
| Trailing root dot | rejected | rejected | **kept**; `"."` alone accepted | rejected |
| Underscore in a label | rejected | rejected | **allowed** | rejected |
| Unicode U-labels | only via IDNAConverter, stored as A-labels | rejected (no Args) | rejected (no Args) | only via IDNAConverter |
| `xn--` labels | accepted unchecked | same | same | same |
| Special-use suffixes (.test .local .localhost .invalid home.arpa) | accepted | accepted | accepted | **rejected** |
| Public-suffix check | none | none | none | only with a PublicSuffixClassifier |
| Case | kept for names; IPs lower-cased by netip | kept | kept | kept (suffix matching ignores case) |

Common to all name forms (`domainNameFault`, host_domain_name.go): ASCII LDH labels, no
label starting or ending with `-`, no empty label, label <= 63, name <= 253 (without root dot),
final label not all digits.

### dt.HostDomainName
- **Proposed definition:** A host name in RFC 1123 section 2.1 "host domain name" syntax: one or
  more dot-separated ASCII LDH labels (letters, digits, interior hyphens; digit-first allowed),
  no trailing root dot, no underscores, no Unicode, final label not all digits, label <= 63 and
  name <= 253 octets. Case is kept as given. Covers single-label, special-use (`repo.test`,
  `mikes-mbp.local`) and public names alike.
- **Rests on:** host_domain_name.go (doc),  `ParseHostDomainName`,  shared
  validator; test/hostname_test.go (accepts `3com.com`, `1.example.com`, `Example.COM`,
  `xn--bcher-kva.example`; rejects `-bad-.com`, `_dmarc…`, `example.com.`, `bücher.example`,
  `1.2.3.4`, `a..com`, `.com`, 64-octet label, 254-octet name). No callers.
- **Contradicting uses:** None found. Note `xn--` labels are accepted without Punycode
  validation (Fake A-labels pass), documented at .

### dt.SingleLabelHostname
- **Proposed definition:** A HostDomainName with exactly one label (no dot), e.g. `localhost`,
  `buildbox`; may not be all digits.
- **Rests on:** host_domain_name.go,  (HostDomainName check then rejects any `.`);
  test/hostname_test.go (rejects `mikes-mbp.local`, `1234`, `bad-`). No callers.
- **Contradicting uses:** None found.

### dt.Hostname
- **Proposed definition:** The bracket-free host part of a URL or email address: either an
  IPAddress (IPv4 or IPv6 in net/netip canonical text, no zone) or a HostDomainName. It never
  holds brackets, a port, a zone, a trailing dot, or Unicode (ParseHostname with an
  IDNAConverter stores the A-label form). It is the union type over IPAddress, IPv4Address,
  IPv6Address, HostDomainName, SingleLabelHostname and InternetDomain.
- **Rests on:** hostname.go (doc + family tree),  `ParseHostname` (tries
  `netip.ParseAddr` first, then HostDomainName rules),  `NewHostname` generic constraint
  admits only the member types,  narrowing methods each re-parse the text;
  test/hostname_test.go (IPv6 `2001:DB8::0:1` -> `2001:db8::1`; `[::1]` and
  `fe80::1%en0` rejected as unsupported). README.md, . No callers.
- **Contradicting uses:** go-dt's own doc says Hostname is "what url.URL.Hostname() returns, and
  what os.Hostname() returns" (hostname.go, README.md), but `url.URL.Hostname()`
  can return a trailing-dot name, an IPv6 zone (`fe80::1%en0`) or a Unicode/underscored host, and
  `os.Hostname()` can return underscores or a trailing dot; ParseHostname rejects all of those.
  So it is a strict subset of what those functions return, not equal to it. Also: IP members are
  case-canonicalised but name members are not, so `==` on two Hostnames is exact for IPs and
  case-sensitive for names.
- **Open question for Mike:** Should the doc say "the valid subset of what url.URL.Hostname()
  returns", and should names be lower-cased on parse (as IPs effectively are) so `==` means
  "same host"?

### dt.InternetDomain
- **Proposed definition:** A HostDomainName of two or more labels that is not at or under an
  RFC special-use suffix (`test`, `localhost`, `invalid`, `local`, `home.arpa`), i.e. a name
  that could be registered in public DNS. Case and A-label form as given (Unicode only via
  IDNAConverter). Whether the suffix is a real public suffix, and whether the name is itself a
  public suffix (`co.uk`), is enforced only when the caller supplies a PublicSuffixClassifier;
  RejectedSuffixes/AcceptedSuffixes tune that per call.
- **Rests on:** internet_domain.go (doc),  special-use list, 
  `ParseInternetDomain` (order: IDNA -> syntax -> >=2 labels -> special-use -> RejectedSuffixes
  -> AcceptedSuffixes bypass -> classifier; Unspecified kind treated as Unlisted, );
  test/internet_domain_test.go (accepts `example.example`, `in-addr.arpa`; rejects
  `a.localhost`, `Mikes-MBP.LOCAL`, `home.arpa`; with PSL rejects `foo.cromulent`, `co.uk`,
  `GitHub.IO`; `nas.LAN` rejected via RejectedSuffixes, `example.plan` not matched by `lan`).
  Callers: xmlui/localsvr/xmluisvr/localsvr/const.go
  (`GitHubHostname dt.InternetDomain = "github.com"`), minion/demos.go, , .
- **Contradicting uses:**
  - xmlui/localsvr/xmluisvr/minion/demos.go converts a demo
    install directory name straight to `dt.InternetDomain(sourceEntry.Name())` with no parse.
    Those directories are named from `url.URL.Host` (minion/demo_source.go), which can
    be `localhost`, an IP, or `host:8080`, none of which InternetDomain accepts. The caller
    really means "URL host[:port]", not InternetDomain. demos.go also feeds it to
    `dt.PathSegmentsJoin3` as a path segment.
  - const.go names the constant `GitHubHostname` yet types it InternetDomain; fine as a
    value, but shows callers think of it as "hostname".
  - Without a classifier the doc's "can name something on the public internet" is not
    enforced: `co.uk`, `foo.cromulent`, `foo.example`, `x.onion`, `x.internal`, `x.alt` all pass.
- **Open question for Mike:** The special-use list omits `example` (RFC 2606/6761 reserve the
  TLD; the doc's reason, "example.com resolves", is about the second-level name, not the TLD),
  `onion` (RFC 7686), `alt` (RFC 9476) and ICANN's `internal`. Add them, or document why not?

### dt.DNSName
- **Proposed definition:** The owner name of a DNS record or zone in text form: HostDomainName
  syntax plus underscores anywhere in a label (`_dmarc.example.com`, `_sip._tcp.example.com`)
  and an optional trailing root dot, which is kept; `.` alone is the root. Single labels allowed.
  No wildcards, no Unicode, no backslash escapes, no IP addresses (final label not all digits).
- **Rests on:** dns_name.go (doc),  `dnsNameRules{allowUnderscore, allowRootDot}`,
   `ParseDNSName`,  `ToHostname` (fails on root dot or underscore);
  hostname.go `Hostname.ToDNSName` (fails on IP); test/hostname_test.go
  (accepts `example.com.`, `.`, `localhost`; rejects `*.example.com`, `example.com..`). No callers.
- **Contradicting uses:** The doc ties the name to `x509.Certificate.DNSNames` (dns_name.go),
  but certificate SANs routinely hold wildcards (`*.example.com`), which DNSName rejects, and
  never hold a root dot or underscores. So DNSName matches zone-file names, not x509 SANs.
  An underscore is allowed in the final label too (`example._tcp`), which no rule in the doc
  calls out.
- **Open question for Mike:** Drop the x509 reference, or accept a leading `*` label?

### dt.IPAddress
- **Proposed definition:** An IPv4 or IPv6 address as net/netip's canonical text (IPv6 per RFC
  5952: lower case, longest zero run compressed), with no brackets, no zone, and no IPv4
  leading zeros. IPv4-mapped IPv6 stays in IPv6 form.
- **Rests on:** ip_address.go (doc),  `ParseIPAddress` stores `addr.String()`,
   `parseIPAddr` (netip rejects brackets and leading zeros; zone rejected explicitly as
  unsupported); test/ip_address_test.go. No callers.
- **Contradicting uses:** None found. Narrowing methods `IPv4Address()`/`IPv6Address()`
  re-parse but do not check that the text is canonical, so a converted
  `IPAddress("2001:DB8::1")` narrows to a non-canonical IPv6Address.

### dt.IPv4Address
- **Proposed definition:** An IPv4 address in dotted-decimal form, four decimal octets, no
  leading zeros; never an IPv4-mapped IPv6 address.
- **Rests on:** ip_address.go,  (`addr.Is4()` required). No callers.
- **Contradicting uses:** None found.

### dt.IPv6Address
- **Proposed definition:** An IPv6 address in RFC 5952 canonical text, no brackets, no zone;
  includes IPv4-mapped forms such as `::ffff:192.0.2.1`; never a plain IPv4 address.
- **Rests on:** ip_address.go,  (`addr.Is6()` required, canonical stored);
  email_address.go uses it for `[IPv6:…]` literals. No callers.
- **Contradicting uses:** None found.

### dt.ScopedIPv6Address
- **Proposed definition (as declared):** An IPv6 address with an RFC 4007 zone index written
  RFC 6874-style, `fe80::1%en0`. **Not implemented:** `ParseScopedIPv6Address` always returns
  ErrNotYetSupported.
- **Rests on:** host_port.go; test/host_port_test.go. No callers.
- **Contradicting uses:** None found.
- **Open question for Mike:** (already in the doc) whether it belongs inside IPAddress/Hostname
  or only inside HostPort, and whether to normalise the zone.

### dt.HostPort
- **Proposed definition (as declared):** A host and port in `net.JoinHostPort` form: a Hostname
  (or, possibly, a ScopedIPv6Address), `:`, and a port. Bracket rule implied by the cited
  examples and by net.JoinHostPort: an IPv6 host is bracketed (`[2001:db8::1]:443`), an IPv4
  or name host is not; the brackets live in HostPort's text, never in its Hostname. **Not
  implemented:** `ParseHostPort` and all methods (`Port[T]`, `PortNumber`, `ServiceName`) return
  ErrNotYetSupported; no `Hostname()` method exists yet.
- **Rests on:** host_port.go (doc lists `example.com:443`, `[2001:db8::1]:443`,
  `example.com:https`); hostname.go (Hostname rejects brackets, so they must be stripped
  by HostPort); test/host_port_test.go (only checks the not-supported errors). No callers.
- **Contradicting uses:** None found (no uses). Not enforced at all: any string converts.
- **Open question for Mike:** (from the doc) service-name ports allowed? missing port an error
  or scheme default? zone handling?

### dt.PortNumber
- **Proposed definition (as declared):** A TCP/UDP port number, 0-65535 (range enforced only by
  the `uint16` kind). `ParsePortNumber` is not implemented.
- **Rests on:** host_port.go. No callers.
- **Contradicting uses:** None found.
- **Open question for Mike:** whether 0 is valid (doc's own open question; note 0 is also the
  zero value, so "unset" and "any port" collide).

### dt.ServiceName
- **Proposed definition (as declared):** An IANA service name per RFC 6335 section 5.1 (1-15
  chars, letters/digits/interior hyphens), e.g. `https`. `ParseServiceName` is not
  implemented, so nothing is enforced.
- **Rests on:** host_port.go. No callers.
- **Contradicting uses:** None found.

### dt.EmailLocalPart
- **Proposed definition:** The part of an email address before the last `@`: either an RFC 5322
  dot-atom (atext runs separated by single dots, no leading/trailing dot) or an RFC 5321
  quoted-string that keeps its quotes (may be `""`, may contain `@`, spaces, backslash pairs).
  UTF-8 allowed (RFC 6532). Case-sensitive. 1-64 octets. No obsolete forms, no comments, no
  control characters.
- **Rests on:** email_address.go, , ; test/email_address_test.go.
  No callers.
- **Contradicting uses:** None found. Note ParseEmailLocalPart accepts UTF-8 unconditionally;
  the SMTPUTF8 gate lives only in ParseEmailAddress (, ).

### dt.EmailAddress
- **Proposed definition:** An RFC 5322 addr-spec `local@host` with no display name or angle
  brackets, where local is an EmailLocalPart (ASCII only unless AllowSMTPUTF8) and host is a
  HostDomainName (any number of labels, special-use allowed, A-labels after IDNA) or an RFC
  5321 address literal stored canonically: `[192.0.2.1]` or `[IPv6:2001:db8::1]`. A bare IP
  after `@` is accepted and rewritten to bracketed form; an untagged `[2001:db8::1]` and general
  literals `[tag:…]` are rejected. Local part and domain text kept as given; `Equals` folds the
  host's case only.
- **Rests on:** email_address.go (doc),  `ParseEmailAddress` (splits on last
  `@`),  `Hostname()` strips brackets and `IPv6:` tag,  `Equals`, 
  `Validate` (always allows SMTPUTF8),  `emailHostText`; test/email_address_test.go.
  Callers: only via Mailbox in go-gitutil (struct literals `"nobody@example.com"`,
  go-gitutil/test/create_test.go, helpers_test.go).
- **Contradicting uses:** No overall length limit (RFC 5321's 254/256) is enforced, only 64
  for the local part and 253 for the domain. `Validate()` accepts a value that ParseEmailAddress
  would have rewritten (e.g. `user@192.0.2.1` or `user@[IPv6:2001:DB8::1]` built by conversion),
  so a validated value need not be in the canonical stored form. Callers build it by unchecked
  conversion only.

### dt.EmailDisplayName
- **Proposed definition:** The human-readable name half of an RFC 5322 mailbox, stored unquoted
  and un-encoded as git wants it: non-empty valid UTF-8 with no `<`, `>`, C0/C1 control
  characters (incl. tab, CR, LF) or DEL. Quotes and commas are kept as literal characters.
- **Rests on:** mailbox.go,  `ParseEmailDisplayName`; test/mailbox_test.go.
  Callers: go-gitutil writes it straight to `GIT_*_NAME` / `user.name`
  (go-gitutil/add_commit.go, config.go).
- **Contradicting uses:** ParseEmailDisplayName does not trim, so `" John "` is a valid value
  (ParseMailbox trims, mailbox.go; Validate does not). go-gitutil treats whitespace-only as
  empty (config.go) but go-dt accepts `"   "` as a display name.

### dt.Mailbox
- **Proposed definition:** A struct pairing an optional EmailDisplayName with a required
  EmailAddress, RFC 5322 "mailbox"; renders as `Name <addr>` or `<addr>` (never a bare
  address). Parses `Name <addr>`, `<addr>` or a bare `addr`.
- **Rests on:** mailbox.go (doc),  `ParseMailbox` (splits at last `<`, trims),
   `String`,  `Validate` (empty DisplayName valid, empty Email not);
  test/mailbox_test.go, . Callers (12 refs/5 files), all in go-gitutil:
  `*dt.Mailbox` as Author/Committer/Identity (add_commit.go; create.go).
- **Contradicting uses:** go-gitutil's `checkIdentity`
  (go-gitutil/config.go) requires a non-blank
  DisplayName, which Mailbox treats as optional; go-gitutil never calls `Validate()` or
  `ParseMailbox`, so its Mailbox values are unchecked struct literals. Fine as a stricter caller
  rule, but the git use case is the one the Mailbox doc cites.

### dt.PublicSuffixKind
- **Proposed definition:** Enum of what a PublicSuffixClassifier found: Unspecified (0, treated
  as Unlisted), Unlisted (1), ICANN (2), Private (3), with fixed explicit values.
- **Rests on:** public_suffix.go; internet_domain.go. No callers.
- **Contradicting uses:** None found.

### dt.PublicSuffixClassifier / dt.ClassifyPublicSuffixFunc
- **Proposed definition:** A caller-supplied hook (and its func adapter) that returns a domain's
  public suffix and its kind; for an unlisted TLD it returns the top-level label with Unlisted.
  ParseInternetDomain passes it a lower-cased, A-label, syntax-checked name. go-dt ships no
  implementation (README.md shows an x/net/publicsuffix adapter).
- **Rests on:** public_suffix.go; examples/hook_adapters/public_suffix.go. No callers.
- **Contradicting uses:** None found.

### dt.IDNAConverter / dt.ToASCIIHostDomainNameFunc
- **Proposed definition:** A caller-supplied hook (and func adapter) converting a Unicode domain
  to its A-label HostDomainName; called only when input is non-ASCII, and the result is still
  re-checked against HostDomainName syntax. Used by ParseHostname, ParseInternetDomain,
  ParseEmailAddress, ParseMailbox; no implementation shipped.
- **Rests on:** idna.go; examples/hook_adapters/idna.go; README.md. No callers.
- **Contradicting uses:** None found. ParseHostDomainName and ParseDNSName take no args, so they
  cannot accept Unicode at all even with a converter available.

### dt.ParseHostnameArgs, dt.ParseInternetDomainArgs, dt.ParseEmailAddressArgs, dt.ParseMailboxArgs
- **Proposed definition:** Option structs where nil == zero value == strict (Unicode host
  rejected; UTF-8 local part rejected). Hostname: `IDNAConverter`. InternetDomain: plus
  `PublicSuffixClassifier`, `RejectedSuffixes`, `AcceptedSuffixes` (case-insensitive, whole-label
  match; Accepted does not override special-use or Rejected). EmailAddress/Mailbox:
  `IDNAConverter`, `AllowSMTPUTF8`; ParseMailboxArgs is copied field-for-field into
  ParseEmailAddressArgs (mailbox.go).
- **Rests on:** hostname.go, internet_domain.go, email_address.go,
  mailbox.go. Zero callers for all four.
- **Contradicting uses:** None found.
## Interfaces, utilities and subpackages

These are not value-domain types, so go-dt validates none of them. Entries stay short.
Paths below: `go-dt/` = go-dt; caller paths start with their project name.

### dt.Config
- **Proposed definition:** a marker interface (`Config()`, no return value) for "an application config object". It carries no behavior.
- **Rests on:** `go-dt/config.go`. There is no doc comment and no implementation in go-dt. It has 0 caller refs.
- **Contradicting uses:** go-cliutil declares an identical interface and uses that one: `go-pkgs/go-cliutil/config.go` (`cliutil.Config`, with a doc comment), returned by `ConfigFunc`. Apps implement `Config()` against cliutil's copy, not dt's.
- **Open question for Mike:** should dt.Config be deleted (it's dead and duplicated by `cliutil.Config`), or should cliutil alias it? It isn't a domain type either way.

### dt.ErrKV
- **Proposed definition:** one key/value pair of doterr error metadata (`Key() string`, `Value() any`). Its doc comment says keys keep insertion order. Typed constructors (`StringKV`, `IntKV`, …) build it, as does each domain type's `X.ErrKV()` method under a fixed key (e.g. `"version"`).
- **Rests on:** `go-dt/doterr.go` (doc comment), `doterr.go+` (constructors), `doterr.go` (unexported `kv` implementation). 21 go-dt files define `func (T) ErrKV() ErrKV`, e.g. `version.go`, `filepath_ext.go`, `path_segments.go`. In go-dt it is passed to `NewErr`, e.g. `dns_name.go`.
- **Contradicting uses:** none found. counts.txt shows 0 refs only because callers never name the type. They call `.ErrKV()` 49 times in 20 files.
- **Oddity:** it lives in the drop-in `doterr.go` copy, so it is "dt.ErrKV" only by location. Every package that copies doterr.go has its own ErrKV.

### dt.IsDotErrEntry
- **Proposed definition:** a type **alias** (`= interface{…}`) for the structural interface that marks a doterr entry (`IsDotErrEntry()`, `HasKV`, `MatchKV`). Making it an alias lets entries from different doterr copies in different packages match each other.
- **Rests on:** `go-dt/doterr.go`. `doterr.go` spells out the same anonymous interface instead of naming the alias. The comment there says "works across packages". It has 0 caller refs.
- **Contradicting uses:** none. But go-dt itself doesn't use the name either (it repeats the interface literal), so the exported name exists only for documentation and the compile-time check at .

### dt.StdIO
- **Proposed definition:** an injectable trio of process streams: `Output()`/`ErrOut()` writers and an `Input()` reader. `NewDefaultStdIO()` binds them to os.Stdout/Stderr/Stdin. `NewStdIO(out, err, in...)` makes `Input()` nil when no reader is given.
- **Rests on:** `go-dt/stdio.go`. Callers (10 refs/8 files) are all go-cliutil and its tests: `go-pkgs/go-cliutil/cmd_runner.go` ("Nil means the process streams"), `config.go`, `handle_args.go`, and tests passing `bytes.Buffer`s (`go-cliutil/test/writer_test.go`).
- **Contradicting uses:** none found. Two oddities. A nil `Input()` is a legal value that callers must handle. And it is CLI plumbing, not a domain type, with go-cliutil as its only real consumer.

### appinfo.AppInfo
- **Proposed definition:** a read-only interface describing a CLI application's identity and file layout: display name/description/version, `AppSlug`/`ConfigSlug` (single path segments, used e.g. for `~/.config/<slug>`), the relative `ConfigFile`/`LogFile`, the `LogPath` sub-directory segments, the `ExeName` filename, the `InfoURL`, and a free-form `ExtraInfo` map.
- **Rests on:** `go-dt/appinfo/app_info.go` ("TODO: Need to add comments"). There is no validation, and `New` copies `Args` verbatim. 27 refs/24 files. Each app builds a package-level singleton: `gomion/gommod/app_info.go`, `xmlui/cli/xmluicli/app_info.go`, `go-cli/go-stash/stashmod/app_info.go`, and 3 more xmlui. Consumers are go-cliutil (`usage.go`: ExeName, Description, InfoURL), go-cfgstore (`cliutil_config.go`: ConfigSlug, and `config_store.go` "single path segment used for ~/.config/<slug>"), and go-logutil.
- **Contradicting uses:** `ExtraInfo()` has no caller-side reads (0 found), and `Name()`/`Version()` get few direct calls. gomion's `Args` omits `LogPath` while xmlui and stash set it. Consumers then `FilepathJoin3(dir, LogPath(), LogFile())` (`xmlui/localsvr/xmluisvr/run_args.go`), and that silently works with an empty LogPath.
- **Oddity:** this is an app-framework contract that sits in a domain-types repo, and go-cliutil is its natural home.

### appinfo.Args
- **Proposed definition:** a plain struct of constructor arguments for `appinfo.New`. Its fields match AppInfo's methods 1:1. All fields are optional, and only `ExtraInfo` is defaulted (to an empty map).
- **Rests on:** `go-dt/appinfo/app_info.go`. 13 refs/13 files, all `appinfo.New(appinfo.Args{…})` literals in the app_info.go files above and in tests (`go-pkgs/go-cfgstore/test/util_test.go`).
- **Contradicting uses:** none found.

### appinfo.Test
- **Proposed definition:** a test helper that wraps the concrete `*appInfo` so tests can mutate `ExtraInfo`, `ConfigFile` and `LogFile` after construction.
- **Rests on:** `go-dt/appinfo/test_app_info.go`. **0 callers.**
- **Contradicting uses:** `NewTest` does an unchecked `ai.(*appInfo)` assertion, so it panics on any other AppInfo implementation. It ships in the non-test build, contrary to the "test helpers live in test/ modules" rule.
- **Open question for Mike:** delete it (no callers), or move it behind a build tag?

### dtglob.Glob
- **Proposed definition:** a slash-separated glob pattern, relative to a `GlobRules.BaseDir`, in **doublestar v4 syntax**: `*`, `?`, `[class]`, `{a,b}` alternation, and `**` for any number of directories. It is matched against an `fs.FS` (`baseDir.DirFS()`), so it uses forward slashes on all OSes, and it must not be absolute or start with `/` or `./`. It is not path.Match, not filepath.Match, and not gitignore-style (no negation, and no implicit anchoring at any depth).
- **Rests on:** `go-dt/dtglob/copy.go` (`doublestar.Glob(baseDir.DirFS(), string(rule.From))`). `copy.go` treats `**` specially: the text before the first `**` becomes the base dir to strip when it computes destinations. `types.go` gives only "glob pattern string supporting wildcards". There is no validation. Malformed patterns surface only as a `doublestar.Glob` error at copy time. Its methods `Contains`/`Split` are bare string helpers (`types.go`). 1 caller: `xmlui/localsvr/xmluisvr/minion/parse.go`, which converts `dtglob.Glob(r.From)` from an app config string.
- **Contradicting uses:** `computeDestPath` assumes that the prefix before `**` is a literal directory (`copy.go` makes it `dt.DirPath`). A pattern like `src/*/**/x` gives a prefix containing `*`, and `Rel` then fails or gives a wrong result. go-dt implies this restriction but neither documents nor enforces it.
- **Open question for Mike:** should the doublestar dialect be documented as part of the type's contract? It is currently an implementation detail of `copy.go`, and `Glob` has no `Match` method of its own.

### dtglob.GlobRule
- **Proposed definition:** one copy instruction: files matching `From` (relative to the rule set's BaseDir) go to `To`, which is relative to the install dir. A trailing `/` (or `.` for `**` patterns) means "directory: keep the matched name or the sub-path under `**`". Otherwise `To` is the exact destination file. `Optional` means "no error if nothing matches".
- **Rests on:** `go-dt/dtglob/types.go`, `copy.go` (computeDestPath). 3 refs/1 file: `xmlui/.../minion/parse.go`, which converts `dt.EntryPath(r.To)` straight from config.
- **Contradicting uses:** (1) `GlobRules.CopyTo` drops **every** error from an Optional rule, including copy and mkdir failures, not only "no match" (`copy.go`: `if err != nil && !rule.Optional`). That contradicts the field comment. (2) `To` is a `dt.EntryPath` whose trailing slash carries meaning, which most dt path types normalize away. (3) A `**` pattern whose `To` has no trailing slash sends every match to the same file, and each copy overwrites the last (`copy.go`).

### dtglob.GlobRules
- **Proposed definition:** an ordered list of `GlobRule`s that share one source `BaseDir`. `CopyTo(installDir, opts)` runs them all and returns the combined error.
- **Rests on:** `go-dt/dtglob/types.go`, `copy.go`. 7 refs/3 files, all in `xmlui/localsvr/xmluisvr/minion/` (`copy_job.go`, `parse.go`, `site_installer.go`).
- **Contradicting uses:** none beyond the Optional issue above. Oddity: the whole dtglob package is a file-copy utility with one consumer (xmlui), and its README entry says "_(if available in your installation)_" (`go-dt/README.md`).

### dtx.OrderedMap[K,V]
- **Proposed definition:** a map that keeps insertion order. Re-setting an existing key keeps its original position. It is not concurrency-safe, and the zero value is unusable (nil map), so construct it with `NewOrderedMap(cap)`.
- **Rests on:** `go-dt/dtx/ordered_map.go` (no type doc comment). Iterators snapshot the key order. `Delete` is O(n). `String()` carries "TODO Verify this is what we actually need". Callers: 5 refs plus about 8 `NewOrderedMap` calls, in gomion (`gommod/gogit/module_graph.go`, `goutils/types.go`), `go-pkgs/go-goutil/types.go`, and `go-pkgs/go-tealeaves/teautils/key_registry.go`.
- **Contradicting uses:** callers use `OrderedMap[K, struct{}]` as an ordered set (`gomion/gommod/gogit/repo.go`, `goutils/diff.go`). go-pathvars keeps its own duplicate (`go-pkgs/go-pathvars/pvtypes/ordered_map.go`) and uses it beside dtx (`go-pathvars/parsed_template.go`).

### dtx.SafeMap[K,V]
- **Proposed definition:** a mutex-guarded map for concurrent Get/Set/Delete. Its iterators (`Iter`, `Values`) snapshot under the lock and yield in random order. Construct it with `NewSafeMap(cap)`.
- **Rests on:** `go-dt/dtx/safe_map.go`. 2 refs/1 file: `gomion/gommod/gomion/file_intent.go` (aliases keyed by `dt.RelFilepath`).
- **Contradicting uses:** in go-dt itself, `Len()`, `ToMap()` and `Clone()` read `sm.m` **without taking the lock**, so they race with `Set`/`Delete`. That contradicts the "safe" in the name.

### dtx.Key / dtx.Value
- **Proposed definition:** not part of the API. They are declared in `go-dt/dtx/safe_map_test.go`, which is `package dtx_test`, so they are test fixtures and not exported dtx types. 0 callers.
- **Contradicting uses:** none. Drop them from the type inventory. (That test file also sits beside the code, contrary to the test/-module rule.)

### dtx.NULL
- **Proposed definition:** an empty struct for map-as-set values (`map[K]dtx.NULL`), a named `struct{}`.
- **Rests on:** `go-dt/dtx/null.go`, with no doc comment. 1 caller: `gomion/gommod/gogit/module_graph.go` (`g.moduleDirVisited[modDir] = dtx.NULL{}`).
- **Contradicting uses:** that one caller's map is declared `map[dt.DirPath]struct{}` (`module_graph.go`). The `dtx.NULL{}` literal only compiles because NULL's underlying type is `struct{}`. Every other set in the callers uses `struct{}` directly. In practice the type is unused.
- **Open question for Mike:** keep it or remove it?

### dtx.MatchBehavior
- **Proposed definition:** an enum that tells `DirPathScanner` what to do with each matched entry: `CollectOnMatch` (0, default), `WriteOnMatch` (print via Writer), or `WriteAndCollectOnMatch` (2).
- **Rests on:** `go-dt/dtx/dir_path_scanner.go`. Unknown values fall through to collect. `WriteOnMatch` with a nil Writer panics. Callers: `gomion/gommod/gompkg/find_go_mods.go` (re-exposed as a field), plus `engine.go`, `plan.go` and `init.go` (constants).
- **Contradicting uses:** none. The scanner's comments ("Output the go.mod path", ``) show it began as a go.mod finder.

### dtx.StringBuilder
- **Proposed definition:** `strings.Builder` embedded, plus `WriteStringf(format, args...)`.
- **Rests on:** `go-dt/dtx/string_builder.go`. 1 caller: `go-pkgs/go-pathvars/parsed_template.go` (`dtx.NewStringBuilder()`; counts.txt shows 0 because callers never name the type).
- **Contradicting uses:** `NewStringBuilder` returns a **value**, and `strings.Builder` panics if it is copied after first use. That is safe only while callers keep it in a local variable, as the one caller does.

### Other exported dtx symbols checked (not types, or covered elsewhere)
- `dtx.NewErr`/`dtx.WithErr` are var aliases of dt's (`dtx/doterr_aliases.go`). They aren't types.
- Path-related types are skipped per the assignment (DirPaths, EntryPaths, TildeDirPaths, DirPathScanner*, *Func, *PathSegment).
