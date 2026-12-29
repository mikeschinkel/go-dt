package dt

import (
	"strings"
)

// LinuxPathArgs holds the options of ParseLinuxFilepath, ParseLinuxDirPath and
// ParseLinuxEntryPath; nil means the defaults.
type LinuxPathArgs struct {
	// AllowTilde accepts a path that is "~" or begins with "~/", and keeps the
	// "~" as a literal name.
	AllowTilde bool
}

// DarwinPathArgs holds the options of ParseDarwinFilepath, ParseDarwinDirPath
// and ParseDarwinEntryPath; nil means the defaults.
type DarwinPathArgs struct {
	// AllowTilde accepts a path that is "~" or begins with "~/", and keeps the
	// "~" as a literal name.
	AllowTilde bool
}

// WindowsPathArgs holds the options of ParseWindowsFilepath,
// ParseWindowsDirPath and ParseWindowsEntryPath; nil means the defaults.
type WindowsPathArgs struct {
	// AllowTilde accepts a path that is "~" or begins with "~" and a
	// separator, and keeps the "~" as a literal name.
	AllowTilde bool

	// AllowDriveRelative accepts a path such as C:x, which depends on the
	// drive's current directory and is often a typo for C:\x.
	AllowDriveRelative bool

	// AllowDevicePaths accepts a path that begins with \\.\, which names a
	// device rather than a file. Only its characters are checked.
	AllowDevicePaths bool

	// Build is the version of Windows the path is for. Zero means the running
	// Windows or, on any other OS, the rules of versions before Windows 11,
	// which refuse more.
	Build WindowsBuild
}

// HostPathArgs holds the options of ParseHostFilepath, ParseHostDirPath,
// ParseHostDirPaths and ParseHostEntryPath; nil means the defaults. Its fields
// matter only when the program runs on Windows.
type HostPathArgs struct {
	// AllowDriveRelative accepts a path such as C:x, which depends on the
	// drive's current directory and is often a typo for C:\x.
	AllowDriveRelative bool

	// AllowDevicePaths accepts a path that begins with \\.\, which names a
	// device rather than a file. Only its characters are checked.
	AllowDevicePaths bool
}

// ParseLinuxFilepath returns s as a Filepath that is valid on Linux, whatever
// OS the program runs on. It applies ParseLinuxEntryPath's rules and also
// refuses a path that cannot name a file: one that ends in a separator, or
// whose last segment is "." or "..".
//
// An error wraps ErrInvalidFilepath and the sentinel of the first rule s
// breaks. args may be nil.
func ParseLinuxFilepath(s string, args *LinuxPathArgs) (fp Filepath, err error) {
	return parsePath[Filepath](s, args.rules(), ErrInvalidFilepath)
}

// ParseLinuxDirPath returns s as a DirPath that is valid on Linux, whatever OS
// the program runs on. It applies ParseLinuxEntryPath's rules.
//
// An error wraps ErrInvalidDirPath and the sentinel of the first rule s
// breaks. args may be nil.
func ParseLinuxDirPath(s string, args *LinuxPathArgs) (dp DirPath, err error) {
	return parsePath[DirPath](s, args.rules(), ErrInvalidDirPath)
}

// ParseLinuxEntryPath returns s as an EntryPath that is valid on Linux,
// whatever OS the program runs on. s may be absolute or relative and is
// returned unchanged. It must not be empty, and each of its segments must pass
// ParseLinuxPathSegment, except that "." and ".." are allowed. So are repeated
// and trailing separators. "~" and "~/x" are refused, because nothing here
// expands them, unless args allows them.
//
// The length of the whole path is not checked: the limit depends on how a
// program opens the path.
//
// An error wraps ErrInvalidEntryPath and the sentinel of the first rule s
// breaks. args may be nil.
func ParseLinuxEntryPath(s string, args *LinuxPathArgs) (ep EntryPath, err error) {
	return parsePath[EntryPath](s, args.rules(), ErrInvalidEntryPath)
}

