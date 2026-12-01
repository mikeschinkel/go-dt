# Plan: release go-dt v0.8.0

go-dt's root module has gone untagged since v0.7.2. Tag it at what origin/main holds now, so it can be required by a tagged version.

- Release the root module as v0.8.0 by running go-dt's Release workflow (module `root`, version `v0.8.0`) with `gh workflow run`. Don't create the tag by hand. The changes since v0.7.2 add API (`dt.SemVer`, `dt.VersionLabel`, the git types' `ErrKV` methods) and change behavior (`ErrKV` on the path types now returns the full path), so a pre-v1 minor bump fits.
- Before running it, confirm that `just ensure-valid` passes with `GOWORK=off` on main and that main matches origin/main.
- Watch the workflow until it finishes, and confirm that the `v0.8.0` tag and GitHub release exist and that `go list -m github.com/mikeschinkel/go-dt@v0.8.0` resolves through the module proxy.
- Only the root module is released. dtx, appinfo and dtglob keep their current tags.
