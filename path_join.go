package dt

import "path/filepath"

// Join joins dp and elems with filepath.Join, which also cleans the
// result, and returns a DirPath. Every element in one call has the same
// type; use Join2…Join5 to mix types.
func (dp DirPath) Join[S pathPart](elems ...S) DirPath {
	return DirPath(filepathJoin(string(dp), toStrings(elems)...))
}

// Join2 is Join with two arguments, each of its own type.
func (dp DirPath) Join2[T1, T2 pathPart](a T1, b T2) DirPath {
	return DirPath(filepath.Join(string(dp), string(a), string(b)))
}

// Join3 is Join with three arguments, each of its own type.
func (dp DirPath) Join3[T1, T2, T3 pathPart](a T1, b T2, c T3) DirPath {
	return DirPath(filepath.Join(string(dp), string(a), string(b), string(c)))
}

// Join4 is Join with four arguments, each of its own type.
func (dp DirPath) Join4[T1, T2, T3, T4 pathPart](a T1, b T2, c T3, d T4) DirPath {
	return DirPath(filepath.Join(string(dp), string(a), string(b), string(c), string(d)))
}

// Join5 is Join with five arguments, each of its own type.
func (dp DirPath) Join5[T1, T2, T3, T4, T5 pathPart](a T1, b T2, c T3, d T4, e T5) DirPath {
	return DirPath(filepath.Join(string(dp), string(a), string(b), string(c), string(d), string(e)))
}

// JoinFilepath joins dp and elems with filepath.Join, which also cleans the
// result, and returns a Filepath. Every element in one call has the same
// type; use JoinFilepath2…JoinFilepath5 to mix types.
func (dp DirPath) JoinFilepath[S pathPart](elems ...S) Filepath {
	return Filepath(filepathJoin(string(dp), toStrings(elems)...))
}

// JoinFilepath2 is JoinFilepath with two arguments, each of its own type.
func (dp DirPath) JoinFilepath2[T1, T2 pathPart](a T1, b T2) Filepath {
	return Filepath(filepath.Join(string(dp), string(a), string(b)))
}

// JoinFilepath3 is JoinFilepath with three arguments, each of its own type.
func (dp DirPath) JoinFilepath3[T1, T2, T3 pathPart](a T1, b T2, c T3) Filepath {
	return Filepath(filepath.Join(string(dp), string(a), string(b), string(c)))
}

// JoinFilepath4 is JoinFilepath with four arguments, each of its own type.
func (dp DirPath) JoinFilepath4[T1, T2, T3, T4 pathPart](a T1, b T2, c T3, d T4) Filepath {
	return Filepath(filepath.Join(string(dp), string(a), string(b), string(c), string(d)))
}

// JoinFilepath5 is JoinFilepath with five arguments, each of its own type.
func (dp DirPath) JoinFilepath5[T1, T2, T3, T4, T5 pathPart](a T1, b T2, c T3, d T4, e T5) Filepath {
	return Filepath(filepath.Join(string(dp), string(a), string(b), string(c), string(d), string(e)))
}

// JoinEntryPath joins dp and elems with filepath.Join, which also cleans the
// result, and returns a EntryPath. Every element in one call has the same
// type; use JoinEntryPath2…JoinEntryPath5 to mix types.
func (dp DirPath) JoinEntryPath[S pathPart](elems ...S) EntryPath {
	return EntryPath(filepathJoin(string(dp), toStrings(elems)...))
}

// JoinEntryPath2 is JoinEntryPath with two arguments, each of its own type.
func (dp DirPath) JoinEntryPath2[T1, T2 pathPart](a T1, b T2) EntryPath {
	return EntryPath(filepath.Join(string(dp), string(a), string(b)))
}

// JoinEntryPath3 is JoinEntryPath with three arguments, each of its own type.
func (dp DirPath) JoinEntryPath3[T1, T2, T3 pathPart](a T1, b T2, c T3) EntryPath {
	return EntryPath(filepath.Join(string(dp), string(a), string(b), string(c)))
}