// ParseDarwinFilepath returns s as a Filepath that is valid on macOS, whatever
// OS the program runs on. It applies ParseDarwinEntryPath's rules and also
// refuses a path that cannot name a file: one that ends in a separator, or
// whose last segment is "." or "..".
//
// An error wraps ErrInvalidFilepath and the sentinel of the first rule s
// breaks. args may be nil.
func ParseDarwinFilepath(s string, args *DarwinPathArgs) (fp Filepath, err error) {
	return parsePath[Filepath](s, args.rules(), ErrInvalidFilepath)
}

// ParseDarwinDirPath returns s as a DirPath that is valid on macOS, whatever
// OS the program runs on. It applies ParseDarwinEntryPath's rules.
//
// An error wraps ErrInvalidDirPath and the sentinel of the first rule s
// breaks. args may be nil.
func ParseDarwinDirPath(s string, args *DarwinPathArgs) (dp DirPath, err error) {
	return parsePath[DirPath](s, args.rules(), ErrInvalidDirPath)
}

// ParseDarwinEntryPath returns s as an EntryPath that is valid on macOS,
// whatever OS the program runs on. Its rules are ParseLinuxEntryPath's, except
// that each segment must pass ParseDarwinPathSegment.
//
// An error wraps ErrInvalidEntryPath and the sentinel of the first rule s
// breaks. args may be nil.
func ParseDarwinEntryPath(s string, args *DarwinPathArgs) (ep EntryPath, err error) {
	return parsePath[EntryPath](s, args.rules(), ErrInvalidEntryPath)
}

// ParseWindowsFilepath returns s as a Filepath that is valid on Windows,
// whatever OS the program runs on. It applies ParseWindowsEntryPath's rules
// and also refuses a path that cannot name a file: one that ends in a
// separator, whose last segment is "." or "..", or that is only a volume.
//
// An error wraps ErrInvalidFilepath and the sentinel of the first rule s
// breaks. args may be nil.
func ParseWindowsFilepath(s string, args *WindowsPathArgs) (fp Filepath, err error) {
	return parsePath[Filepath](s, args.rules(), ErrInvalidFilepath)
}

// ParseWindowsDirPath returns s as a DirPath that is valid on Windows,
// whatever OS the program runs on. It applies ParseWindowsEntryPath's rules.
//
// An error wraps ErrInvalidDirPath and the sentinel of the first rule s
// breaks. args may be nil.
func ParseWindowsDirPath(s string, args *WindowsPathArgs) (dp DirPath, err error) {
	return parsePath[DirPath](s, args.rules(), ErrInvalidDirPath)
}

// ParseWindowsEntryPath returns s as an EntryPath that is valid on Windows,
// whatever OS the program runs on. s is returned unchanged. It must be one of:
//
//   - a relative path, such as a\b
//   - a path from the root of the current drive, such as \a\b
//   - a path on a drive, such as C:\a\b
//   - a UNC path, such as \\server\share\a\b, with both a server and a share
//   - a \\?\ path that goes on with C:\, UNC\server\share or Volume{GUID}\
//   - when args allows it, a path relative to a drive's current directory,
//     such as C:a\b
//   - when args allows it, a \\.\ device path
//
// Except in \\?\ and \\.\ paths, "/" and "\" both separate segments, and each
// segment must pass ParseWindowsPathSegment, except that "." and ".." are
// allowed. So are repeated and trailing separators.
//
// Windows takes a \\?\ path literally. So only "\" separates its segments, and
// "." and ".." and empty segments are refused, but a trailing space, a
// trailing period and a device name such as NUL are accepted.
//
// "~" and "~\x" are refused, because nothing here expands them, unless args
// allows them. The length of the whole path is not checked: the limit depends
// on how a program opens the path.
//
// An error wraps ErrInvalidEntryPath and the sentinel of the first rule s
// breaks. args may be nil.
func ParseWindowsEntryPath(s string, args *WindowsPathArgs) (ep EntryPath, err error) {
	return parsePath[EntryPath](s, args.rules(), ErrInvalidEntryPath)
}

