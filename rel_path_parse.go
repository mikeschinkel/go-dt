package dt

import (
	"strings"
)

// LinuxRelPathArgs holds the options of ParseLinuxRelFilepath and
// ParseLinuxRelDirPath; nil means the defaults. It has none today.
type LinuxRelPathArgs struct{}

// DarwinRelPathArgs holds the options of ParseDarwinRelFilepath and
// ParseDarwinRelDirPath; nil means the defaults. It has none today.
type DarwinRelPathArgs struct{}

// WindowsRelPathArgs holds the options of ParseWindowsRelFilepath and
// ParseWindowsRelDirPath; nil means the defaults.
type WindowsRelPathArgs struct {
	// Build is the version of Windows the path is for. Zero means the running
	// Windows or, on any other OS, the rules of versions before Windows 11,
	// which refuse more.
	Build WindowsBuild
}

// HostRelPathArgs holds the options of ParseHostRelFilepath and
// ParseHostRelDirPath; nil means the defaults. It has none today.
type HostRelPathArgs struct{}

// ParseLinuxRelFilepath returns s as a RelFilepath that is valid on Linux,
// whatever OS the program runs on, and that never leaves the directory it is
// relative to. s must be non-empty, be relative, and use "/" between segments
// that each pass ParseLinuxPathSegment. So it has no "." or "..", no empty
// segment and no trailing "/". A "\" is an ordinary character, as it is on
// Linux.
//
// An error wraps ErrInvalidRelFilepath and the sentinel of the first rule s
// breaks. args may be nil.
func ParseLinuxRelFilepath(s string, _ *LinuxRelPathArgs) (fp RelFilepath, err error) {
	return parseRelPath[RelFilepath](s, segmentRules{target: linuxTarget}, ErrInvalidRelFilepath)
}

// ParseLinuxRelDirPath returns s as a RelDirPath that is valid on Linux,
// whatever OS the program runs on. It applies ParseLinuxRelFilepath's rules,
// but accepts "." alone for the directory s is relative to.
//
// An error wraps ErrInvalidRelDirPath and the sentinel of the first rule s
// breaks. args may be nil.
func ParseLinuxRelDirPath(s string, _ *LinuxRelPathArgs) (dp RelDirPath, err error) {
	return parseRelPath[RelDirPath](s, segmentRules{target: linuxTarget}, ErrInvalidRelDirPath)
}

// ParseDarwinRelFilepath returns s as a RelFilepath that is valid on macOS,
// whatever OS the program runs on, and that never leaves the directory it is
// relative to. Its rules are ParseLinuxRelFilepath's, except that each segment
// must pass ParseDarwinPathSegment.
//
// An error wraps ErrInvalidRelFilepath and the sentinel of the first rule s
// breaks. args may be nil.
func ParseDarwinRelFilepath(s string, _ *DarwinRelPathArgs) (fp RelFilepath, err error) {
	return parseRelPath[RelFilepath](s, segmentRules{target: darwinTarget}, ErrInvalidRelFilepath)
}

// ParseDarwinRelDirPath returns s as a RelDirPath that is valid on macOS,
// whatever OS the program runs on. It applies ParseDarwinRelFilepath's rules,
// but accepts "." alone for the directory s is relative to.
//
// An error wraps ErrInvalidRelDirPath and the sentinel of the first rule s
// breaks. args may be nil.
func ParseDarwinRelDirPath(s string, _ *DarwinRelPathArgs) (dp RelDirPath, err error) {
	return parseRelPath[RelDirPath](s, segmentRules{target: darwinTarget}, ErrInvalidRelDirPath)
}

// ParseWindowsRelFilepath returns s as a RelFilepath that is valid on Windows,
// whatever OS the program runs on, and that never leaves the directory it is
// relative to. s may use "/" and "\" between segments; the result uses "/", as
// git and io/fs do and as Windows accepts. s must be non-empty, have no drive
// and no separator at its start or end, and each segment must pass
// ParseWindowsPathSegment. So it has no "." or ".." and no empty segment.
//
// An error wraps ErrInvalidRelFilepath and the sentinel of the first rule s
// breaks. args may be nil.
func ParseWindowsRelFilepath(s string, args *WindowsRelPathArgs) (fp RelFilepath, err error) {
	return parseRelPath[RelFilepath](s, args.rules(), ErrInvalidRelFilepath)
}

