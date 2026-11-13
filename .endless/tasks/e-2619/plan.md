# E-2619 plan: parse and compare versions

Three types, from loosest to strictest. Each narrower type converts to the
wider one with a plain type conversion:
SemVer -> Version -> VersionLabel.

Files: `version.go` (Version, moved out of `types.go`), `version_label.go`,
`semver.go`, sentinels in `errors.go`, README, and tests in `test/`.

## Version

`ParseVersion(s string, args *ParseVersionArgs) (Version, error)`.
`ParseVersionArgs` is empty for now; nil means defaults. The text is kept
as given. Accepted:

- an optional leading `v`;
- a number, then zero or more `.<number>` parts. Leading zeros are allowed
  and compare as numbers;
- the second and third dot-separated parts, when present, are each a
  number or start with a known pre-release word (below). Otherwise the
  parse fails with `ErrInvalidMinorVersion` or `ErrInvalidPatchVersion`.
  So `1.x.7` and `1.2.x` fail, and `1.0.rc1` parses. From the fourth part
  on, anything is allowed (`2.45.1.windows.1`);
- then any suffix (`-rc1`, ` (Apple Git-155)`, `.windows.1`).

Refused: empty text (`ErrEmpty`), no leading number
(`ErrInvalidMajorVersion`), a control character (`ErrControlCharacter`),
leading or trailing whitespace (`ErrSurroundingWhitespace`), and a number
too large for an `int` (the error for its position).

Methods:

- `Major()`, `Minor()`, `Patch() int`: 0 when the part is absent or the
  value is invalid.
- `Numbers() []int`: every leading number, in order. Its length shows
  which parts are present.
- `Suffix() string`: the text after the numbers.
- `Compare(other Version) int`: -1, 0 or 1. Numbers are compared one at a
  time, a missing part counting as 0 (`1.2` equals `1.2.0`). When the
  numbers are equal, the suffixes are compared by the rule below.
- `CompareFunc(other Version, fn func(a, b string) int) int`: like
  `Compare`, but `fn` compares the two suffixes when the numbers are
  equal.
- `ToSemVer() (SemVer, error)`: `ParseSemVer`'s result and error.
- `Validate() error`, `Valid() bool`, `ErrKV() ErrKV`.

### Suffix order

A known pre-release word, matched without regard to case, may follow the
numbers directly or after a `-` or `.`: `dev` < `alpha`/`a` < `beta`/`b` <
`pre`/`preview` < `rc`/`c` < no suffix. A number after the word, with or
without a `.` between, compares as a number (`rc2` < `rc10`). A suffix
beginning with `-` and an unknown word is a pre-release too: it sorts above
`rc` and below no suffix, and two of them compare by SemVer 2.0.0 section
11. Any other suffix is ignored, so `2.50.1 (Apple Git-155)` equals
`2.50.1`.

## SemVer

`ParseSemVer(s string, args *ParseSemVerArgs) (SemVer, error)`: SemVer 2.0.0
with an optional leading `v`, kept as given. Faults:
`ErrInvalidMajorVersion`, `ErrInvalidMinorVersion`,
`ErrInvalidPatchVersion`, `ErrLeadingZero`, `ErrInvalidPreRelease`,
`ErrInvalidBuildMetadata`, `ErrEmpty`, each joined with `ErrInvalidSemVer`.

Methods: `Major()`, `Minor()`, `Patch() int`; `Numbers() []int` (always
three for a valid value); `PreRelease() string`; `BuildMetadata() string`;
`HasVPrefix() bool`; `Compare(other SemVer) int` by section 11, ignoring
build metadata; `CompareFunc(other SemVer, fn func(a, b SemVer) int) int`,
which calls `fn` only when `Compare` returns 0, so a caller can order by
build metadata; `Validate() error`; `Valid() bool`; `ErrKV() ErrKV`.

## VersionLabel

`ParseVersionLabel(s string, args *ParseVersionLabelArgs) (VersionLabel,
error)`: any non-empty, valid UTF-8 text with no control characters and no
leading or trailing whitespace, such as `latest` or `r1234`. Labels have
no order of their own: `CompareFunc(other VersionLabel, fn func(a, b
VersionLabel) int) int` orders them by the caller's `fn`. Also
`Validate() error`, `Valid() bool`, `ErrKV() ErrKV`.

## Errors

New sentinels, each with its own doc comment: `ErrInvalidVersion`,
`ErrInvalidSemVer`, `ErrInvalidVersionLabel`, `ErrInvalidMajorVersion`,
`ErrInvalidMinorVersion`, `ErrInvalidPatchVersion`, `ErrLeadingZero`,
`ErrInvalidPreRelease`, `ErrInvalidBuildMetadata`. Every parse error wraps
its type's sentinel, the fault's sentinel, and the input.

## Docs and release

Rewrite the README's Version section, add SemVer and VersionLabel, and
update the doc comments. Release as v0.7.3: the change only adds API.

## Comments explain the choices

Each type's and parser's doc comment says why it was designed this way,
not only what it accepts: why Version needs a leading number (so it can
be compared) and checks its second and third parts (so no number is
dropped silently), where the suffix order comes from (PEP 440) and why
unknown `-` words sort where they do, why SemVer keeps a leading `v` (Go
module tags), why SemVer.Compare ignores build metadata (section 11
requires it) and how CompareFunc serves callers who need it, and why
VersionLabel has no order of its own.