// ParseHostFilepath returns s as a Filepath that is valid on the OS the
// program runs on. It applies ParseHostEntryPath's rules, and also refuses a
// path that cannot name a file: one that ends in a separator, whose last
// segment is "." or "..", or that is only "~" or a Windows volume.
//
// An error wraps ErrInvalidFilepath and the sentinel of the first rule s
// breaks. args may be nil.
func ParseHostFilepath(s string, args *HostPathArgs) (fp Filepath, err error) {
	return parseHostPath[Filepath](s, args, ErrInvalidFilepath)
}

// ParseHostDirPath returns s as a DirPath that is valid on the OS the program
// runs on. It applies ParseHostEntryPath's rules.
//
// An error wraps ErrInvalidDirPath and the sentinel of the first rule s
// breaks. args may be nil.
func ParseHostDirPath(s string, args *HostPathArgs) (dp DirPath, err error) {
	return parseHostPath[DirPath](s, args, ErrInvalidDirPath)
}

// ParseHostDirPaths calls ParseHostDirPath for each of dirs. It returns the
// paths that parse and an error combining those of the rest. args may be nil.
func ParseHostDirPaths(dirs []string, args *HostPathArgs) (dps []DirPath, err error) {
	var errs []error
	var dp DirPath

	dps = make([]DirPath, 0, len(dirs))
	for _, dir := range dirs {
		dp, err = ParseHostDirPath(dir, args)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		dps = append(dps, dp)
	}
	return dps, CombineErrs(errs)
}

// ParseHostEntryPath returns s as an EntryPath that is valid on the OS the
// program runs on. It applies ParseWindowsEntryPath's rules on Windows,
// ParseDarwinEntryPath's on macOS and iOS, and ParseLinuxEntryPath's on every
// other OS, with one difference: it expands "~", alone or before a separator,
// to the user's home directory. A path that needs no expansion is returned
// unchanged.
//
// Use it for paths this machine will use. For a path meant for another
// machine, call that OS's parser.
//
// An error wraps ErrInvalidEntryPath and the sentinel of the first rule s
// breaks. args may be nil.
func ParseHostEntryPath(s string, args *HostPathArgs) (ep EntryPath, err error) {
	return parseHostPath[EntryPath](s, args, ErrInvalidEntryPath)
}

// absOrRelPath is a path type whose values may be absolute or relative.
type absOrRelPath interface {
	Filepath | DirPath | EntryPath
}

// pathRules says how to check a path that may be absolute or relative.
type pathRules struct {
	target             targetOS
	build              WindowsBuild
	allowTilde         bool
	allowDriveRelative bool
	allowDevicePaths   bool

	// isFile refuses a path that cannot name a file.
	isFile bool
}

func (a *LinuxPathArgs) rules() (r pathRules) {
	r.target = linuxTarget
	if a != nil {
		r.allowTilde = a.AllowTilde
	}
	return r
}

func (a *DarwinPathArgs) rules() (r pathRules) {
	r.target = darwinTarget
	if a != nil {
		r.allowTilde = a.AllowTilde
	}
	return r
}

func (a *WindowsPathArgs) rules() (r pathRules) {
	r.target = windowsTarget
	if a != nil {
		r.build = a.Build
		r.allowTilde = a.AllowTilde
		r.allowDriveRelative = a.AllowDriveRelative
		r.allowDevicePaths = a.AllowDevicePaths
	}
	return r
}

func (a *HostPathArgs) rules() (r pathRules) {
	r.target = hostTarget()
	if a != nil {
		r.allowDriveRelative = a.AllowDriveRelative
		r.allowDevicePaths = a.AllowDevicePaths
	}
	return r
}

// isFilepath reports whether P is Filepath.
func isFilepath[P ~string]() bool {
	var p P
	_, ok := any(p).(Filepath)
	return ok
}

