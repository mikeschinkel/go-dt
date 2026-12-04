## Findings (from reading the code; nothing ran on Windows)
All ten modules already build and vet for GOOS=windows. Predicted Windows failures:
- `TestDirPath_Walk`, `TestDirPath_WalkFiles`, `TestDirPath_WalkDirs`: `WalkFS` joins `fs.FS` names with `filepath.Join`, giving `sub\nested`; `os.DirFS` rejects names containing `\` or `:` on Windows (`filepathlite.localize`, called from `dirFS.join`), so `fs.ReadDir` fails below depth one.
- dtx `TestDirPathScanner_Determinism` and `..._DeterminismWithSkips` pass on Windows only by accident: `scanDir` skips walk errors when no Writer or Logger is set, so it finds a deterministic subset of the files (20 of 70, 20 of 40). They check only run-to-run consistency and a non-zero count.
- `TestDirPath_TrimPrefix`, the three join tests in `test/join_test.go`, and `examples/basic_usage`'s `Example` hard-code `/` in expected output.
- Everything else either already has Windows branches (tilde, EntryPath.Expand Windows, ParseTildeDirPath) or is string-only. `test/dir_walk_test.go` is already `!windows`. No module has a `testdata/` corpus.

## Decisions with Mike (this planning session)
- Verify by hand on a homelab Windows VM (option C), with CI coverage later through gomion's OS matrix (option D) not blocking this task. go-dt's `test.yml` is left as it is, since E-2471 replaces it with gomion's generated workflow.
- Fix every Windows-only bug found (option b), not only the failing tests. The bugs that affect every OS were sent elsewhere under ED-1550: `ParseWindowsPathSegment`'s missing `goto end` was folded into E-2753; the `DirPathScanner.scanDir` panic on error entries and `EntryPath.Expand`'s handling of a leading `..` were filed together as E-2757.
- `URLSegment.HasDotDotPrefix` goes through `EntryPath` and is wrong on Windows, but E-2740/E-2743 drop it, so it is left alone here.
- `examples/basic_usage` gets a second, Windows-only test file with Windows output (option iii), so its output is checked on both OS families.

## Decided without asking
- `DirEntry.Rel` keeps OS separators, so no caller's view of `Rel` changes.
- Expected path values are written out per OS rather than computed with `filepath.Join`, which would only test `Join` against itself.
- `ToTilde` normalises `~/` to `~\` on Windows to match `ParseTildeDirPath`.
- Root-level in-package tests are fixed where they are; E-2562 moves them, and whichever lands second rebases.
