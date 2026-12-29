package dt

// TildeDirPath is the path of a directory in the user's home directory: "~" and a
// separator followed by the rest of the path, or "~" alone.
type TildeDirPath string

// ParseTildeDirPath returns s as a TildeDirPath, by ParseTildeEntryPath's rules.
//
// An error wraps ErrInvalidTildeDirPath and the sentinel of the first rule s breaks.
func ParseTildeDirPath(s string) (tdp TildeDirPath, err error) {
	return parseTildePath[TildeDirPath](s, false, ErrInvalidTildeDirPath)
}

func (tdp TildeDirPath) Expand() (_ DirPath, err error) {
	var ep EntryPath
	ep, err = EntryPath(tdp).Expand()
	return DirPath(ep), err
}
