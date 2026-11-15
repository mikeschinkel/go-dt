package dt

import (
	"cmp"
	"strconv"
	"strings"
)

// SemVer is a version that follows Semantic Versioning 2.0.0
// (https://semver.org) exactly, with an optional leading "v":
// "1.2.3", "v1.0.0-rc.1", "2.0.0+build.5".
//
// SemVer keeps a leading "v" as given, and HasVPrefix reports it, because Go
// module tags are the SemVers most Go code handles, and they always carry
// the "v" ("v1.2.3"); stripping it would make a SemVer parsed from a tag
// print back as a different tag.
//
// SemVer is the strictest of the three version types: every SemVer converts
// to a valid Version, and every Version to a valid VersionLabel, with a plain
// type conversion. Version.ToSemVer goes the other way, and can fail.
type SemVer string

// ParseSemVerArgs holds the options for ParseSemVer. It has none yet; it
// exists so that adding one never changes ParseSemVer's signature. A nil
// *ParseSemVerArgs means the defaults.
type ParseSemVerArgs struct{}

// ParseSemVer returns s as a SemVer: SemVer 2.0.0 with an optional leading
// "v", kept as given. It fails with ErrInvalidSemVer joined with the fault's
// sentinel and the input:
//   - ErrEmpty for empty text;
//   - ErrInvalidMajorVersion, ErrInvalidMinorVersion or
//     ErrInvalidPatchVersion for a part that is missing, not a number, too
//     large for an int (joined with strconv's *NumError), or followed by
//     something other than ".", "-", "+" or the end, as appropriate;
//   - ErrLeadingZero, joined with the part's sentinel or
//     ErrInvalidPreRelease, for a number with a leading zero, which section
//     2 and 9 forbid;
//   - ErrInvalidPreRelease or ErrInvalidBuildMetadata for an empty
//     identifier or a character other than [0-9A-Za-z-].
//
// args may be nil.
func ParseSemVer(s string, args *ParseSemVerArgs) (sv SemVer, err error) {
	_, err = parseSemVer(s)
	if err != nil {
		goto end
	}
	sv = SemVer(s)
end:
	return sv, err
}

// Validate applies ParseSemVer's rules to sv.
func (sv SemVer) Validate() error {
	_, err := parseSemVer(string(sv))
	return err
}

// Valid reports whether Validate returns nil.
func (sv SemVer) Valid() bool {
	return sv.Validate() == nil
}

// ErrKV returns sv as error metadata under the key "semver".
func (sv SemVer) ErrKV() ErrKV {
	return kv{k: "semver", v: sv}
}

// Major returns sv's major version, or 0 when sv is not valid.
func (sv SemVer) Major() int {
	return numberAt(sv.Numbers(), 0)
}

// Minor returns sv's minor version, or 0 when sv is not valid.
func (sv SemVer) Minor() int {
	return numberAt(sv.Numbers(), 1)
}

// Patch returns sv's patch version, or 0 when sv is not valid.
func (sv SemVer) Patch() int {
	return numberAt(sv.Numbers(), 2)
}

// Numbers returns sv's major, minor and patch versions, always three for a
// valid sv, and nil when sv is not valid.
func (sv SemVer) Numbers() []int {
	p, _ := parseSemVer(string(sv))
	return p.numbers
}

// PreRelease returns sv's pre-release without its "-": "rc.1" for
// "1.0.0-rc.1+build.5". It returns "" when sv has none or is not valid.
func (sv SemVer) PreRelease() string {
	p, _ := parseSemVer(string(sv))
	return p.preRelease
}

// BuildMetadata returns sv's build metadata without its "+": "build.5" for
// "1.0.0-rc.1+build.5". It returns "" when sv has none or is not valid.
func (sv SemVer) BuildMetadata() string {
	p, _ := parseSemVer(string(sv))
	return p.build
}

// HasVPrefix reports whether sv begins with "v", as Go module tags do.
func (sv SemVer) HasVPrefix() bool {
	return strings.HasPrefix(string(sv), "v")
}

// Compare returns -1, 0 or +1 as sv sorts before, equal to or after other,
// by SemVer 2.0.0 section 11: major, minor and patch compare as numbers; a
// version with a pre-release sorts below the same version without one; and
// pre-releases compare identifier by identifier, numbers as numbers and
// below text, text in ASCII order, and a longer list above its own prefix.
//
// Compare ignores build metadata, and a leading "v", because section 11
// says build metadata does not figure in precedence: "1.0.0+a" and
// "1.0.0+b" are the same version. A caller that needs to order them anyway
// uses CompareFunc. An invalid SemVer compares as "0.0.0".
func (sv SemVer) Compare(other SemVer) (c int) {
	var a, b semVerParts

	a, _ = parseSemVer(string(sv))
	b, _ = parseSemVer(string(other))
	for i := range 3 {
		c = cmp.Compare(numberAt(a.numbers, i), numberAt(b.numbers, i))
		if c != 0 {
			goto end
		}
	}
	switch {
	case a.preRelease == b.preRelease:
		c = 0
	case a.preRelease == "":
		c = 1
	case b.preRelease == "":
		c = -1
	default:
		c = comparePreRelease(a.preRelease, b.preRelease)
	}
end:
	return c
}

