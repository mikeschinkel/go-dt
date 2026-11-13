Decided with Mike, 2026-11-13:

- Version starts with a number (optionally after `v`), then any suffix
  (Q1 A). Versions without a leading number, such as `latest` and
  `r1234`, are VersionLabels (Q5 A). A label orders only through the
  caller's CompareFunc, so Subversion revisions can still be ordered.
  Rejected: letting Version take any letter prefix, which would make `r5`
  equal `v5` without warning.
- Suffix order (Q2 D): known pre-release words in PEP 440's order, numbers
  after a word compared as numbers, unknown `-` words sorted between `rc`
  and the release, other suffixes ignored, plus CompareFunc to replace the
  rule. Rejected: SemVer section 11 alone, where `rc10` sorts below `rc2`.
  SemVer.Compare still follows section 11 exactly.
- SemVer accepts a leading `v` and keeps it (Q3 B), because Go module tags
  are the main SemVers in Mike's code. HasVPrefix reports it.
- Accessors return int, 0 when absent, plus Numbers() []int (Q4 E). A
  Version can have four or more numbers (`1.8.5.6`), which a fixed-size
  Missing() could not report.
- The second and third parts must be numbers or known pre-release words
  (the "1.x.7" question, B), so a version never parses while silently
  dropping a number. `1.x` and `1.2.x` are ranges, which go-binaries'
  constraints express.
- Parsers take a pointer Args, last, even while empty, so adding an option
  never changes a signature.
- Errors name the fault (ErrInvalidMinorVersion and so on), joined with the
  type's sentinel.
- SemVer.Compare ignores build metadata, as section 11 requires;
  SemVer.CompareFunc lets callers that need it order by it.
- Version.ToSemVer returns an error, not a bool, so the caller learns why.

Today only go-dt's appinfo uses dt.Version, and only to store it, so the
stricter Version breaks no caller's build.
