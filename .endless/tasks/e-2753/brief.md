## Objective

Fix dtx's OS-specific path segment parsers, then decide whether a fixed `ParseOSPathSegment` moves into go-dt as `ParsePathSegment`, alongside segment types for specific filesystems.

## What a session needs to start

- dtx's `ParseOSPathSegment`, `ParseDarwinPathSegment`, `ParseLinuxPathSegment` and `ParseWindowsPathSegment` (dtx/path_segments.go) have these faults:
  - they cap length at 255 runes, while Linux limits names to 255 bytes and Windows to 255 UTF-16 code units, so they accept names the OS rejects;
  - the Windows reserved-name list misses `CONIN$`, `CONOUT$` and the superscript forms `COM¹`–`COM³` and `LPT¹`–`LPT³`;
  - `validateNix` returns `errors.New` strings rather than go-dt sentinels.
- A further limit is not a bug: valid names depend on the filesystem, not only the OS (NTFS, FAT or SMB mounted on Linux), so a parser keyed to `runtime.GOOS` is exact only for the OS's native filesystem.
- E-2740 left `ParsePathSegment` out of go-dt, giving that limit and the post-v1 rule that a parser's rules can be loosened but not tightened without breaking callers. It documented the absence in `PathSegment`'s doc comment and README's PathSegment section, both pointing to `dtx.ParseOSPathSegment`.
- Mike, 2026-12-04: an OS-native parser would be good enough for go-dt after v1 if go-dt also has types for specific filesystems (such as `NTFSPathSegment` and `FATPathSegment`) and documents the limitation. It would help to point developers to a package that tells them which filesystem a mount uses; he suggested go-fsutil, which needs checking, since no such package is in the go-pkgs set.

## Success criteria

- The three faults are fixed, with tests in dtx's test module.
- Mike has decided whether `ParsePathSegment` moves into go-dt with filesystem-specific segment types. If it does, PathSegment's doc comment and README stop saying go-dt has no `ParsePathSegment`.