// JoinEntryPath4 is JoinEntryPath with four arguments, each of its own type.
func (dp DirPath) JoinEntryPath4[T1, T2, T3, T4 pathPart](a T1, b T2, c T3, d T4) EntryPath {
	return EntryPath(filepath.Join(string(dp), string(a), string(b), string(c), string(d)))
}

// JoinEntryPath5 is JoinEntryPath with five arguments, each of its own type.
func (dp DirPath) JoinEntryPath5[T1, T2, T3, T4, T5 pathPart](a T1, b T2, c T3, d T4, e T5) EntryPath {
	return EntryPath(filepath.Join(string(dp), string(a), string(b), string(c), string(d), string(e)))
}

// Join joins fp and elems with filepath.Join, which also cleans the
// result, and returns a Filepath. Every element in one call has the same
// type; use Join2…Join5 to mix types.
func (fp Filepath) Join[S pathPart](elems ...S) Filepath {
	return Filepath(filepathJoin(string(fp), toStrings(elems)...))
}

// Join2 is Join with two arguments, each of its own type.
func (fp Filepath) Join2[T1, T2 pathPart](a T1, b T2) Filepath {
	return Filepath(filepath.Join(string(fp), string(a), string(b)))
}

// Join3 is Join with three arguments, each of its own type.
func (fp Filepath) Join3[T1, T2, T3 pathPart](a T1, b T2, c T3) Filepath {
	return Filepath(filepath.Join(string(fp), string(a), string(b), string(c)))
}

// Join4 is Join with four arguments, each of its own type.
func (fp Filepath) Join4[T1, T2, T3, T4 pathPart](a T1, b T2, c T3, d T4) Filepath {
	return Filepath(filepath.Join(string(fp), string(a), string(b), string(c), string(d)))
}

// Join5 is Join with five arguments, each of its own type.
func (fp Filepath) Join5[T1, T2, T3, T4, T5 pathPart](a T1, b T2, c T3, d T4, e T5) Filepath {
	return Filepath(filepath.Join(string(fp), string(a), string(b), string(c), string(d), string(e)))
}

// Join joins ep and elems with filepath.Join, which also cleans the
// result, and returns a EntryPath. Every element in one call has the same
// type; use Join2…Join5 to mix types.
func (ep EntryPath) Join[S pathPart](elems ...S) EntryPath {
	return EntryPath(filepathJoin(string(ep), toStrings(elems)...))
}

// Join2 is Join with two arguments, each of its own type.
func (ep EntryPath) Join2[T1, T2 pathPart](a T1, b T2) EntryPath {
	return EntryPath(filepath.Join(string(ep), string(a), string(b)))
}

// Join3 is Join with three arguments, each of its own type.
func (ep EntryPath) Join3[T1, T2, T3 pathPart](a T1, b T2, c T3) EntryPath {
	return EntryPath(filepath.Join(string(ep), string(a), string(b), string(c)))
}

// Join4 is Join with four arguments, each of its own type.
func (ep EntryPath) Join4[T1, T2, T3, T4 pathPart](a T1, b T2, c T3, d T4) EntryPath {
	return EntryPath(filepath.Join(string(ep), string(a), string(b), string(c), string(d)))
}

// Join5 is Join with five arguments, each of its own type.
func (ep EntryPath) Join5[T1, T2, T3, T4, T5 pathPart](a T1, b T2, c T3, d T4, e T5) EntryPath {
	return EntryPath(filepath.Join(string(ep), string(a), string(b), string(c), string(d), string(e)))
}

// JoinDirPath joins ep and elems with filepath.Join, which also cleans the
// result, and returns a DirPath. Every element in one call has the same
// type; use JoinDirPath2…JoinDirPath5 to mix types.
func (ep EntryPath) JoinDirPath[S pathPart](elems ...S) DirPath {
	return DirPath(filepathJoin(string(ep), toStrings(elems)...))
}

