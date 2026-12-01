# E-2708 plan: trim dt.Version and dt.VersionLabel to universal rules

## The rules

**VersionLabel**: `ParseVersionLabel` keeps its current rules unchanged (`versionTextFault`: non-empty, valid UTF-8, no control characters, no leading or trailing whitespace).

**Version**: `ParseVersion` checks, in order:

1. `versionTextFault` (ErrEmpty, ErrInvalidUTF8, ErrControlCharacter, ErrSurroundingWhitespace).
2. Strip one optional lowercase `v`.
3. A run of ASCII digits must follow, or it fails with the new `ErrMissingLeadingDigit`.
4. **Epoch**: if that run is followed by `:` (Debian, RPM, pacman) or `!` (PEP 440), the run is the epoch, and another run of ASCII digits must follow the separator (`ErrMissingLeadingDigit` otherwise). That run is the first release number.
5. **Release numbers**: the first number, then each further `.` followed by an ASCII digit run, stopping at the first part that is not a number.
6. **Size**: the epoch and every release number must fit in an int32 (`strconv.ParseInt(d, 10, 32)`), or it fails with the new `ErrNumberTooLarge` joined with strconv's `*NumError`. The limit is the same on every platform.
7. **Wildcard**: if the release numbers are followed by `.` and a part that is exactly `x`, `X` or `*` (ending at `.`, `-`, `+`, a space or the end of the text), it fails with the new `ErrVersionWildcard`. So `1.x`, `1.2.x`, `1.x.7`, `1.2.*` and `2.x-dev` fail; `5.1.8-6.el9.x86_64` and `2.45.1.windows.1` parse.
8. Everything after the release numbers is the suffix, unconstrained.

Every failure wraps `ErrInvalidVersion`, the fault sentinel and `"input", s`, as today. The text is kept exactly as given.

## Methods on Version

All of them reparse the string with one unexported `parseVersion` returning `versionParts{epoch int; numbers []int; suffix string}`. A Version is expected to be validated, either parsed or hard-coded, so on invalid text they return zero values (`nil` for `Numbers`), as their doc comments say.

- `Epoch() int`: the epoch, 0 when there is none (Debian's and PEP 440's default).
- `Major() int`, `Minor() int`, `Patch() int`: the 1st, 2nd and 3rd release numbers, 0 when absent. The doc comments say these are positions in the text, not SemVer's compatibility promises; meanings such as "Java 8" for `1.8.0_292` come from outside the text.
- `Numbers() []int`: every release number, never the epoch. Its length tells `1` from `1.0`, and `Numbers()[3]` reaches a fourth number.
- `Suffix() string`: the exact text after the release numbers, separator included (`-1` for `1:2.30-1`, ` (Apple Git-155)` for `2.50.1 (Apple Git-155)`, `w` for `1.1.1w`).
- `Validate`, `Valid`, `ErrKV` and `ParseVersionArgs`: unchanged.

Example: `1:2.30-1` gives Epoch 1, Major 2, Minor 30, Patch 0, Numbers `[2 30]`, Suffix `-1`. Leading zeros stay in the text; `01.2` gives Numbers `[1 2]`.

## Removals

- `semver.go` in full: `SemVer`, `ParseSemVer`, `ParseSemVerArgs` and their helpers.
- From `version.go`: `Compare`, `CompareFunc`, `ToSemVer`, the pre-release rank table, `startsWithPreReleaseWord`, `parseVersionSuffix`, `compareVersionSuffixes`, `compareDigits`, `leadingLetters`, `isASCIILetter` and `versionPartSentinel`. `leadingDigits` stays; `numberAt` stays if Major/Minor/Patch use it.
- From `version_label.go`: `VersionLabel.CompareFunc`.
- From `errors.go`: `ErrInvalidSemVer`, `ErrInvalidMajorVersion`, `ErrInvalidMinorVersion`, `ErrInvalidPatchVersion`, `ErrLeadingZero`, `ErrInvalidPreRelease` and `ErrInvalidBuildMetadata`. The version block gains `ErrMissingLeadingDigit`, `ErrNumberTooLarge` and `ErrVersionWildcard`, and its comments describe the new rules.
- `isAllDigits` (in `host_domain_name.go`) stays.

## Docs

- Rewrite the doc comments on `Version`, `ParseVersion`, `VersionLabel` and `ParseVersionLabel` for two types (no "three types", no SemVer, no ordering).
- README: the type hierarchy shows VersionLabel → Version only. Rewrite the "Version Types", "Version" and "VersionLabel" subsections for the new rules, methods and sentinels, delete the "SemVer" subsection, and point developers whose versions break the rules (over-large numbers, wildcards, no leading digit) at `VersionLabel` or their own type.

## Tests

- Delete `test/semver_test.go`.
- Rewrite `test/version_test.go` as tables:
  - valid Versions with expected Epoch/Major/Minor/Patch/Numbers/Suffix: `1.2.3`, `v1.0.0-rc.1+build.5`, `1!2.0`, `1:2.30-1`, `2:8.2.2637-20.el9`, `2.50.1 (Apple Git-155)`, `2.45.1.windows.1`, `1.8.5.6`, `1.1.1w`, `17.0.2+8`, `2024.10`, `20240203`, `5.1.8-6.el9.x86_64`, `01.2`, `1.0rc1`;
  - invalid Versions with their sentinels: empty, invalid UTF-8, a control character, surrounding whitespace, `latest`, `r1234`, `V1.0`, `1:`, `1!x`, `1.x`, `1.2.x`, `1.x.7`, `1.2.*`, `2.x-dev`, a release number and an epoch above MaxInt32 (each also wrapping `strconv.ErrRange`);
  - VersionLabel: valid `latest`, `stable`, `go1.22`, `r1234`; each text fault;
  - widening: every valid Version converts to a valid VersionLabel;
  - ErrKV for both types.
- `go test ./...` passes in the root and `test/` modules, and `just lint` is clean.
