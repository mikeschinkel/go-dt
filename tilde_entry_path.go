package dt

import (
	"path/filepath"
)

// TildeEntryPath is the path of a file or directory in the user's home
// directory: "~" alone, or "~" and a separator followed by the rest of the path.
type TildeEntryPath string

// ParseTildeEntryPath returns s as a TildeEntryPath. s must be "~", or "~/" and
// a rest that is valid on the OS the program runs on, by ParseHostEntryPath's
// rules. On Windows the separator may also be "\", and the result uses only
// that. There is one parser, not one for each OS, because "~" stands for a
// directory on the machine the program runs on.
//
// An error wraps ErrInvalidTildeEntryPath and the sentinel of the first rule s
// breaks: ErrNotTildePath when s does not begin with "~" as described.
func ParseTildeEntryPath(s string) (tdp TildeEntryPath, err error) {
	return parseTildePath[TildeEntryPath](s, false, ErrInvalidTildeEntryPath)
}

// parseTildePath returns s as a TP when it is a valid tilde path on the running
// OS, and otherwise an empty TP with an error wrapping typeErr and the sentinel
// of the rule broken.
func parseTildePath[TP tilde](s string, isFile bool, typeErr error) (tp TP, err error) {
	var kvs []ErrKV
	var rule error

	switch {
	case s == "":
		rule = ErrEmpty
	case !hasTilde(s, hostTarget()):
		rule = ErrNotTildePath
	default:
		kvs, rule = checkTildePath(s, isFile)
	}
	if rule != nil {
		err = newParseErr(typeErr, rule, s, kvs)
		goto end
	}
	tp = TP(filepath.FromSlash(s))
end:
	return tp, err
}

func (tdp TildeEntryPath) Expand() (dp EntryPath, err error) {
	var ep EntryPath
	ep, err = EntryPath(tdp).Expand()
	return ep, err
}
