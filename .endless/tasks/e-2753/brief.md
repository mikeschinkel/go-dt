## Objective

Fix dtx's OS-specific path segment parsers, then decide whether a fixed `ParseOSPathSegment` moves into go-dt as `ParsePathSegment`, alongside segment types for specific filesystems.

## What a session needs to start

- dtx's `ParseOSPathSegment`, `ParseDarwinPathSegment`, `ParseLinuxPathSegment` and `ParseWindowsPathSegment` (dtx/path_segments.go) have these faults:
  - they cap length at 255 runes, while Linux limits names to 255 bytes and Windows to 255 UTF-16 code units, so they accept names the OS rejects;
  - the Windows reserved-name list misses `CONIN$`, `CONOUT$` and the superscript forms `COM¹`–`COM³` and `LPT¹`–`LPT³`;
  - `validateNix` returns `errors.New` strings rather than go-dt sentinels.
- A further limit is not a bug: valid names depend on the filesystem, not only the OS (NTFS, FAT or SMB mounted on Linux), so a parser keyed to `runtime.GOOS` is exact only for the OS's native filesystem.
- E-2740 left `ParsePathSegment` out of go-dt, giving that limit and the post-v1 rule that a parser's rules can be loosened but not tightened without breaking callers.
- Mike, 2026-12-04: an OS-native parser would be good enough for go-dt after v1 if go-dt also has segment types for each filesystem whose naming rules differ, and documents the limitation. He named NTFS and FAT as examples and expects the others that matter too. Filesystems whose rules differ, as far as known when this was filed (verify each before relying on it):
  - ext4, XFS, Btrfs, ZFS (Linux): any byte except `/` and NUL, up to 255 bytes;
  - APFS (macOS): UTF-8, up to 255 characters, normalization-insensitive and by default case-insensitive;
  - HFS+ (older macOS): up to 255 UTF-16 units, stored in decomposed Unicode, and `:` is reserved;
  - NTFS and ReFS (Windows): up to 255 UTF-16 units; no `< > : " / \ | ? *` or control characters, no trailing dot or space, and no reserved device names, through the Win32 API;
  - FAT32 with long names (VFAT) and exFAT: up to 255 UTF-16 units and NTFS's forbidden characters, with case-insensitive matching;
  - SMB/CIFS mounts take the rules of the server's filesystem, usually NTFS. It would help to point developers to a package that tells them which filesystem a mount uses; he suggested go-fsutil, which needs checking, since no such package is in the go-pkgs set.

## Success criteria

- The three faults are fixed, with tests in dtx's test module.
- Mike has decided whether `ParsePathSegment` moves into go-dt with filesystem-specific segment types.
