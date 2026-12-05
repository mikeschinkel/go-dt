package dt

import (
	"net/url"
	"path"
	"path/filepath"
)

type joinable interface {
	EntryPath | DirPath | Filepath
	~string
}

func Join[T1, T2 joinable](a T1, b T2) T1 {
	return T1(filepath.Join(string(a), string(b)))
}

func Join3[T1, T2, T3 joinable](a T1, b T2, c T3) T1 {
	return T1(filepath.Join(string(a), string(b), string(c)))
}

func Join4[T1, T2, T3, T4 joinable](a T1, b T2, c T3, d T4) T1 {
	return T1(filepath.Join(string(a), string(b), string(c), string(d)))
}

func Join5[T1, T2, T3, T4, T5 joinable](a T1, b T2, c T3, d T4, e T5) T1 {
	return T1(filepath.Join(string(a), string(b), string(c), string(d), string(e)))
}

// pathPart is what the filesystem and tilde types' Join and Contains methods
// accept as an element: a string or any go-dt path type, without a cast.
type pathPart interface {
	string | PathSegment | PathSegments | Filename | RelFilepath | RelPath | DirPath | Filepath | EntryPath
}

// filepathJoin joins base and elems with filepath.Join.
func filepathJoin(base string, elems ...string) string {
	return filepath.Join(append([]string{base}, elems...)...)
}

func DirPathJoin[T1, T2 ~string](a T1, b T2) DirPath {
	return DirPath(filepath.Join(string(a), string(b)))
}

func DirPathJoin3[T1, T2, T3 ~string](a T1, b T2, c T3) DirPath {
	return DirPath(filepath.Join(string(a), string(b), string(c)))
}

func DirPathJoin4[T1, T2, T3, T4 ~string](a T1, b T2, c T3, d T4) DirPath {
	return DirPath(filepath.Join(string(a), string(b), string(c), string(d)))
}

func DirPathJoin5[T1, T2, T3, T4, T5 ~string](a T1, b T2, c T3, d T4, e T5) DirPath {
	return DirPath(filepath.Join(string(a), string(b), string(c), string(d), string(e)))
}

func TildeDirPathJoin[T1, T2 ~string](a T1, b T2) TildeDirPath {
	return TildeDirPath(filepath.Join(string(a), string(b)))
}

func FilepathJoin[T1, T2 ~string](a T1, b T2) Filepath {
	return Filepath(filepath.Join(string(a), string(b)))
}
func FilepathJoin3[T1, T2, T3 ~string](a T1, b T2, c T3) Filepath {
	return Filepath(filepath.Join(string(a), string(b), string(c)))
}
func FilepathJoin4[T1, T2, T3, T4 ~string](a T1, b T2, c T3, d T4) Filepath {
	return Filepath(filepath.Join(string(a), string(b), string(c), string(d)))
}
func FilepathJoin5[T1, T2, T3, T4, T5 ~string](a T1, b T2, c T3, d T4, e T5) Filepath {
	return Filepath(filepath.Join(string(a), string(b), string(c), string(d), string(e)))
}

func RelFilepathJoin[T1, T2 ~string](a T1, b T2) RelFilepath {
	return RelFilepath(filepath.Join(string(a), string(b)))
}

func RelFilepathJoin3[T1, T2, T3 ~string](a T1, b T2, c T3) RelFilepath {
	return RelFilepath(filepath.Join(string(a), string(b), string(c)))
}

func RelFilepathJoin4[T1, T2, T3, T4 ~string](a T1, b T2, c T3, d T4) RelFilepath {
	return RelFilepath(filepath.Join(string(a), string(b), string(c), string(d)))
}

func RelFilepathJoin5[T1, T2, T3, T4, T5 ~string](a T1, b T2, c T3, d T4, e T5) RelFilepath {
	return RelFilepath(filepath.Join(string(a), string(b), string(c), string(d), string(e)))
}

func EntryPathJoin[T1, T2 ~string](a T1, b T2) EntryPath {
	return EntryPath(filepath.Join(string(a), string(b)))
}

func EntryPathJoin3[T1, T2, T3 ~string](a T1, b T2, c T3) EntryPath {
	return EntryPath(filepath.Join(string(a), string(b), string(c)))
}