// JoinDirPath2 is JoinDirPath with two arguments, each of its own type.
func (ep EntryPath) JoinDirPath2[T1, T2 pathPart](a T1, b T2) DirPath {
	return DirPath(filepath.Join(string(ep), string(a), string(b)))
}

// JoinDirPath3 is JoinDirPath with three arguments, each of its own type.
func (ep EntryPath) JoinDirPath3[T1, T2, T3 pathPart](a T1, b T2, c T3) DirPath {
	return DirPath(filepath.Join(string(ep), string(a), string(b), string(c)))
}

// JoinDirPath4 is JoinDirPath with four arguments, each of its own type.
func (ep EntryPath) JoinDirPath4[T1, T2, T3, T4 pathPart](a T1, b T2, c T3, d T4) DirPath {
	return DirPath(filepath.Join(string(ep), string(a), string(b), string(c), string(d)))
}

// JoinDirPath5 is JoinDirPath with five arguments, each of its own type.
func (ep EntryPath) JoinDirPath5[T1, T2, T3, T4, T5 pathPart](a T1, b T2, c T3, d T4, e T5) DirPath {
	return DirPath(filepath.Join(string(ep), string(a), string(b), string(c), string(d), string(e)))
}

// JoinFilepath joins ep and elems with filepath.Join, which also cleans the
// result, and returns a Filepath. Every element in one call has the same
// type; use JoinFilepath2…JoinFilepath5 to mix types.
func (ep EntryPath) JoinFilepath[S pathPart](elems ...S) Filepath {
	return Filepath(filepathJoin(string(ep), toStrings(elems)...))
}

// JoinFilepath2 is JoinFilepath with two arguments, each of its own type.
func (ep EntryPath) JoinFilepath2[T1, T2 pathPart](a T1, b T2) Filepath {
	return Filepath(filepath.Join(string(ep), string(a), string(b)))
}

// JoinFilepath3 is JoinFilepath with three arguments, each of its own type.
func (ep EntryPath) JoinFilepath3[T1, T2, T3 pathPart](a T1, b T2, c T3) Filepath {
	return Filepath(filepath.Join(string(ep), string(a), string(b), string(c)))
}

// JoinFilepath4 is JoinFilepath with four arguments, each of its own type.
func (ep EntryPath) JoinFilepath4[T1, T2, T3, T4 pathPart](a T1, b T2, c T3, d T4) Filepath {
	return Filepath(filepath.Join(string(ep), string(a), string(b), string(c), string(d)))
}

// JoinFilepath5 is JoinFilepath with five arguments, each of its own type.
func (ep EntryPath) JoinFilepath5[T1, T2, T3, T4, T5 pathPart](a T1, b T2, c T3, d T4, e T5) Filepath {
	return Filepath(filepath.Join(string(ep), string(a), string(b), string(c), string(d), string(e)))
}

// Join joins rp and elems with filepath.Join, which also cleans the
// result, and returns a RelPath. Every element in one call has the same
// type; use Join2…Join5 to mix types.
func (rp RelPath) Join[S pathPart](elems ...S) RelPath {
	return RelPath(filepathJoin(string(rp), toStrings(elems)...))
}

// Join2 is Join with two arguments, each of its own type.
func (rp RelPath) Join2[T1, T2 pathPart](a T1, b T2) RelPath {
	return RelPath(filepath.Join(string(rp), string(a), string(b)))
}

// Join3 is Join with three arguments, each of its own type.
func (rp RelPath) Join3[T1, T2, T3 pathPart](a T1, b T2, c T3) RelPath {
	return RelPath(filepath.Join(string(rp), string(a), string(b), string(c)))
}

// Join4 is Join with four arguments, each of its own type.
func (rp RelPath) Join4[T1, T2, T3, T4 pathPart](a T1, b T2, c T3, d T4) RelPath {
	return RelPath(filepath.Join(string(rp), string(a), string(b), string(c), string(d)))
}