// parsePath returns s as a P when it passes rules, and otherwise an empty P
// with an error wrapping typeErr and the sentinel of the rule broken.
func parsePath[P absOrRelPath](s string, rules pathRules, typeErr error) (p P, err error) {
	rules.isFile = isFilepath[P]()
	kvs, rule := checkPath(s, rules)
	if rule != nil {
		err = newParseErr(typeErr, rule, s, kvs)
		goto end
	}
	p = P(s)
end:
	return p, err
}

// parseHostPath is parsePath with the running OS's rules, after which it
// expands a leading "~".
func parseHostPath[P absOrRelPath](s string, args *HostPathArgs, typeErr error) (p P, err error) {
	var kvs []ErrKV
	var rule error
	var ep EntryPath

	rules := args.rules()
	if !hasTilde(s, rules.target) {
		p, err = parsePath[P](s, rules, typeErr)
		goto end
	}
	kvs, rule = checkTildePath(s, isFilepath[P]())
	if rule != nil {
		err = newParseErr(typeErr, rule, s, kvs)
		goto end
	}
	ep, err = EntryPath(s).Expand()
	if err != nil {
		err = NewErr(typeErr, StringKV("input", s), err)
		goto end
	}
	p = P(ep)
end:
	return p, err
}

// hasTilde reports whether s is "~", or begins with "~" and a separator.
func hasTilde(s string, target targetOS) bool {
	return s == "~" || (len(s) > 1 && s[0] == '~' && target.isSeparator(s[1]))
}

// checkTildePath checks what follows the "~" in s, which must satisfy
// hasTilde for the running OS, by that OS's rules.
func checkTildePath(s string, isFile bool) (kvs []ErrKV, rule error) {
	if s == "~" {
		if isFile {
			rule = ErrIsADirectory
		}
		goto end
	}
	// "~" stands for a directory here, as "." does.
	kvs, rule = checkPath("."+s[1:], pathRules{target: hostTarget(), isFile: isFile})
end:
	return kvs, rule
}

// checkPath returns the sentinel of the first rule s breaks, with metadata
// about it, or a nil rule when s passes them all.
func checkPath(s string, rules pathRules) (kvs []ErrKV, rule error) {
	switch {
	case s == "":
		rule = ErrEmpty
	case !rules.allowTilde && hasTilde(s, rules.target):
		rule = ErrTildePath
	case rules.target == windowsTarget:
		kvs, rule = checkWindowsPath(s, rules)
	default:
		kvs, rule = checkPathAfterVolume(s, rules)
	}
	return kvs, rule
}

// checkPathAfterVolume checks what follows a path's volume, or the whole path
// when it has none. Empty segments are allowed.
func checkPathAfterVolume(rest string, rules pathRules) (kvs []ErrKV, rule error) {
	segRules := segmentRules{target: rules.target, allowDots: true, build: rules.build}
	last := ""
	for seg := range splitPath(rest, rules.target) {
		if seg == "" {
			continue
		}
		last = seg
		kvs, rule = checkPathSegment(seg, segRules)
		if rule != nil {
			kvs = append([]ErrKV{StringKV("segment", seg)}, kvs...)
			goto end
		}
	}
	if !rules.isFile {
		goto end
	}
	rule = checkNamesFile(rest, last, rules.target)
end:
	return kvs, rule
}

// checkNamesFile applies Filepath's own rules to what follows a path's volume,
// whose last non-empty segment is last.
func checkNamesFile(rest, last string, target targetOS) (rule error) {
	switch {
	case rest == "":
		rule = ErrIsADirectory
	case target.isSeparator(rest[len(rest)-1]):
		rule = ErrTrailingSeparator
	case last == "." || last == "..":
		rule = ErrDotSegment
	}
	return rule
}

// splitPath returns an iterator over the segments of s between target's
// separators, including the empty ones.
func splitPath(s string, target targetOS) func(yield func(string) bool) {
	return func(yield func(string) bool) {
		start := 0
		for i := range len(s) {
			if !target.isSeparator(s[i]) {
				continue
			}
			if !yield(s[start:i]) {
				return
			}
			start = i + 1
		}
		yield(s[start:])
	}
}