func EntryPathJoin4[T1, T2, T3, T4 ~string](a T1, b T2, c T3, d T4) EntryPath {
	return EntryPath(filepath.Join(string(a), string(b), string(c), string(d)))
}

func EntryPathJoin5[T1, T2, T3, T4, T5 ~string](a T1, b T2, c T3, d T4, e T5) EntryPath {
	return EntryPath(filepath.Join(string(a), string(b), string(c), string(d), string(e)))
}

func TildeEntryPathJoin[T1, T2 ~string](a T1, b T2) TildeEntryPath {
	return TildeEntryPath(filepath.Join(string(a), string(b)))
}

func PathSegmentsJoin[T1, T2 ~string](a T1, b T2) PathSegments {
	return PathSegments(filepath.Join(string(a), string(b)))
}

func PathSegmentsJoin3[T1, T2, T3 ~string](a T1, b T2, c T3) PathSegments {
	return PathSegments(filepath.Join(string(a), string(b), string(c)))
}

func PathSegmentsJoin4[T1, T2, T3, T4 ~string](a T1, b T2, c T3, d T4) PathSegments {
	return PathSegments(filepath.Join(string(a), string(b), string(c), string(d)))
}

func PathSegmentsJoin5[T1, T2, T3, T4, T5 ~string](a T1, b T2, c T3, d T4, e T5) PathSegments {
	return PathSegments(filepath.Join(string(a), string(b), string(c), string(d), string(e)))
}

// urlPathPart is what a URL type's join methods accept as an element.
type urlPathPart interface {
	string | URLSegment | URLSegments
}

// urlJoinable is what URLJoin…URLJoin5 accept as an argument.
type urlJoinable interface {
	string | URL | URLSegment | URLSegments
}

func toStrings[S ~string](ss []S) []string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = string(s)
	}
	return out
}

func urlJoinPath(base string, elems ...string) (u URL, err error) {
	var s string
	s, err = url.JoinPath(base, elems...)
	if err != nil {
		goto end
	}
	u = URL(s)
end:
	return u, err
}

// URLJoin joins b onto a's path with "/" using url.JoinPath, which keeps a's
// scheme and host and resolves "." and ".." within the path. Elements must
// already be percent-encoded. It returns an error when a does not parse as a
// URL.
func URLJoin[T1, T2 urlJoinable](a T1, b T2) (URL, error) {
	return urlJoinPath(string(a), string(b))
}

// URLJoin3 is URLJoin with three arguments.
func URLJoin3[T1, T2, T3 urlJoinable](a T1, b T2, c T3) (URL, error) {
	return urlJoinPath(string(a), string(b), string(c))
}

// URLJoin4 is URLJoin with four arguments.
func URLJoin4[T1, T2, T3, T4 urlJoinable](a T1, b T2, c T3, d T4) (URL, error) {
	return urlJoinPath(string(a), string(b), string(c), string(d))
}

// URLJoin5 is URLJoin with five arguments.
func URLJoin5[T1, T2, T3, T4, T5 urlJoinable](a T1, b T2, c T3, d T4, e T5) (URL, error) {
	return urlJoinPath(string(a), string(b), string(c), string(d), string(e))
}

// URLSegmentsJoin joins a and b with "/" using path.Join, whatever the OS.
func URLSegmentsJoin[T1, T2 urlPathPart](a T1, b T2) URLSegments {
	return URLSegments(path.Join(string(a), string(b)))
}

// URLSegmentsJoin3 is URLSegmentsJoin with three arguments.
func URLSegmentsJoin3[T1, T2, T3 urlPathPart](a T1, b T2, c T3) URLSegments {
	return URLSegments(path.Join(string(a), string(b), string(c)))
}

// URLSegmentsJoin4 is URLSegmentsJoin with four arguments.
func URLSegmentsJoin4[T1, T2, T3, T4 urlPathPart](a T1, b T2, c T3, d T4) URLSegments {
	return URLSegments(path.Join(string(a), string(b), string(c), string(d)))
}

// URLSegmentsJoin5 is URLSegmentsJoin with five arguments.
func URLSegmentsJoin5[T1, T2, T3, T4, T5 urlPathPart](a T1, b T2, c T3, d T4, e T5) URLSegments {
	return URLSegments(path.Join(string(a), string(b), string(c), string(d), string(e)))
}
