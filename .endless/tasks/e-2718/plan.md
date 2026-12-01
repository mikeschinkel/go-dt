# Plan: release go-dt v0.8.0

go-versions requires go-dt at an untagged commit past v0.7.2, and go-binaries (E-2633) must require go-dt and go-versions by tagged releases. Tag go-dt's root module at what origin/main holds now.

- Release the root module as v0.8.0 by running go-dt's Release workflow (module `root`, version `v0.8.0`) with `gh workflow run`. Don't create the tag by hand. The changes since v0.7.2 add API (`dt.SemVer`, `dt.VersionLabel`, the git types' `ErrKV` methods) and change behavior (`ErrKV` on the path types now returns the full path), so a pre-v1 minor bump fits.
- Before running it, confirm that `just ensure-valid` passes with `GOWORK=off` on main and that main matches origin/main.
- Watch the workflow until it finishes, and confirm that the `v0.8.0` tag and GitHub release exist and that `go list -m github.com/mikeschinkel/go-dt@v0.8.0` resolves through the module proxy.
- Only the root module is released. dtx, appinfo and dtglob keep their current tags.