// Join5 is Join with five arguments, each of its own type.
func (rp RelPath) Join5[T1, T2, T3, T4, T5 pathPart](a T1, b T2, c T3, d T4, e T5) RelPath {
	return RelPath(filepath.Join(string(rp), string(a), string(b), string(c), string(d), string(e)))
}

// JoinRelFilepath joins rp and elems with filepath.Join, which also cleans the
// result, and returns a RelFilepath. Every element in one call has the same
// type; use JoinRelFilepath2…JoinRelFilepath5 to mix types.
func (rp RelPath) JoinRelFilepath[S pathPart](elems ...S) RelFilepath {
	return RelFilepath(filepathJoin(string(rp), toStrings(elems)...))
}

// JoinRelFilepath2 is JoinRelFilepath with two arguments, each of its own type.
func (rp RelPath) JoinRelFilepath2[T1, T2 pathPart](a T1, b T2) RelFilepath {
	return RelFilepath(filepath.Join(string(rp), string(a), string(b)))
}

// JoinRelFilepath3 is JoinRelFilepath with three arguments, each of its own type.
func (rp RelPath) JoinRelFilepath3[T1, T2, T3 pathPart](a T1, b T2, c T3) RelFilepath {
	return RelFilepath(filepath.Join(string(rp), string(a), string(b), string(c)))
}

// JoinRelFilepath4 is JoinRelFilepath with four arguments, each of its own type.
func (rp RelPath) JoinRelFilepath4[T1, T2, T3, T4 pathPart](a T1, b T2, c T3, d T4) RelFilepath {
	return RelFilepath(filepath.Join(string(rp), string(a), string(b), string(c), string(d)))
}

// JoinRelFilepath5 is JoinRelFilepath with five arguments, each of its own type.
func (rp RelPath) JoinRelFilepath5[T1, T2, T3, T4, T5 pathPart](a T1, b T2, c T3, d T4, e T5) RelFilepath {
	return RelFilepath(filepath.Join(string(rp), string(a), string(b), string(c), string(d), string(e)))
}

// Join joins pss and elems with filepath.Join, which also cleans the
// result, and returns a PathSegments. Every element in one call has the same
// type; use Join2…Join5 to mix types.
func (pss PathSegments) Join[S pathPart](elems ...S) PathSegments {
	return PathSegments(filepathJoin(string(pss), toStrings(elems)...))
}

// Join2 is Join with two arguments, each of its own type.
func (pss PathSegments) Join2[T1, T2 pathPart](a T1, b T2) PathSegments {
	return PathSegments(filepath.Join(string(pss), string(a), string(b)))
}

// Join3 is Join with three arguments, each of its own type.
func (pss PathSegments) Join3[T1, T2, T3 pathPart](a T1, b T2, c T3) PathSegments {
	return PathSegments(filepath.Join(string(pss), string(a), string(b), string(c)))
}

// Join4 is Join with four arguments, each of its own type.
func (pss PathSegments) Join4[T1, T2, T3, T4 pathPart](a T1, b T2, c T3, d T4) PathSegments {
	return PathSegments(filepath.Join(string(pss), string(a), string(b), string(c), string(d)))
}

// Join5 is Join with five arguments, each of its own type.
func (pss PathSegments) Join5[T1, T2, T3, T4, T5 pathPart](a T1, b T2, c T3, d T4, e T5) PathSegments {
	return PathSegments(filepath.Join(string(pss), string(a), string(b), string(c), string(d), string(e)))
}

// JoinRelFilepath joins pss and elems with filepath.Join, which also cleans the
// result, and returns a RelFilepath. Every element in one call has the same
// type; use JoinRelFilepath2…JoinRelFilepath5 to mix types.
func (pss PathSegments) JoinRelFilepath[S pathPart](elems ...S) RelFilepath {
	return RelFilepath(filepathJoin(string(pss), toStrings(elems)...))
}