// CompareFunc returns Compare's result when it is not 0, and otherwise
// fn(sv, other), so fn breaks the ties Compare leaves, such as two builds of
// one version that differ only in build metadata.
func (sv SemVer) CompareFunc(other SemVer, fn func(a, b SemVer) int) (c int) {
	c = sv.Compare(other)
	if c == 0 {
		c = fn(sv, other)
	}
	return c
}

// semVerParts holds a parsed SemVer.
type semVerParts struct {
	numbers    []int
	preRelease string
	build      string
}

// parseSemVer splits s into its parts, or returns ParseSemVer's error and
// zero parts.
func parseSemVer(s string) (p semVerParts, err error) {
	var faults []error
	var numErr error
	var rest, digits string
	var n int
	var hasBuild bool

	if s == "" {
		faults = []error{ErrEmpty}
		goto end
	}
	rest = strings.TrimPrefix(s, "v")
	for part := 1; part <= 3; part++ {
		sentinel := versionPartSentinel(part)
		if part > 1 {
			if !strings.HasPrefix(rest, ".") {
				faults = []error{sentinel}
				goto end
			}
			rest = rest[1:]
		}
		digits = leadingDigits(rest)
		switch {
		case digits == "":
			faults = []error{sentinel}
		case len(digits) > 1 && digits[0] == '0':
			faults = []error{sentinel, ErrLeadingZero}
		}
		if faults != nil {
			goto end
		}
		n, numErr = strconv.Atoi(digits)
		if numErr != nil {
			faults = []error{sentinel}
			goto end
		}
		p.numbers = append(p.numbers, n)
		rest = rest[len(digits):]
	}
	rest, p.build, hasBuild = strings.Cut(rest, "+")
	switch {
	case rest == "":
	case rest[0] == '-':
		p.preRelease = rest[1:]
		faults = semVerIdentifiersFaults(p.preRelease, ErrInvalidPreRelease)
	default:
		faults = []error{ErrInvalidPatchVersion}
	}
	if faults == nil && hasBuild {
		faults = semVerIdentifiersFaults(p.build, ErrInvalidBuildMetadata)
	}
end:
	if faults != nil {
		parts := []any{ErrInvalidSemVer}
		for _, f := range faults {
			parts = append(parts, f)
		}
		parts = append(parts, "input", s)
		if numErr != nil {
			parts = append(parts, numErr)
		}
		err = NewErr(parts...)
		p = semVerParts{}
	}
	return p, err
}

// semVerIdentifiersFaults returns nil when s is a dot-separated list of
// SemVer 2.0.0 identifiers: non-empty, of [0-9A-Za-z-]. Otherwise it returns
// sentinel, plus ErrLeadingZero when sentinel is ErrInvalidPreRelease and a
// numeric identifier has a leading zero, which section 9 forbids for
// pre-releases but section 10 allows in build metadata.
func semVerIdentifiersFaults(s string, sentinel error) (faults []error) {
	for id := range strings.SplitSeq(s, ".") {
		switch {
		case id == "", strings.IndexFunc(id, isNotSemVerIdentifierRune) >= 0:
			faults = []error{sentinel}
		case sentinel == ErrInvalidPreRelease && len(id) > 1 && id[0] == '0' && isAllDigits(id):
			faults = []error{sentinel, ErrLeadingZero}
		}
		if faults != nil {
			break
		}
	}
	return faults
}

// isNotSemVerIdentifierRune reports whether r falls outside [0-9A-Za-z-].
func isNotSemVerIdentifierRune(r rune) bool {
	return r > 0x7f || (r != '-' && !isASCIILetter(byte(r)) && (r < '0' || r > '9'))
}

// comparePreRelease orders two SemVer pre-releases, given without their
// "-", by SemVer 2.0.0 section 11.4: identifier by identifier, numeric
// identifiers as numbers and below alphanumeric ones, alphanumeric ones in
// ASCII order, and a longer list above a prefix of it.
func comparePreRelease(a, b string) (c int) {
	as := strings.Split(a, ".")
	bs := strings.Split(b, ".")

	for i := range min(len(as), len(bs)) {
		aNum, bNum := isAllDigits(as[i]), isAllDigits(bs[i])
		switch {
		case aNum && bNum:
			c = compareDigits(as[i], bs[i])
		case aNum:
			c = -1
		case bNum:
			c = 1
		default:
			c = strings.Compare(as[i], bs[i])
		}
		if c != 0 {
			goto end
		}
	}
	c = cmp.Compare(len(as), len(bs))
end:
	return c
}
