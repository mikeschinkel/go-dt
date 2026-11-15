package dt

import (
	"cmp"
	"strconv"
	"strings"
)

// Version is a software version as real tools print it: an optional "v", a
// number, more dot-separated numbers, then any suffix. "1.2.3", "v1.2",
// "1.8.5.6", "2.45.1.windows.1", "2.50.1 (Apple Git-155)" and "1.0rc1" are
// all Versions.
//
// Version is looser than SemVer because most tools' versions are not SemVer:
// git prints "2.50.1 (Apple Git-155)", Git for Windows "2.45.1.windows.1",
// and git 1.x used four numbers. Version is stricter than VersionLabel in one
// way that matters: it must start with a number (after the optional "v").
// Without a leading number there is nothing to compare, so text such as
// "latest" or "r1234" is a VersionLabel instead. Letting any letter stand in
// for the "v" would make "r5" equal "v5" without warning.
//
// The second and third dot-separated parts, when present, must each be a
// number or start with a known pre-release word (see Compare), so "1.x.7"
// and "1.2.x" fail to parse rather than parsing as "1" and "1.2" while
// silently dropping the "7" or reading "x" as a suffix. From the fourth part
// on anything goes, which "2.45.1.windows.1" needs. "1.x" and "1.2.x" are
// ranges, not versions; range syntax belongs to the caller that matches
// versions against constraints.
//
// The text is kept as given, so a Version prints back exactly as it was
// parsed. A SemVer converts to a valid Version, and a Version to a valid
// VersionLabel, with a plain type conversion.
type Version string

// ParseVersionArgs holds the options for ParseVersion. It has none yet; it
// exists so that adding one never changes ParseVersion's signature. A nil
// *ParseVersionArgs means the defaults.
type ParseVersionArgs struct{}

// ParseVersion returns s as a Version; see Version for what it accepts and
// why. It fails with ErrInvalidVersion joined with the fault's sentinel and
// the input:
//   - ErrEmpty, ErrInvalidUTF8, ErrControlCharacter or
//     ErrSurroundingWhitespace for text no version type accepts;
//   - ErrInvalidMajorVersion when s has no leading number;
//   - ErrInvalidMinorVersion or ErrInvalidPatchVersion when the second or
//     third part is neither a number nor starts with a known pre-release
//     word.
//
// A number too large for an int fails with its position's sentinel, or for
// the fourth part on with ErrInvalidVersion alone, joined with strconv's
// *NumError, which wraps strconv.ErrRange. args may be nil.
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

// Major returns v's first number, or 0 when v is not valid.
func (v Version) Major() int {
	return v.number(0)
}

// Minor returns v's second number, or 0 when v has none or is not valid.
// Numbers tells an absent 0 from a present one.
func (v Version) Minor() int {
	return v.number(1)
}

// Patch returns v's third number, or 0 when v has none or is not valid.
// Numbers tells an absent 0 from a present one.
func (v Version) Patch() int {
	return v.number(2)
}

// Numbers returns every leading number of v in order: [1 8 5 6] for
// "1.8.5.6", [2 45 1] for "2.45.1.windows.1". Its length shows which parts
// are present. It returns nil when v is not valid.
func (v Version) Numbers() []int {
	vp, _ := parseVersion(string(v))
	return vp.numbers
}

// Suffix returns the text after v's numbers: "-rc1" for "1.0-rc1",
// " (Apple Git-155)" for "2.50.1 (Apple Git-155)", "" for "1.2.3". It
// returns "" when v is not valid.
func (v Version) Suffix() string {
	vp, _ := parseVersion(string(v))
	return vp.suffix
}

