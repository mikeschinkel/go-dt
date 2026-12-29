package dt

import (
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

// maxPathSegmentLen is the longest name Linux, Darwin and Windows allow. Each
// counts it in its own unit: bytes on Linux, UTF-16 code units on the others.
const maxPathSegmentLen = 255

// WindowsBuild is a Windows build number, as RtlGetVersion reports it.
// ParseWindowsPathSegment uses it to choose between rules that changed from
// one version of Windows to another.
type WindowsBuild uint32

const (
	// WindowsPre11Build selects the rules of versions before Windows 11. Its
	// value is the last Windows 10 build.
	WindowsPre11Build WindowsBuild = 19045

	// Windows11OrLaterBuild selects the rules of Windows 11 and later. Its
	// value is the first Windows 11 build, where those rules begin.
	Windows11OrLaterBuild WindowsBuild = 22000
)

// LinuxPathSegmentArgs holds ParseLinuxPathSegment's options; nil means the
// defaults.
type LinuxPathSegmentArgs struct {
	// AllowDotSegments accepts "." and "..", which name the current and the
	// parent directory.
	AllowDotSegments bool
}

// DarwinPathSegmentArgs holds ParseDarwinPathSegment's options; nil means the
// defaults.
type DarwinPathSegmentArgs struct {
	// AllowDotSegments accepts "." and "..", which name the current and the
	// parent directory.
	AllowDotSegments bool
}

// WindowsPathSegmentArgs holds ParseWindowsPathSegment's options; nil means
// the defaults.
type WindowsPathSegmentArgs struct {
	// AllowDotSegments accepts "." and "..", which name the current and the
	// parent directory.
	AllowDotSegments bool

	// Build is the version of Windows the segment is for. Zero means the
	// running Windows or, on any other OS, the rules of versions before
	// Windows 11, which refuse more.
	Build WindowsBuild
}

// ParseLinuxPathSegment returns s as a PathSegment that is valid as one name
// on Linux's native filesystems, such as ext4, XFS and Btrfs, whatever OS the
// program runs on. s must be non-empty, hold no '/' or NUL, be at most 255
// bytes long and, unless args allows them, not be "." or "..". Linux does not
// require UTF-8, so neither does this parser.
//
// Choose the parser for the filesystem that will hold the name, not for the
// host: a FAT, exFAT or NTFS volume mounted on Linux needs
// ParseWindowsPathSegment.
//
// An error wraps ErrInvalidPathSegment and the sentinel of the first rule s
// breaks. args may be nil.
func ParseLinuxPathSegment(s string, args *LinuxPathSegmentArgs) (ps PathSegment, err error) {
	var rule error

	allowDots := args != nil && args.AllowDotSegments
	kvs, rule, done := checkCommonPathSegment(s, allowDots)
	if done {
		goto end
	}
	kvs, rule = checkUnixPathSegment(s)
	if rule != nil {
		goto end
	}
	kvs, rule = checkPathSegmentLen(len(s))
end:
	return newPathSegment(s, rule, kvs)
}

// ParseDarwinPathSegment returns s as a PathSegment that is valid as one name
// on APFS, macOS's native filesystem, whatever OS the program runs on. s must
// be non-empty, valid UTF-8, hold no '/' or NUL, be at most 255 UTF-16 code
// units long and, unless args allows them, not be "." or "..".
//
// APFS also refuses characters its version of Unicode does not define. This
// parser accepts them, because the set changes between macOS releases.
//
// Choose the parser for the filesystem that will hold the name, not for the
// host: a FAT, exFAT or NTFS volume mounted on macOS needs
// ParseWindowsPathSegment.
//
// An error wraps ErrInvalidPathSegment and the sentinel of the first rule s
// breaks. args may be nil.
func ParseDarwinPathSegment(s string, args *DarwinPathSegmentArgs) (ps PathSegment, err error) {
	var rule error

	allowDots := args != nil && args.AllowDotSegments
	kvs, rule, done := checkCommonPathSegment(s, allowDots)
	if done {
		goto end
	}
	kvs, rule = checkUnixPathSegment(s)
	if rule != nil {
		goto end
	}
	if !utf8.ValidString(s) {
		rule = ErrInvalidUTF8
		goto end
	}
	kvs, rule = checkPathSegmentLen(utf16Len(s))
end:
	return newPathSegment(s, rule, kvs)
}

// ParseWindowsPathSegment returns s as a PathSegment that is valid as one name
// on Windows, whatever OS the program runs on. s must:
//
//   - be non-empty and, unless args allows them, not be "." or ".."
//   - hold no control character below 0x20 and none of < > : " / \ | ? *
//   - not end with a space or a period
//   - not be a reserved device name, ignoring ASCII case: CON, PRN, AUX, NUL,
//     COM1 to COM9, LPT1 to LPT9, COM or LPT followed by a superscript 1, 2 or
//     3, CONIN$ or CONOUT$. Windows 11 can store a file under most of these
//     when given a full path, but the name alone still means the device.
//   - before Windows 11, not be a reserved device name followed by an
//     extension, such as NUL.txt, which those versions treat as the device
//   - be at most 255 UTF-16 code units long
//
// args.Build says which version of Windows s is for. When it is zero, the
// result for a reserved name with an extension depends on the running Windows;
// set it to get the same result everywhere.
//
// The rules also suit FAT, exFAT and NTFS volumes mounted on other systems.
// Invalid UTF-8 is accepted, because Go uses it to represent Windows names
// that hold unpaired surrogates.
//
// An error wraps ErrInvalidPathSegment and the sentinel of the first rule s
// breaks. args may be nil.
func ParseWindowsPathSegment(s string, args *WindowsPathSegmentArgs) (ps PathSegment, err error) {
	var rule error
	var build WindowsBuild

	allowDots := args != nil && args.AllowDotSegments
	kvs, rule, done := checkCommonPathSegment(s, allowDots)
	if done {
		goto end
	}
	kvs, rule = checkWindowsCharacters(s)
	if rule != nil {
		goto end
	}
	if args != nil {
		build = args.Build
	}
	if build == 0 {
		build = hostWindowsBuild()
	}
	kvs, rule = checkWindowsDeviceName(s, build)
	if rule != nil {
		goto end
	}
	kvs, rule = checkPathSegmentLen(utf16Len(s))
end:
	return newPathSegment(s, rule, kvs)
}

// newPathSegment returns s as a PathSegment when rule is nil, and otherwise an
// empty PathSegment with an error wrapping ErrInvalidPathSegment and rule.
func newPathSegment(s string, rule error, kvs []ErrKV) (ps PathSegment, err error) {
	if rule != nil {
		err = NewErr(ErrInvalidPathSegment, rule, StringKV("input", s), kvs)
		goto end
	}
	ps = PathSegment(s)
end:
	return ps, err
}

// checkCommonPathSegment applies the rules every OS shares: s is non-empty and
// is "." or ".." only when allowDots is set. done reports that no other rule
// needs checking, because s broke one of these or is an allowed dot segment.
func checkCommonPathSegment(s string, allowDots bool) (kvs []ErrKV, rule error, done bool) {
	switch s {
	case "":
		rule = ErrEmpty
		done = true
	case ".", "..":
		if !allowDots {
			rule = ErrDotSegment
		}
		done = true
	}
	return kvs, rule, done
}

// checkUnixPathSegment applies the character rules Linux and Darwin share: no
// '/' and no NUL.
func checkUnixPathSegment(s string) (kvs []ErrKV, rule error) {
	i := strings.IndexAny(s, "/\x00")
	if i < 0 {
		goto end
	}
	kvs = []ErrKV{IntKV("position", i)}
	rule = ErrContainsSlash
	if s[i] == 0 {
		rule = ErrControlCharacter
	}
end:
	return kvs, rule
}

// checkWindowsCharacters applies Windows's character rules: no control or
// reserved character anywhere, and no space or period at the end. s must not
// be empty.
func checkWindowsCharacters(s string) (kvs []ErrKV, rule error) {
	for i, r := range s {
		switch {
		case r < 0x20:
			rule = ErrControlCharacter
		case strings.ContainsRune(`<>:"/\|?*`, r):
			rule = ErrInvalidCharacter
		default:
			continue
		}
		kvs = []ErrKV{IntKV("position", i), StringKV("character", string(r))}
		goto end
	}
	switch s[len(s)-1] {
	case ' ':
		rule = ErrTrailingSpace
	case '.':
		rule = ErrTrailingPeriod
	}
end:
	return kvs, rule
}

// checkWindowsDeviceName applies Windows's reserved-name rule for build. A
// name with an extension is reserved only before Windows 11, where spaces
// between the name and its extension do not matter.
func checkWindowsDeviceName(s string, build WindowsBuild) (kvs []ErrKV, rule error) {
	name, _, hasExt := strings.Cut(s, ".")
	if hasExt && build >= Windows11OrLaterBuild {
		goto end
	}
	name = strings.TrimRight(name, " ")
	if !isWindowsDeviceName(name) {
		goto end
	}
	rule = ErrReservedDeviceName
	kvs = []ErrKV{StringKV("device_name", name)}
end:
	return kvs, rule
}

// isWindowsDeviceName reports whether name, which has no extension, is one
// Windows reserves for a device. Microsoft documents all of them except CONIN$
// and CONOUT$, which Windows opens as the console just as it does CON.
func isWindowsDeviceName(name string) bool {
	switch strings.Map(asciiUpper, name) {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$",
		"COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9",
		"COM¹", "COM²", "COM³",
		"LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9",
		"LPT¹", "LPT²", "LPT³":
		return true
	}
	return false
}

// asciiUpper returns the uppercase of an ASCII letter and any other rune
// unchanged. strings.ToUpper would also turn letters such as the dotless i
// into ASCII ones, and so match names Windows does not reserve.
func asciiUpper(r rune) rune {
	if 'a' <= r && r <= 'z' {
		r -= 'a' - 'A'
	}
	return r
}

// checkPathSegmentLen applies the length rule to a segment n units long.
func checkPathSegmentLen(n int) (kvs []ErrKV, rule error) {
	if n <= maxPathSegmentLen {
		goto end
	}
	rule = ErrTooLong
	kvs = []ErrKV{IntKV("length", n), IntKV("max_length", maxPathSegmentLen)}
end:
	return kvs, rule
}

// utf16Len returns the number of UTF-16 code units s encodes to, counting each
// byte of invalid UTF-8 as one.
func utf16Len(s string) (n int) {
	for _, r := range s {
		n += utf16.RuneLen(r)
	}
	return n
}
