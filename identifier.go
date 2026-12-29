package dt

import (
	"unicode"
	"unicode/utf8"
)

// Identifier is a short name for something, such as a variable, a column or a
// record. A value cannot say which characters its kind of name may hold, so
// there is a parser for each kind: ParseSimpleIdentifier for the names most
// languages allow, and ParseDashDotIdentifier for IDs such as plan-17 and
// v1.2.3.
type Identifier string

// SimpleIdentifierArgs holds ParseSimpleIdentifier's options; nil means the
// defaults.
type SimpleIdentifierArgs struct {
	// ASCIIOnly refuses letters and digits outside ASCII.
	ASCIIOnly bool
}

// DashDotIdentifierArgs holds ParseDashDotIdentifier's options; nil means the
// defaults.
type DashDotIdentifierArgs struct {
	// ASCIIOnly refuses letters and digits outside ASCII.
	ASCIIOnly bool
}

// ParseSimpleIdentifier returns s as an Identifier. s must be a letter or "_",
// then any number of letters, digits and "_". Letters and digits are Unicode's,
// as in Go's own identifiers, unless args limits them to ASCII. A Go keyword is
// accepted.
//
// An error wraps ErrInvalidIdentifier and the sentinel of the rule s breaks,
// ErrEmpty or ErrInvalidCharacter. args may be nil.
func ParseSimpleIdentifier(s string, args *SimpleIdentifierArgs) (id Identifier, err error) {
	asciiOnly := args != nil && args.ASCIIOnly
	return parseIdentifier(s, func(i int, r rune) bool {
		return r == '_' || isLetter(r, asciiOnly) || (i > 0 && isDigit(r, asciiOnly))
	})
}

// ParseDashDotIdentifier returns s as an Identifier. s must be a letter, digit
// or "_", then any number of letters, digits, "_", "-" and ".". Letters and
// digits are Unicode's unless args limits them to ASCII.
//
// An error wraps ErrInvalidIdentifier and the sentinel of the rule s breaks,
// ErrEmpty or ErrInvalidCharacter. args may be nil.
func ParseDashDotIdentifier(s string, args *DashDotIdentifierArgs) (id Identifier, err error) {
	asciiOnly := args != nil && args.ASCIIOnly
	return parseIdentifier(s, func(i int, r rune) bool {
		return r == '_' || isLetter(r, asciiOnly) || isDigit(r, asciiOnly) || (i > 0 && (r == '-' || r == '.'))
	})
}

// parseIdentifier returns s as an Identifier when it is not empty and valid
// accepts each of its runes, given with its byte position.
func parseIdentifier(s string, valid func(i int, r rune) bool) (id Identifier, err error) {
	if s == "" {
		err = newParseErr(ErrInvalidIdentifier, ErrEmpty, s, nil)
		goto end
	}
	for i, r := range s {
		if valid(i, r) {
			continue
		}
		err = newParseErr(ErrInvalidIdentifier, ErrInvalidCharacter, s,
			[]ErrKV{IntKV("position", i), StringKV("character", string(r))})
		goto end
	}
	id = Identifier(s)
end:
	return id, err
}

// isLetter reports whether r is a letter, in ASCII when asciiOnly is set.
func isLetter(r rune, asciiOnly bool) bool {
	return unicode.IsLetter(r) && (!asciiOnly || r < utf8.RuneSelf)
}

// isDigit reports whether r is a decimal digit, in ASCII when asciiOnly is set.
func isDigit(r rune, asciiOnly bool) bool {
	return unicode.IsDigit(r) && (!asciiOnly || r < utf8.RuneSelf)
}