// Compare returns -1, 0 or +1 as v sorts before, equal to or after other.
//
// Numbers compare one at a time, a missing part counting as 0, so "1.2"
// equals "1.2.0". When the numbers are equal the suffixes decide, in this
// order:
//
//	dev < alpha, a < beta, b < pre, preview < rc, c < unknown "-" word < none
//
// The known words, matched without regard to case, may follow the numbers
// directly ("1.0rc1") or after a "-" or "." ("1.0-rc1", "1.0.rc1"). A number
// after the word, with or without a "." between, compares as a number, so
// "rc2" sorts below "rc10"; SemVer 2.0.0 section 11 alone would compare
// "rc10" below "rc2" as text. The words and their order come from PEP 440,
// Python's version scheme, the most widely used ordering of loosely
// written pre-releases, with one difference: PEP 440 reads "pre" and
// "preview" as other spellings of "rc", and Version sorts them just below
// "rc".
//
// A suffix that starts with "-" and a word not listed above, such as
// "-SNAPSHOT", is a pre-release too: it sorts above "rc", because a
// project's own pre-release word most often marks its last step before a
// release, and below no suffix, because "-" marks a pre-release in SemVer.
// Two such suffixes compare by SemVer 2.0.0 section 11. Any other suffix
// is ignored, so "2.50.1 (Apple Git-155)" equals "2.50.1": it names a build
// of a release, not an earlier version.
//
// An invalid Version compares as one with no numbers and no suffix, which
// equals "0". CompareFunc replaces the suffix rule.
func (v Version) Compare(other Version) int {
	return v.CompareFunc(other, compareVersionSuffixes)
}

// CompareFunc is like Compare, but when the numbers are equal it returns fn
// called with the two suffixes (see Suffix), for callers whose versions
// follow a suffix scheme Compare does not know.
func (v Version) CompareFunc(other Version, fn func(a, b string) int) (c int) {
	var a, b versionParts
	var n int

	a, _ = parseVersion(string(v))
	b, _ = parseVersion(string(other))
	n = max(len(a.numbers), len(b.numbers))
	for i := range n {
		c = cmp.Compare(numberAt(a.numbers, i), numberAt(b.numbers, i))
		if c != 0 {
			goto end
		}
	}
	c = fn(a.suffix, b.suffix)
end:
	return c
}

// ToSemVer returns v as a SemVer, with ParseSemVer's error when v is not
// one, so the caller learns which SemVer rule v breaks.
func (v Version) ToSemVer() (SemVer, error) {
	return ParseSemVer(string(v), nil)
}

// number returns v's number at index i, or 0 when v has none there or is not
// valid.
func (v Version) number(i int) int {
	vp, _ := parseVersion(string(v))
	return numberAt(vp.numbers, i)
}

// versionParts holds a parsed Version: its leading numbers and the text
// after them.
type versionParts struct {
	numbers []int
	suffix  string
}

// parseVersion splits s into its numbers and suffix, or returns
// ParseVersion's error and zero parts.
func parseVersion(s string) (vp versionParts, err error) {
	var fault error
	var digits, rest string
	var n, part int
	var numErr error

	fault = versionTextFault(s)
	if fault != nil {
		goto end
	}
	rest = strings.TrimPrefix(s, "v")
	digits = leadingDigits(rest)
	if digits == "" {
		fault = ErrInvalidMajorVersion
		goto end
	}
	n, numErr = strconv.Atoi(digits)
	if numErr != nil {
		fault = ErrInvalidMajorVersion
		goto end
	}
	vp.numbers = []int{n}
	rest = rest[len(digits):]
	for part = 2; strings.HasPrefix(rest, "."); part++ {
		digits = leadingDigits(rest[1:])
		if digits == "" {
			if part <= 3 && !startsWithPreReleaseWord(rest[1:]) {
				fault = versionPartSentinel(part)
			}
			break
		}
		n, numErr = strconv.Atoi(digits)
		if numErr != nil {
			fault = versionPartSentinel(part)
			goto end
		}
		vp.numbers = append(vp.numbers, n)
		rest = rest[1+len(digits):]
	}
	vp.suffix = rest
end:
	switch {
	case numErr != nil && fault != nil:
		err = NewErr(ErrInvalidVersion, fault, "input", s, numErr)
	case numErr != nil:
		err = NewErr(ErrInvalidVersion, "input", s, "part", part, numErr)
	case fault != nil:
		err = NewErr(ErrInvalidVersion, fault, "input", s)
	}
	if err != nil {
		vp = versionParts{}
	}
	return vp, err
}

// versionPartSentinel returns the sentinel for the 1-based dot-separated
// part of a version: major, minor or patch, or nil from the fourth part on.
func versionPartSentinel(part int) (sentinel error) {
	switch part {
	case 1:
		sentinel = ErrInvalidMajorVersion
	case 2:
		sentinel = ErrInvalidMinorVersion
	case 3:
		sentinel = ErrInvalidPatchVersion
	}
	return sentinel
}