// JoinRelFilepath2 is JoinRelFilepath with two arguments, each of its own type.
func (pss PathSegments) JoinRelFilepath2[T1, T2 pathPart](a T1, b T2) RelFilepath {
	return RelFilepath(filepath.Join(string(pss), string(a), string(b)))
}

// JoinRelFilepath3 is JoinRelFilepath with three arguments, each of its own type.
func (pss PathSegments) JoinRelFilepath3[T1, T2, T3 pathPart](a T1, b T2, c T3) RelFilepath {
	return RelFilepath(filepath.Join(string(pss), string(a), string(b), string(c)))
}

// JoinRelFilepath4 is JoinRelFilepath with four arguments, each of its own type.
func (pss PathSegments) JoinRelFilepath4[T1, T2, T3, T4 pathPart](a T1, b T2, c T3, d T4) RelFilepath {
	return RelFilepath(filepath.Join(string(pss), string(a), string(b), string(c), string(d)))
}

// JoinRelFilepath5 is JoinRelFilepath with five arguments, each of its own type.
func (pss PathSegments) JoinRelFilepath5[T1, T2, T3, T4, T5 pathPart](a T1, b T2, c T3, d T4, e T5) RelFilepath {
	return RelFilepath(filepath.Join(string(pss), string(a), string(b), string(c), string(d), string(e)))
}

// JoinPathSegments joins ps and elems with filepath.Join, which also cleans the
// result, and returns a PathSegments. Every element in one call has the same
// type; use JoinPathSegments2…JoinPathSegments5 to mix types.
func (ps PathSegment) JoinPathSegments[S pathPart](elems ...S) PathSegments {
	return PathSegments(filepathJoin(string(ps), toStrings(elems)...))
}

// JoinPathSegments2 is JoinPathSegments with two arguments, each of its own type.
func (ps PathSegment) JoinPathSegments2[T1, T2 pathPart](a T1, b T2) PathSegments {
	return PathSegments(filepath.Join(string(ps), string(a), string(b)))
}

// JoinPathSegments3 is JoinPathSegments with three arguments, each of its own type.
func (ps PathSegment) JoinPathSegments3[T1, T2, T3 pathPart](a T1, b T2, c T3) PathSegments {
	return PathSegments(filepath.Join(string(ps), string(a), string(b), string(c)))
}

// JoinPathSegments4 is JoinPathSegments with four arguments, each of its own type.
func (ps PathSegment) JoinPathSegments4[T1, T2, T3, T4 pathPart](a T1, b T2, c T3, d T4) PathSegments {
	return PathSegments(filepath.Join(string(ps), string(a), string(b), string(c), string(d)))
}

// JoinPathSegments5 is JoinPathSegments with five arguments, each of its own type.
func (ps PathSegment) JoinPathSegments5[T1, T2, T3, T4, T5 pathPart](a T1, b T2, c T3, d T4, e T5) PathSegments {
	return PathSegments(filepath.Join(string(ps), string(a), string(b), string(c), string(d), string(e)))
}

// JoinRelFilepath joins ps and elems with filepath.Join, which also cleans the
// result, and returns a RelFilepath. Every element in one call has the same
// type; use JoinRelFilepath2…JoinRelFilepath5 to mix types.
func (ps PathSegment) JoinRelFilepath[S pathPart](elems ...S) RelFilepath {
	return RelFilepath(filepathJoin(string(ps), toStrings(elems)...))
}

// JoinRelFilepath2 is JoinRelFilepath with two arguments, each of its own type.
func (ps PathSegment) JoinRelFilepath2[T1, T2 pathPart](a T1, b T2) RelFilepath {
	return RelFilepath(filepath.Join(string(ps), string(a), string(b)))
}

// JoinRelFilepath3 is JoinRelFilepath with three arguments, each of its own type.
func (ps PathSegment) JoinRelFilepath3[T1, T2, T3 pathPart](a T1, b T2, c T3) RelFilepath {
	return RelFilepath(filepath.Join(string(ps), string(a), string(b), string(c)))
}

