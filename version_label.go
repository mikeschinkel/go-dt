package dt

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// VersionLabel names a software version that need not start with a number,
// such as "latest", "stable", "go1.22" or the Subversion revision "r1234".
//
// VersionLabel is the wider of the two version types: every Version converts
// to a valid VersionLabel with a plain type conversion. A label has no order
// and no parts; it is text checked only against the rules every version
// type shares.
type VersionLabel string

// ParseVersionLabelArgs holds the options for ParseVersionLabel. It has none
// yet; it exists so that adding one never changes ParseVersionLabel's
// signature. A nil *ParseVersionLabelArgs means the defaults.
type ParseVersionLabelArgs struct{}

// ParseVersionLabel returns s as a VersionLabel: any non-empty, valid UTF-8
// text with no control characters and no leading or trailing whitespace. It
// fails with ErrInvalidVersionLabel joined with ErrEmpty, ErrInvalidUTF8,
// ErrControlCharacter or ErrSurroundingWhitespace. args may be nil.
func ParseVersionLabel(s string, args *ParseVersionLabelArgs) (label VersionLabel, err error) {
	fault := versionTextFault(s)
	if fault != nil {
		err = NewErr(ErrInvalidVersionLabel, fault, "input", s)
		goto end
	}
	label = VersionLabel(s)
end:
	return label, err
}

// Validate applies ParseVersionLabel's rules to l.
func (l VersionLabel) Validate() error {
	_, err := ParseVersionLabel(string(l), nil)
	return err
}

// Valid reports whether Validate returns nil.
func (l VersionLabel) Valid() bool {
	return l.Validate() == nil
}

// ErrKV returns l as error metadata under the key "version_label".
func (l VersionLabel) ErrKV() ErrKV {
	return kv{k: "version_label", v: l}
}

// versionTextFault returns the sentinel for the first rule s breaks among
// those every version type shares: non-empty, valid UTF-8, no control
// characters, no leading or trailing whitespace. It returns nil when s keeps
// them all.
func versionTextFault(s string) (fault error) {
	var first, last rune

	switch {
	case s == "":
		fault = ErrEmpty
	case !utf8.ValidString(s):
		fault = ErrInvalidUTF8
	case strings.IndexFunc(s, unicode.IsControl) >= 0:
		fault = ErrControlCharacter
	}
	if fault != nil {
		goto end
	}
	first, _ = utf8.DecodeRuneInString(s)
	last, _ = utf8.DecodeLastRuneInString(s)
	if unicode.IsSpace(first) || unicode.IsSpace(last) {
		fault = ErrSurroundingWhitespace
	}
end:
	return fault
}
