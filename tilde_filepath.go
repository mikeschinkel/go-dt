package dt

// TildeFilepath is the path of a file in the user's home directory: "~" and a
// separator followed by the rest of the path.
type TildeFilepath string

// ParseTildeFilepath returns s as a TildeFilepath, by ParseTildeEntryPath's rules.
// It also refuses a path that cannot name a file, as ParseHostFilepath does.
//
// An error wraps ErrInvalidTildeFilepath and the sentinel of the first rule s breaks.
func ParseTildeFilepath(s string) (tdp TildeFilepath, err error) {
	return parseTildePath[TildeFilepath](s, true, ErrInvalidTildeFilepath)
}

func (tdp TildeFilepath) Expand() (_ Filepath, err error) {
	var ep EntryPath
	ep, err = EntryPath(tdp).Expand()
	return Filepath(ep), err
}