const (
	windowsLiteralPrefix = `\\?\`
	windowsUNCPrefix     = `UNC\`
	windowsVolumePrefix  = `Volume{`
)

// checkWindowsPath checks s, which must not be empty, by the form its
// beginning gives it. It parses the volume itself because path/filepath does
// so only when the program runs on Windows.
func checkWindowsPath(s string, rules pathRules) (kvs []ErrKV, rule error) {
	switch {
	case strings.HasPrefix(s, windowsLiteralPrefix):
		kvs, rule = checkWindowsLiteralPath(s[len(windowsLiteralPrefix):], rules)
	case isWindowsDevicePath(s):
		kvs, rule = checkWindowsDevicePath(s, rules)
	case len(s) > 1 && windowsTarget.isSeparator(s[0]) && windowsTarget.isSeparator(s[1]):
		kvs, rule = checkUNCPath(s[2:], rules)
	case !hasDrive(s):
		kvs, rule = checkPathAfterVolume(s, rules)
	case !rules.allowDriveRelative && !hasDriveRoot(s):
		rule = ErrDriveRelativePath
	default:
		kvs, rule = checkPathAfterVolume(s[2:], rules)
	}
	return kvs, rule
}

// hasDrive reports whether s begins with a drive, such as C:.
func hasDrive(s string) bool {
	if len(s) < 2 || s[1] != ':' {
		return false
	}
	c := asciiUpper(rune(s[0]))
	return 'A' <= c && c <= 'Z'
}

// hasDriveRoot reports whether s begins with a drive and a separator.
func hasDriveRoot(s string) bool {
	return hasDrive(s) && len(s) > 2 && windowsTarget.isSeparator(s[2])
}

// isWindowsDevicePath reports whether s is \\. or begins with \\.\, with
// either separator.
func isWindowsDevicePath(s string) bool {
	if len(s) < 3 || s[2] != '.' {
		return false
	}
	if !windowsTarget.isSeparator(s[0]) || !windowsTarget.isSeparator(s[1]) {
		return false
	}
	return len(s) == 3 || windowsTarget.isSeparator(s[3])
}

// checkWindowsDevicePath checks a path isWindowsDevicePath accepts. What a
// device allows in its name is its own affair, so only control characters are
// refused.
func checkWindowsDevicePath(s string, rules pathRules) (kvs []ErrKV, rule error) {
	var i int

	if !rules.allowDevicePaths {
		rule = ErrDevicePath
		goto end
	}
	if len(s) < 5 {
		rule = ErrInvalidVolume
		goto end
	}
	i = strings.IndexFunc(s, func(r rune) bool { return r < 0x20 })
	if i >= 0 {
		rule = ErrControlCharacter
		kvs = []ErrKV{IntKV("position", i)}
		goto end
	}
	if rules.isFile && windowsTarget.isSeparator(s[len(s)-1]) {
		rule = ErrTrailingSeparator
	}
end:
	return kvs, rule
}

// checkUNCPath checks what follows the two separators that begin a UNC path.
func checkUNCPath(s string, rules pathRules) (kvs []ErrKV, rule error) {
	server, share, rest := cutUNCNames(s)
	kvs, rule = checkUNCNames(server, share, func(name string) ([]ErrKV, error) {
		return checkPathSegment(name, segmentRules{target: windowsTarget, build: rules.build})
	})
	if rule != nil {
		goto end
	}
	kvs, rule = checkPathAfterVolume(rest, rules)
end:
	return kvs, rule
}

// checkUNCNames checks that a UNC path has both a server and a share, and that
// each passes check.
func checkUNCNames(server, share string, check func(string) ([]ErrKV, error)) (kvs []ErrKV, rule error) {
	if server == "" || share == "" {
		rule = ErrIncompleteUNCPath
		goto end
	}
	kvs, rule = check(server)
	if rule != nil {
		goto end
	}
	kvs, rule = check(share)
end:
	return kvs, rule
}

// cutUNCNames splits what follows the start of a UNC path into the server, the
// share and the rest, which begins with a separator unless it is empty.
func cutUNCNames(s string) (server, share, rest string) {
	server, rest = cutSegment(s)
	if rest != "" {
		share, rest = cutSegment(rest[1:])
	}
	return server, share, rest
}

// cutSegment returns the part of s before its first Windows separator, and the
// rest, which begins with that separator or is empty when s has none.
func cutSegment(s string) (seg, rest string) {
	i := strings.IndexAny(s, `/\`)
	if i < 0 {
		i = len(s)
	}
	return s[:i], s[i:]
}

// checkWindowsLiteralPath checks what follows \\?\, which Windows takes
// literally.
func checkWindowsLiteralPath(s string, rules pathRules) (kvs []ErrKV, rule error) {
	var server, share, rest string

	switch {
	case strings.Contains(s, "/"):
		rule = ErrContainsSlash
	case hasDriveRoot(s):
		rest = s[len("C:"):]
	case len(s) >= len(windowsUNCPrefix) && strings.EqualFold(s[:len(windowsUNCPrefix)], windowsUNCPrefix):
		server, share, rest = cutUNCNames(s[len(windowsUNCPrefix):])
		kvs, rule = checkUNCNames(server, share, checkWindowsLiteralName)
	case hasVolumeGUID(s):
		rest = s[windowsVolumeLen:]
	default:
		rule = ErrInvalidVolume
	}
	if rule != nil {
		goto end
	}
	kvs, rule = checkWindowsLiteralSegments(rest, rules.isFile)
end:
	return kvs, rule
}

// windowsVolumeLen is the length of Volume{GUID}.
const windowsVolumeLen = len("Volume{01234567-89ab-cdef-0123-456789abcdef}")

// hasVolumeGUID reports whether s begins with Volume{GUID} and a backslash.
func hasVolumeGUID(s string) (ok bool) {
	var guid string

	if len(s) <= windowsVolumeLen || s[windowsVolumeLen] != '\\' || s[windowsVolumeLen-1] != '}' {
		goto end
	}
	if !strings.EqualFold(s[:len(windowsVolumePrefix)], windowsVolumePrefix) {
		goto end
	}
	guid = s[len(windowsVolumePrefix) : windowsVolumeLen-1]
	for i := range len(guid) {
		switch i {
		case 8, 13, 18, 23:
			ok = guid[i] == '-'
		default:
			ok = isHexDigit(guid[i])
		}
		if !ok {
			goto end
		}
	}
end:
	return ok
}

// isHexDigit reports whether c is an ASCII hex digit.
func isHexDigit(c byte) bool {
	return '0' <= c && c <= '9' || 'a' <= c && c <= 'f' || 'A' <= c && c <= 'F'
}

// checkWindowsLiteralSegments checks what follows the volume of a \\?\ path,
// which begins with a backslash or is empty.
func checkWindowsLiteralSegments(rest string, isFile bool) (kvs []ErrKV, rule error) {
	var segs []string

	switch {
	case rest == "":
		if isFile {
			rule = ErrIsADirectory
		}
		goto end
	case isFile && rest[len(rest)-1] == '\\':
		rule = ErrTrailingSeparator
		goto end
	case rest == `\`:
		goto end
	}
	segs = strings.Split(strings.TrimSuffix(rest[1:], `\`), `\`)
	for _, seg := range segs {
		kvs, rule = checkWindowsLiteralName(seg)
		if rule != nil {
			kvs = append([]ErrKV{StringKV("segment", seg)}, kvs...)
			goto end
		}
	}
end:
	return kvs, rule
}

// checkWindowsLiteralName checks one name in a \\?\ path.
func checkWindowsLiteralName(seg string) (kvs []ErrKV, rule error) {
	switch seg {
	case "":
		rule = ErrEmptySegment
	case ".", "..":
		rule = ErrDotSegment
	default:
		kvs, rule = checkWindowsLiteralSegment(seg)
	}
	return kvs, rule
}
