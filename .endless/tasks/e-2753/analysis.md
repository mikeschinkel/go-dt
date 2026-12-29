## Why parsers and not types

Mike agreed on 2026-12-28 that parsers are the least likely to cause compatibility problems. In Go, `type WindowsPathSegment PathSegment` inherits none of `PathSegment`'s methods and does not satisfy the joins' `pathPart` constraint, so per-OS types would mean copying the API or casting. The OS question also applies to `DirPath` and `Filename`, so a typed segment would lose its OS once joined. Types can be added later without breaking anyone.

## Why no GOOS-keyed parser

Software may prepare names for another OS, so the developer names the target. A developer who wants the host's rules can switch on `runtime.GOOS`.

## Why the Windows version is an argument

Mike preferred one Windows parser to a separate one for versions before Windows 11. Only one rule differs: a reserved name followed by an extension. Go's `internal/filepathlite` says Windows 11 no longer reserves these; Microsoft's file-naming page does not mention a version difference. The Windows test checks this against the real OS. The available VM runs Windows Server 2025, so it shows the newer behavior only.

A build number carries the version because Windows 10 and 11 both report major version 10.

The constants are named for the range of versions whose rules they select, because Mike found single-release names wrong for them. `Darwin` rather than `macOS` follows Go's own term, also at his request.

## Decided by the planning session under Mike's "refusal for safety" principle

Off Windows there is no running Windows to default to, so an unset build applies the stricter rules from before Windows 11. Wrongly refusing `NUL.txt` gives an error the developer can see and override; wrongly accepting it can lose data written on Windows 10.

## Why each parser has its own args type

Mike asked for this on 2026-12-28: the Linux and Darwin options are the same today, but separate types let them diverge without breaking callers. He suggested deriving both from an unexported `pathSegmentArgs`. The plan declares the fields in each struct instead: `type LinuxPathSegmentArgs pathSegmentArgs` compiles and works for callers, but `go doc` would show the unexported name and hide the fields, and embedding the unexported type would stop callers in other packages from setting the field in a composite literal.

## Where the rules come from

- **Darwin:** measured on macOS with APFS. The limit is 255 UTF-16 units of the name as given: 127 emoji are accepted and 128 refused. Invalid UTF-8 is refused. APFS also refuses code points that its Unicode version leaves unassigned; the parser does not check that, because the set changes between macOS releases, and the doc comment says so.
- **Windows:** Microsoft's file-naming page lists the superscript forms. It does not list `CONIN$` or `CONOUT$`; Go's `internal/filepathlite` treats them as reserved and explains why. The same code ignores spaces before the extension.
- **Windows and invalid UTF-8:** not checked. Go represents legitimate NTFS names holding unpaired surrogates as invalid UTF-8, so refusing it would refuse real names.
- **Filesystems:** names on NTFS, FAT and exFAT follow roughly the Windows rules even when mounted on Linux, which is why the docs point developers there by target. No go-pkgs package detects a mount's filesystem.
