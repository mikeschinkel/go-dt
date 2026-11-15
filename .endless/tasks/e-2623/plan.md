Change the three path types' ErrKV() methods to store the path in its own type instead of converting it with ToTilde(OrFullPath):

- dir_path_ext.go: `DirPath.ErrKV()` returns `kv{k: "dir_path", v: dp}`.
- filepath_ext.go: `Filepath.ErrKV()` returns `kv{k: "filepath", v: fp}`.
- entry_path_ext.go: `EntryPath.ErrKV()` returns `kv{k: "path", v: ep}`.

Keys stay the same. GetUserHomeDir(), EnsureUserHomeDir() and ToTilde() stay as they are.

Tests go in the test/ module, in a test file whose package never calls EnsureUserHomeDir() (check that no TestMain or init in the test/ module calls it; if one does, put these tests in a test package of their own). For each of the three types, build an error with NewErr(sentinel, x.ErrKV()), check that it does not panic, and check that ErrValue[<type>](err, key) returns the original full path.

Change the golangci-lint step in .github/workflows/test.yml from `version: latest` to `version: v2.15.0`, and lint the root and test/ modules clean with it.
