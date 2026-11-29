Endless E-2445 added `endless-go gomod next-version|floors|release-check`, built once for any Go repo instead of as go-dt-only bash recipes (the plan go-dt E-2441 had, now superseded). go-dt's justfile does not call them yet. Carried from E-2445 (Mike, 2026-10-26):

- floors scans a directory of repos; go-dt's recipe defaults --root to the parent directory, since CI with GOWORK=off already catches unpublished requires inside one repo.
- The Go module proxy decides "published"; git ls-remote only labels a miss (tagged-not-resolvable vs never-tagged). A replaced require still has its upstream state checked; the zero pseudo-version is reported as placeholder, not a failure.
- next-version proposes from the module's own API diff (minor on v0 / major on v1+ for any incompatible change, else patch). A require crossing a 0.X boundary only warns; whether it should force a minor is open in EQ-126 to EQ-128.
- release-check refuses a dirty worktree, a HEAD that differs from origin's default branch, a wrong module path, a replace, an unpublished require, an untidy go.mod, an existing tag, a version not above the previous tag, or an API diff it cannot compute; it runs go test (module and test/) only when all else passes.
- Each command takes --json; refusals exit 1, usage errors 2. Reference: the "Go module release checks" section of Endless's guide reference.
- Agents never trigger the Release workflow; the user does. Writing release descriptions is out of scope.
