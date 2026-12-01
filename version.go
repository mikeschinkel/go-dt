package dt

import (
	"strconv"
	"strings"
)

// Version is a software version, checked only against rules every version
// scheme satisfies: an optional "v", then a number, then anything. "1.2.3",
// "v1.0.0-rc.1+build.5", "1!2.0" (PEP 440), "1:2.30-1" (Debian),
// "2.50.1 (Apple Git-155)" (git), "1.1.1w" (OpenSSL), "17.0.2+8" (Java) and
// "2024.10" (calendar versioning) are all Versions.
//
// Version knows nothing of any one scheme's rules, and so has no order:
// schemes disagree on whether "2.1" equals "2.1.0" and where a pre-release
// sorts. Text without a leading number, such as "latest" or "r1234", is a
// VersionLabel instead.
//
// Version reads its text in three positions, which its methods return:
//   - the epoch: a number followed by ":" (Debian, RPM, pacman) or "!"
//     (PEP 440), which those schemes put first to outrank every other part;
//   - the release numbers: the dot-separated numbers after the "v" and the
//     epoch, stopping at the first part that is not a number;
//   - the suffix: everything after the release numbers, unchecked.
//
// These are positions in the text, not meanings: Major returns the first
// release number, whether or not a product calls it its major version.
//
// The text is kept as given, so a Version prints back exactly as it was
// parsed. A Version converts to a valid VersionLabel with a plain type
// conversion.
type Version string

// ParseVersionArgs holds the options for ParseVersion. It has none yet; it
// exists so that adding one never changes ParseVersion's signature. A nil
// *ParseVersionArgs means the defaults.
type ParseVersionArgs struct{}

// ParseVersion returns s as a Version; see Version for what it accepts. It
// fails with ErrInvalidVersion joined with the fault's sentinel and the
// input:
//   - ErrEmpty, ErrInvalidUTF8, ErrControlCharacter or
//     ErrSurroundingWhitespace for text no version type accepts;
//   - ErrMissingLeadingDigit when no ASCII digit follows the optional
//     lowercase "v", or none follows an epoch's ":" or "!";
//   - ErrNumberTooLarge, joined with strconv's *NumError, when the epoch or
//     a release number is above math.MaxInt32, on every platform;
//   - ErrVersionWildcard when the part right after the release numbers is
//     exactly "x", "X" or "*", as in "1.2.x": a wildcard makes the text a
//     range, not a version.
//
// args may be nil.
func ParseVersion(s string, args *ParseVersionArgs) (v Version, err error) {
	_, err = parseVersion(s)
	if err != nil {
		goto end
	}
	v = Version(s)
end:
	return v, err
}

// Validate applies ParseVersion's rules to v.
func (v Version) Validate() error {
	_, err := parseVersion(string(v))
	return err
}

// Valid reports whether Validate returns nil.
func (v Version) Valid() bool {
	return v.Validate() == nil
}

// ErrKV returns v as error metadata under the key "version".
func (v Version) ErrKV() ErrKV {
	return kv{k: "version", v: v}
}

// Epoch returns v's epoch: 1 for "1:2.30-1" and "1!2.0", and 0 when v has
// none, which is what Debian and PEP 440 define a missing epoch to be.
//
// Epoch, like every method that reads a part of v, expects v to be valid,
// as a Version from ParseVersion is, and returns the zero value when it is
// not.
func (v Version) Epoch() int {
	vp, _ := parseVersion(string(v))
	return vp.epoch
}

// Major returns v's first release number: 2 for "2.50.1" and for
// "1:2.30-1". It is a position, not SemVer's promise of compatibility.
func (v Version) Major() int {
	return v.number(0)
}

// Minor returns v's second release number, or 0 when v has none. Numbers
// tells an absent 0 from a present one.
func (v Version) Minor() int {
	return v.number(1)
}

// Patch returns v's third release number, or 0 when v has none. Numbers
// tells an absent 0 from a present one.
func (v Version) Patch() int {
	return v.number(2)
}

