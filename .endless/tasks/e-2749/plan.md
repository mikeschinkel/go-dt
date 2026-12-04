## Approach

Make go-dt's tests pass on Windows by fixing the production code where it is wrong on Windows and the tests where they assume Unix paths. Every Windows-only bug fixed here gets a test that fails without the fix.

### Production code
- **`DirPath.WalkFS`** (`dir_path_ext.go`): build the name passed to `fs.ReadDir` on the `fs.FS` with `path.Join`, because `fs.FS` names are always slash-separated and `os.DirFS` on Windows rejects `\`. Keep `DirEntry.Rel` in OS separators (`filepath.FromSlash` of that name), which is what callers get today. This fixes `Walk`, `WalkFiles`, `WalkDirs` and `dtx.DirPathScanner` below the first directory level on Windows.
- **dtglob `GlobRule.computeDestPath`** (`dtglob/copy.go`): treat `To` as a directory when it ends in `os.PathSeparator` as well as `/`.
- **`ToTilde` and `TrimTilde`** (`tilde.go`): on Windows, recognise a leading `~/` as well as `~\`. `ToTilde` returns an already-tilde path with `/` turned into `\`, as `ParseTildeDirPath` already does on Windows; `TrimTilde` strips either prefix.

### Tests
- `TestDirPath_TrimPrefix` and the join tests in `test/join_test.go` (`TestDirPathJoin`, `TestFilepathJoin`, `TestDirPathMethodJoin`) state their expected values per OS, as literal Windows and Unix values (the pattern `tilde_dir_path_test.go` uses), never computed with `filepath.Join`.
- `examples/basic_usage`: the existing `main_test.go` gets `//go:build !windows`; a new Windows-only test file (`//go:build windows`) holds the same `Example` with the Windows output.
- dtx `TestDirPathScanner_Determinism` and `TestDirPathScanner_DeterminismWithSkips` also check the exact number of files the fixture holds, so a walk that stops early fails them.
- New tests: a `WalkFS`-based walk at depth two or more, a dtglob copy to a `dest\` destination on Windows, and `ToTilde`/`TrimTilde` with `~/` on Windows. Unix-only behaviour of the new tests is guarded the same way.

### Verification
- macOS: `just test-unit`, `just test-corpus`, `just examples` and `just lint` pass, and every module builds and vets with `GOOS=windows`.
- Windows: Mike runs `go test ./...` in the root, test, dtx, dtx/test, appinfo, appinfo/test, dtglob, dtglob/test and both examples modules on the homelab Windows VM (E-2755). This task waits for that VM to be verified; CI coverage on Windows comes later from gomion's E-2748 once go-dt adopts it in E-2471.
