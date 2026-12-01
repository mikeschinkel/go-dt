# E-2708 analysis

## Why

Mike, 2026-11-29: go-dt's published types must have rock-solid rules, so scheme-specific version rules move to go-versions (E-2707). SemVer, Version's parsing and comparison, and VersionLabel.CompareFunc all came from E-2619 (commit 5c53329). No go-dt tag contains them: v0.7.2 has only `type Version string` in `types.go`, with no methods. Nothing outside go-dt calls them (a search of the sibling go-pkgs repos and gomion found no uses), so removing them breaks no published API. E-2707 can port SemVer and the comparison code from commit 5c53329.

## The test for what stays

Mike's criterion, from planning: a method belongs on Version if its definition holds for every text ParseVersion accepts. Major/Minor/Patch pass it because they are defined by position (the 1st/2nd/3rd release numbers), not by meaning. calver.org (Major/Minor/Micro) and Python's sys.version_info name the first numbers by position the same way. That a number is a product's "marketing" major version (Java 8 for `1.8.0_292`, macOS Tahoe for 26.x) is out-of-band knowledge, and acceptable.

## Decisions made while planning (Mike, 2026-11-29 to 2026-12-01)

- **Epoch**: keep Major/Minor/Patch and add `Epoch()`, with `:` and `!` hard-coded. Without the epoch skip, Major would return the epoch for Debian, RPM, pacman and PEP 440 versions. These four are the epoch schemes known to planning; no scheme is known where a first number followed by `:` or `!` means anything else.
- **Zero for absent**: the methods return plain int, with 0 for an absent position. A dt.Version is expected to be validated, either parsed or hard-coded (the parse-to-validated-type style Mike credits to Bill Kennedy of Ardan Labs), so invalid text is handled upstream at the parse error. Rejected: `(int, bool)` returns. `Numbers()` stays so a caller can tell `1` from `1.0`, and so a fourth or later number is reachable without a named accessor whose meaning differs between schemes (Windows "revision" or "build", git 1.x unnamed).
- **Number size**: epoch and release numbers above MaxInt32 fail with ErrNumberTooLarge, on every platform. Rejected: a MaxInt limit, because what parses would then depend on the platform; and int64 returns, which serve versions nobody has shown exist. Known date versions fit: Debian's `20240203` is 8 digits, and YYYYMMDDhh (10 digits) fits until 2147. Firefox's 14-digit IDs are build IDs, not versions. A text whose numbers don't fit is a VersionLabel or the developer's own type.
- **Wildcards**: `x`, `X` and `*` as a whole dot-separated part right after the release numbers mean "any", making the text a range, not a version. These fail with ErrVersionWildcard. The match is the exact part only, so `.x86_64` and `.windows` still parse. Composer's `2.x-dev` names a branch, so VersionLabel is its type. The E-2619 rule it replaces ("the second and third parts are each a number or start with a known pre-release word") depended on a scheme's word list.
- **Suffix**: the method is named `Suffix()`. Rejected: `Label()`, which would clash with the type `VersionLabel`, and `Extra()`, which says nothing about where the text is.
- **Evolving the rules later**: an option on ParseVersionArgs can change what ParseVersion accepts, but not what the methods return. A Version is a bare string, so methods can't know which args parsed it. The methods' splitting rules are therefore fixed once released. Evolving them later means new methods that take args, or a parsed type; both are additions.

## Decided without asking (listed to Mike, no objection)

- The `v` prefix is lowercase only, per the agreed rule ("an optional v followed by a digit"). "Digit" means ASCII 0-9.
- The valid-UTF-8 check stays on both types. It is not a scheme rule, and both types already have it.
- ErrMissingLeadingDigit (named like ErrMissingAtSign) replaces ErrInvalidMajorVersion for "no leading digit", keeping errors.go's rule that every parse error wraps a fault sentinel. "Major version" no longer names this fault.
- Leading zeros stay in the text; the methods return their int value, so `1.01` and `1.1` give the same Numbers.
- The README gets no link to go-versions until it exists; E-2707 can add the pointer.
- The repo already meets the go-pkgs baseline (Go 1.27.0 in every go.mod, golangci-lint v2.15.0, the `.endless` exclude in release.yml, the gitignore entries), so the plan has no baseline items.

## Coordination

- E-2675 renames the Parse*Args types. Once this lands, ParseSemVerArgs no longer exists, so E-2675 renames eight types, not nine. Whichever task lands second rebases over the other: ParseVersionArgs and ParseVersionLabelArgs survive here.
- E-2707 (go-versions) follows this task.