// Numbers returns v's release numbers in order, never its epoch: [2 45 1]
// for "2.45.1.windows.1", [1 8 5 6] for "1.8.5.6", [2 30] for "1:2.30-1".
// Its length shows which positions are present. It returns nil when v is
// not valid.
func (v Version) Numbers() []int {
	vp, _ := parseVersion(string(v))
	return vp.numbers
}

// Suffix returns the text after v's release numbers exactly, separator
// included: "-1" for "1:2.30-1", " (Apple Git-155)" for
// "2.50.1 (Apple Git-155)", "w" for "1.1.1w", "" for "1.2.3".
func (v Version) Suffix() string {
	vp, _ := parseVersion(string(v))
	return vp.suffix
}

// number returns v's release number at index i, or 0 when v has none there
// or is not valid.
func (v Version) number(i int) (n int) {
	vp, _ := parseVersion(string(v))
	if i < len(vp.numbers) {
		n = vp.numbers[i]
	}
	return n
}

// versionParts holds a parsed Version.
type versionParts struct {
	epoch   int
	numbers []int
	suffix  string
}

// parseVersion splits s into its parts, or returns ParseVersion's error and
// zero parts.
func parseVersion(s string) (vp versionParts, err error) {
	var fault, numErr error
	var rest, digits string
	var n int

	fault = versionTextFault(s)
	if fault != nil {
		goto end
	}
	rest = strings.TrimPrefix(s, "v")
	digits = leadingDigits(rest)
	if digits == "" {
		fault = ErrMissingLeadingDigit
		goto end
	}
	rest = rest[len(digits):]
	if strings.HasPrefix(rest, ":") || strings.HasPrefix(rest, "!") {
		vp.epoch, numErr = versionNumber(digits)
		if numErr != nil {
			fault = ErrNumberTooLarge
			goto end
		}
		rest = rest[1:]
		digits = leadingDigits(rest)
		if digits == "" {
			fault = ErrMissingLeadingDigit
			goto end
		}
		rest = rest[len(digits):]
	}
	for {
		n, numErr = versionNumber(digits)
		if numErr != nil {
			fault = ErrNumberTooLarge
			goto end
		}
		vp.numbers = append(vp.numbers, n)
		if !strings.HasPrefix(rest, ".") {
			break
		}
		digits = leadingDigits(rest[1:])
		if digits == "" {
			break
		}
		rest = rest[1+len(digits):]
	}
	if isVersionWildcard(rest) {
		fault = ErrVersionWildcard
		goto end
	}
	vp.suffix = rest
end:
	switch {
	case numErr != nil:
		err = NewErr(ErrInvalidVersion, fault, "input", s, numErr)
	case fault != nil:
		err = NewErr(ErrInvalidVersion, fault, "input", s)
	}
	if err != nil {
		vp = versionParts{}
	}
	return vp, err
}

// versionNumber parses a run of ASCII digits as an epoch or release number,
// failing with strconv's *NumError above math.MaxInt32 so that every
// platform accepts the same text.
func versionNumber(digits string) (n int, err error) {
	var n64 int64

	n64, err = strconv.ParseInt(digits, 10, 32)
	if err != nil {
		goto end
	}
	n = int(n64)
end:
	return n, err
}

// isVersionWildcard reports whether rest, the text after a Version's release
// numbers, starts with a "." and a part that is exactly "x", "X" or "*":
// one that ends at a ".", "-", "+", a space or the end of the text. So
// ".x" and ".*-dev" are wildcards, and ".x86_64" and ".windows.1" are not.
func isVersionWildcard(rest string) (is bool) {
	var part string

	if !strings.HasPrefix(rest, ".") {
		goto end
	}
	part = rest[1:]
	if i := strings.IndexAny(part, ".-+ "); i >= 0 {
		part = part[:i]
	}
	is = part == "x" || part == "X" || part == "*"
end:
	return is
}

// leadingDigits returns s's leading run of ASCII digits.
func leadingDigits(s string) string {
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	return s[:i]
}