// numberAt returns numbers[i], or 0 when numbers has no index i.
func numberAt(numbers []int, i int) (n int) {
	if i < len(numbers) {
		n = numbers[i]
	}
	return n
}

// Ranks of a Version suffix, lowest first; see Version.Compare.
const (
	devRank = iota
	alphaRank
	betaRank
	previewRank
	rcRank
	unknownPreReleaseRank
	releaseRank
)

// preReleaseRanks maps each known pre-release word, in lowercase, to its
// rank; see Version.Compare.
var preReleaseRanks = map[string]int{
	"dev":     devRank,
	"alpha":   alphaRank,
	"a":       alphaRank,
	"beta":    betaRank,
	"b":       betaRank,
	"pre":     previewRank,
	"preview": previewRank,
	"rc":      rcRank,
	"c":       rcRank,
}

// startsWithPreReleaseWord reports whether s's leading run of letters is a
// known pre-release word, so "rc1" and "beta" do and "x" and "alpine" do not.
func startsWithPreReleaseWord(s string) bool {
	_, ok := preReleaseRanks[strings.ToLower(leadingLetters(s))]
	return ok
}

// versionSuffixKey is a Version suffix reduced to what Compare orders it by.
type versionSuffixKey struct {
	rank int
	// number is the digits after a known word, "" for none.
	number string
	// preRelease is the text after "-" for an unknown pre-release word.
	preRelease string
}

// parseVersionSuffix reduces suffix to its versionSuffixKey; see
// Version.Compare.
func parseVersionSuffix(suffix string) (key versionSuffixKey) {
	var text, word string
	var ok bool

	key.rank = releaseRank
	if suffix == "" {
		goto end
	}
	text = suffix
	if text[0] == '-' || text[0] == '.' {
		text = text[1:]
	}
	word = leadingLetters(text)
	key.rank, ok = preReleaseRanks[strings.ToLower(word)]
	if ok {
		text = strings.TrimPrefix(text[len(word):], ".")
		key.number = leadingDigits(text)
		goto end
	}
	key.rank = releaseRank
	if suffix[0] != '-' || word == "" {
		goto end
	}
	key.rank = unknownPreReleaseRank
	text = suffix[1:]
	if i := strings.IndexFunc(text, isSuffixPreReleaseEnd); i >= 0 {
		text = text[:i]
	}
	key.preRelease = text
end:
	return key
}

// isSuffixPreReleaseEnd reports whether r ends an unknown pre-release in a
// Version suffix: a "+" that starts build metadata, or whitespace.
func isSuffixPreReleaseEnd(r rune) bool {
	return r == '+' || r == ' ' || r == '\t'
}

// compareVersionSuffixes orders two Version suffixes; see Version.Compare.
func compareVersionSuffixes(a, b string) (c int) {
	ka := parseVersionSuffix(a)
	kb := parseVersionSuffix(b)

	c = cmp.Compare(ka.rank, kb.rank)
	if c != 0 {
		goto end
	}
	switch {
	case ka.rank == unknownPreReleaseRank:
		c = comparePreRelease(ka.preRelease, kb.preRelease)
	case ka.rank < unknownPreReleaseRank:
		c = compareDigits(ka.number, kb.number)
	}
end:
	return c
}

// compareDigits compares two runs of ASCII digits as numbers of any size,
// "" counting as 0.
func compareDigits(a, b string) (c int) {
	a = strings.TrimLeft(a, "0")
	b = strings.TrimLeft(b, "0")
	c = cmp.Compare(len(a), len(b))
	if c == 0 {
		c = strings.Compare(a, b)
	}
	return c
}

// leadingDigits returns s's leading run of ASCII digits.
func leadingDigits(s string) string {
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	return s[:i]
}

// leadingLetters returns s's leading run of ASCII letters.
func leadingLetters(s string) string {
	i := 0
	for i < len(s) && isASCIILetter(s[i]) {
		i++
	}
	return s[:i]
}

// isASCIILetter reports whether b is an ASCII letter.
func isASCIILetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}