// ParseWindowsRelDirPath returns s as a RelDirPath that is valid on Windows,
// whatever OS the program runs on. It applies ParseWindowsRelFilepath's rules,
// but accepts "." alone for the directory s is relative to.
//
// An error wraps ErrInvalidRelDirPath and the sentinel of the first rule s
// breaks. args may be nil.
func ParseWindowsRelDirPath(s string, args *WindowsRelPathArgs) (dp RelDirPath, err error) {
	return parseRelPath[RelDirPath](s, args.rules(), ErrInvalidRelDirPath)
}

// ParseHostRelFilepath returns s as a RelFilepath that is valid on the OS the
// program runs on. It applies ParseWindowsRelFilepath's rules on Windows,
// ParseDarwinRelFilepath's on macOS and iOS, and ParseLinuxRelFilepath's on
// every other OS. A leading "~" is an ordinary character.
//
// Use it for paths this machine will use. For a path meant for another
// machine, call that OS's parser.
//
// An error wraps ErrInvalidRelFilepath and the sentinel of the first rule s
// breaks. args may be nil.
func ParseHostRelFilepath(s string, _ *HostRelPathArgs) (fp RelFilepath, err error) {
	return parseRelPath[RelFilepath](s, segmentRules{target: hostTarget()}, ErrInvalidRelFilepath)
}

// ParseHostRelDirPath returns s as a RelDirPath that is valid on the OS the
// program runs on. It applies ParseHostRelFilepath's rules, but accepts "."
// alone for the directory s is relative to.
//
// An error wraps ErrInvalidRelDirPath and the sentinel of the first rule s
// breaks. args may be nil.
func ParseHostRelDirPath(s string, _ *HostRelPathArgs) (dp RelDirPath, err error) {
	return parseRelPath[RelDirPath](s, segmentRules{target: hostTarget()}, ErrInvalidRelDirPath)
}

func (a *WindowsRelPathArgs) rules() (r segmentRules) {
	r.target = windowsTarget
	if a != nil {
		r.build = a.Build
	}
	return r
}

// parseRelPath returns s, with "/" as its separator, as a P when it passes
// rules, and otherwise an empty P with an error wrapping typeErr and the
// sentinel of the rule broken. Only a RelDirPath may be ".".
func parseRelPath[P RelFilepath | RelDirPath](s string, rules segmentRules, typeErr error) (p P, err error) {
	var kvs []ErrKV
	var rule error

	_, isDir := any(p).(RelDirPath)
	if isDir && s == "." {
		p = P(s)
		goto end
	}
	kvs, rule = checkRelPath(s, rules)
	if rule != nil {
		err = newParseErr(typeErr, rule, s, kvs)
		goto end
	}
	if rules.target == windowsTarget {
		s = strings.ReplaceAll(s, `\`, "/")
	}
	p = P(s)
end:
	return p, err
}

// checkRelPath returns the sentinel of the first rule s breaks as a relative
// path, with metadata about it, or a nil rule when s passes them all.
func checkRelPath(s string, rules segmentRules) (kvs []ErrKV, rule error) {
	switch {
	case s == "":
		rule = ErrEmpty
	case rules.target.isSeparator(s[0]):
		rule = ErrAbsolutePath
	case rules.target == windowsTarget && hasDriveRoot(s):
		rule = ErrAbsolutePath
	case rules.target == windowsTarget && hasDrive(s):
		rule = ErrDriveRelativePath
	case rules.target.isSeparator(s[len(s)-1]):
		rule = ErrTrailingSeparator
	}
	if rule != nil {
		goto end
	}
	for seg := range splitPath(s, rules.target) {
		if seg == "" {
			rule = ErrEmptySegment
			goto end
		}
		kvs, rule = checkPathSegment(seg, rules)
		if rule != nil {
			kvs = append([]ErrKV{StringKV("segment", seg)}, kvs...)
			goto end
		}
	}
end:
	return kvs, rule
}