// JoinRelFilepath4 is JoinRelFilepath with four arguments, each of its own type.
func (ps PathSegment) JoinRelFilepath4[T1, T2, T3, T4 pathPart](a T1, b T2, c T3, d T4) RelFilepath {
	return RelFilepath(filepath.Join(string(ps), string(a), string(b), string(c), string(d)))
}

// JoinRelFilepath5 is JoinRelFilepath with five arguments, each of its own type.
func (ps PathSegment) JoinRelFilepath5[T1, T2, T3, T4, T5 pathPart](a T1, b T2, c T3, d T4, e T5) RelFilepath {
	return RelFilepath(filepath.Join(string(ps), string(a), string(b), string(c), string(d), string(e)))
}

// Join joins tdp and elems with filepath.Join, which also cleans the
// result, and returns a TildeDirPath. Every element in one call has the same
// type; use Join2…Join5 to mix types.
func (tdp TildeDirPath) Join[S pathPart](elems ...S) TildeDirPath {
	return TildeDirPath(filepathJoin(string(tdp), toStrings(elems)...))
}

// Join2 is Join with two arguments, each of its own type.
func (tdp TildeDirPath) Join2[T1, T2 pathPart](a T1, b T2) TildeDirPath {
	return TildeDirPath(filepath.Join(string(tdp), string(a), string(b)))
}

// Join3 is Join with three arguments, each of its own type.
func (tdp TildeDirPath) Join3[T1, T2, T3 pathPart](a T1, b T2, c T3) TildeDirPath {
	return TildeDirPath(filepath.Join(string(tdp), string(a), string(b), string(c)))
}

// Join4 is Join with four arguments, each of its own type.
func (tdp TildeDirPath) Join4[T1, T2, T3, T4 pathPart](a T1, b T2, c T3, d T4) TildeDirPath {
	return TildeDirPath(filepath.Join(string(tdp), string(a), string(b), string(c), string(d)))
}

// Join5 is Join with five arguments, each of its own type.
func (tdp TildeDirPath) Join5[T1, T2, T3, T4, T5 pathPart](a T1, b T2, c T3, d T4, e T5) TildeDirPath {
	return TildeDirPath(filepath.Join(string(tdp), string(a), string(b), string(c), string(d), string(e)))
}

// Join joins tep and elems with filepath.Join, which also cleans the
// result, and returns a TildeEntryPath. Every element in one call has the same
// type; use Join2…Join5 to mix types.
func (tep TildeEntryPath) Join[S pathPart](elems ...S) TildeEntryPath {
	return TildeEntryPath(filepathJoin(string(tep), toStrings(elems)...))
}

// Join2 is Join with two arguments, each of its own type.
func (tep TildeEntryPath) Join2[T1, T2 pathPart](a T1, b T2) TildeEntryPath {
	return TildeEntryPath(filepath.Join(string(tep), string(a), string(b)))
}

// Join3 is Join with three arguments, each of its own type.
func (tep TildeEntryPath) Join3[T1, T2, T3 pathPart](a T1, b T2, c T3) TildeEntryPath {
	return TildeEntryPath(filepath.Join(string(tep), string(a), string(b), string(c)))
}

// Join4 is Join with four arguments, each of its own type.
func (tep TildeEntryPath) Join4[T1, T2, T3, T4 pathPart](a T1, b T2, c T3, d T4) TildeEntryPath {
	return TildeEntryPath(filepath.Join(string(tep), string(a), string(b), string(c), string(d)))
}

// Join5 is Join with five arguments, each of its own type.
func (tep TildeEntryPath) Join5[T1, T2, T3, T4, T5 pathPart](a T1, b T2, c T3, d T4, e T5) TildeEntryPath {
	return TildeEntryPath(filepath.Join(string(tep), string(a), string(b), string(c), string(d), string(e)))
}
