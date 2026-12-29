package dt

// LinuxFilenameArgs holds ParseLinuxFilename's options; nil means the defaults.
// It has none today.
type LinuxFilenameArgs struct{}

// DarwinFilenameArgs holds ParseDarwinFilename's options; nil means the
// defaults. It has none today.
type DarwinFilenameArgs struct{}

// WindowsFilenameArgs holds ParseWindowsFilename's options; nil means the
// defaults.
type WindowsFilenameArgs struct {
	// Build is the version of Windows the name is for. Zero means the running
	// Windows or, on any other OS, the rules of versions before Windows 11,
	// which refuse more.
	Build WindowsBuild
}

// HostFilenameArgs holds ParseHostFilename's options; nil means the defaults.
// It has none today.
type HostFilenameArgs struct{}

// ParseLinuxFilename returns s as a Filename that is valid on Linux, whatever
// OS the program runs on. It applies ParseLinuxPathSegment's rules and always
// refuses "." and "..", which name directories.
//
// An error wraps ErrInvalidFilename and the sentinel of the first rule s
// breaks. args may be nil.
func ParseLinuxFilename(s string, _ *LinuxFilenameArgs) (fn Filename, err error) {
	return parsePathSegment[Filename](s, segmentRules{target: linuxTarget}, ErrInvalidFilename)
}

// ParseDarwinFilename returns s as a Filename that is valid on macOS, whatever
// OS the program runs on. It applies ParseDarwinPathSegment's rules and always
// refuses "." and "..", which name directories.
//
// An error wraps ErrInvalidFilename and the sentinel of the first rule s
// breaks. args may be nil.
func ParseDarwinFilename(s string, _ *DarwinFilenameArgs) (fn Filename, err error) {
	return parsePathSegment[Filename](s, segmentRules{target: darwinTarget}, ErrInvalidFilename)
}

// ParseWindowsFilename returns s as a Filename that is valid on Windows,
// whatever OS the program runs on. It applies ParseWindowsPathSegment's rules
// and always refuses "." and "..", which name directories.
//
// An error wraps ErrInvalidFilename and the sentinel of the first rule s
// breaks. args may be nil.
func ParseWindowsFilename(s string, args *WindowsFilenameArgs) (fn Filename, err error) {
	rules := segmentRules{target: windowsTarget}
	if args != nil {
		rules.build = args.Build
	}
	return parsePathSegment[Filename](s, rules, ErrInvalidFilename)
}

// ParseHostFilename returns s as a Filename that is valid on the OS the
// program runs on. It applies ParseWindowsFilename's rules on Windows,
// ParseDarwinFilename's on macOS and iOS, and ParseLinuxFilename's on every
// other OS.
//
// Use it for names this machine will use. For a name meant for another
// machine, call that OS's parser.
//
// An error wraps ErrInvalidFilename and the sentinel of the first rule s
// breaks. args may be nil.
func ParseHostFilename(s string, _ *HostFilenameArgs) (fn Filename, err error) {
	return parsePathSegment[Filename](s, segmentRules{target: hostTarget()}, ErrInvalidFilename)
}
