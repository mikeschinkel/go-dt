## Approach

Extend `test/expand_dotdot_test.go`, the external test E-2757 added, so the `..` fix is checked through every type that delegates to `EntryPath.Expand`, and so the inputs it must not change are checked through those types too. Tests only; no production code changes.

- Add `../..` to the `EntryPath` cases, next to `..`, `../foo`, `../../a/b` and `..foo`.
- Run the same `..` inputs through `Filepath.Expand` and `DirPath.Expand`, with expected values built from `os.Getwd()` and `filepath.Join`/`Clean` as the existing test does, never from go-dt itself.
- Check that `.`, `~`, `~/x`, `/x` and `""` give the same results through `Filepath.Expand` and `DirPath.Expand` as `Test_EntryPath_Expand_Nix` already requires of `EntryPath`. That means a temporary `HOME`/`USERPROFILE`, `ErrEmpty` for `""`, and Unix-only `/x` (Windows gets a volume).
- Prefer one table run through all three types over three copies.

Prompted by a bug report from a machine that saw the pre-fix behaviour on `origin/main` (`36cc7ab`): its cases were `../file.json`, `../c/file.json`, `..`, `../..` and `..foo` from a nested directory.
