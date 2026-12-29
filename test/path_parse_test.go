package test

import (
	"errors"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/mikeschinkel/go-dt"
)

const (
	linux   = "linux"
	darwin  = "darwin"
	windows = "windows"
)

var allTargets = []string{linux, darwin, windows}

// pre11 makes the Windows parsers give the same result on every host.
const pre11 = dt.WindowsPre11Build

// hostTarget returns the target whose rules the Host parsers apply here.
func hostTarget() string {
	switch runtime.GOOS {
	case "windows":
		return windows
	case "darwin", "ios":
		return darwin
	}
	return linux
}

// checkParsed fails t unless a parser's result is what the test wants: want and
// no error when wantErr is nil, or an empty value with an error wrapping both
// typeErr and wantErr.
func checkParsed[S ~string](t *testing.T, input string, got S, err error, want string, typeErr, wantErr error) {
	t.Helper()
	if wantErr == nil {
		if err != nil {
			t.Errorf("input %q: unexpected error: %v", input, err)
		}
		if string(got) != want {
			t.Errorf("input %q: got %q, want %q", input, got, want)
		}
		return
	}
	if got != "" {
		t.Errorf("input %q: got %q, want an empty value", input, got)
	}
	if !errors.Is(err, wantErr) {
		t.Errorf("input %q: error %v does not wrap %q", input, err, wantErr)
	}
	if !errors.Is(err, typeErr) {
		t.Errorf("input %q: error %v does not wrap %q", input, err, typeErr)
	}
}

func parseEntryPathFor(target, s string) (ep dt.EntryPath, err error) {
	switch target {
	case linux:
		return dt.ParseLinuxEntryPath(s, nil)
	case darwin:
		return dt.ParseDarwinEntryPath(s, nil)
	}
	return dt.ParseWindowsEntryPath(s, &dt.WindowsPathArgs{Build: pre11})
}

func parseDirPathFor(target, s string) (dp dt.DirPath, err error) {
	switch target {
	case linux:
		return dt.ParseLinuxDirPath(s, nil)
	case darwin:
		return dt.ParseDarwinDirPath(s, nil)
	}
	return dt.ParseWindowsDirPath(s, &dt.WindowsPathArgs{Build: pre11})
}

func parseFilepathFor(target, s string) (fp dt.Filepath, err error) {
	switch target {
	case linux:
		return dt.ParseLinuxFilepath(s, nil)
	case darwin:
		return dt.ParseDarwinFilepath(s, nil)
	}
	return dt.ParseWindowsFilepath(s, &dt.WindowsPathArgs{Build: pre11})
}

// pathTest is one input to the three path parsers of an OS. wantErr is what
// the DirPath and EntryPath parsers refuse it with, and wantFileErr what the
// Filepath parser does; nil means accepted.
type pathTest struct {
	input       string
	wantErr     error
	wantFileErr error
}

func both(input string, err error) pathTest {
	return pathTest{input: input, wantErr: err, wantFileErr: err}
}

func checkPathParsers(t *testing.T, target string, tt pathTest) {
	t.Helper()
	ep, err := parseEntryPathFor(target, tt.input)
	checkParsed(t, tt.input, ep, err, tt.input, dt.ErrInvalidEntryPath, tt.wantErr)
	dp, err := parseDirPathFor(target, tt.input)
	checkParsed(t, tt.input, dp, err, tt.input, dt.ErrInvalidDirPath, tt.wantErr)
	fp, err := parseFilepathFor(target, tt.input)
	checkParsed(t, tt.input, fp, err, tt.input, dt.ErrInvalidFilepath, tt.wantFileErr)
}

func TestPathParsers_EveryOS(t *testing.T) {
	tests := []pathTest{
		both("a", nil),
		both("a/b.txt", nil),
		both("/a/b", nil),
		both("a//b", nil),
		both("./a", nil),
		both("../a/./b/../c", nil),
		both("~name", nil),
		both("a/~/b", nil),
		both("./~/b", nil),
		{input: "/", wantFileErr: dt.ErrTrailingSeparator},
		{input: "a/", wantFileErr: dt.ErrTrailingSeparator},
		{input: ".", wantFileErr: dt.ErrDotSegment},
		{input: "..", wantFileErr: dt.ErrDotSegment},
		{input: "a/..", wantFileErr: dt.ErrDotSegment},
		{input: "a/.", wantFileErr: dt.ErrDotSegment},
		both("", dt.ErrEmpty),
		both("a\x00b", dt.ErrControlCharacter),
		both("/a/\x00/b", dt.ErrControlCharacter),
		both("~", dt.ErrTildePath),
		both("~/a", dt.ErrTildePath),
		both("a/"+strings.Repeat("x", 255), nil),
		both("a/"+strings.Repeat("x", 256)+"/b", dt.ErrTooLong),
		both(strings.Repeat("abcdefg/", 1000)+"x", nil),
	}
	for _, target := range allTargets {
		t.Run(target, func(t *testing.T) {
			for _, tt := range tests {
				checkPathParsers(t, target, tt)
			}
		})
	}
}

func TestPathParsers_OSDifferences(t *testing.T) {
	tests := []struct {
		input   string
		linux   error
		darwin  error
		windows error
	}{
		{input: `a\b`},
		{input: `~\a`, windows: dt.ErrTildePath},
		{input: "a/b:c", windows: dt.ErrInvalidCharacter},
		{input: "a?/b", windows: dt.ErrInvalidCharacter},
		{input: "a /b", windows: dt.ErrTrailingSpace},
		{input: "a./b", windows: dt.ErrTrailingPeriod},
		{input: "a/NUL/b", windows: dt.ErrReservedDeviceName},
		{input: "a/nul.txt", windows: dt.ErrReservedDeviceName},
		{input: "a\nb/c", windows: dt.ErrControlCharacter},
		{input: "a/\xff", darwin: dt.ErrInvalidUTF8},
		{input: "a/" + strings.Repeat("é", 200), linux: dt.ErrTooLong},
		{input: "//x", windows: dt.ErrIncompleteUNCPath},
	}
	for _, tt := range tests {
		checkPathParsers(t, linux, both(tt.input, tt.linux))
		checkPathParsers(t, darwin, both(tt.input, tt.darwin))
		checkPathParsers(t, windows, both(tt.input, tt.windows))
	}
}

func TestWindowsPathParsers_Volumes(t *testing.T) {
	const volume = `\\?\Volume{01234567-89ab-cdef-0123-456789ABCDEF}`
	tests := []pathTest{
		both(`C:\a\b.txt`, nil),
		both(`c:/a/b.txt`, nil),
		both(`C:\a\\b/c`, nil),
		both(`\a\b`, nil),
		{input: `C:\`, wantFileErr: dt.ErrTrailingSeparator},
		{input: `C:\..`, wantFileErr: dt.ErrDotSegment},
		both(`C:\a:b`, dt.ErrInvalidCharacter),
		both(`1:\a`, dt.ErrInvalidCharacter),
		both(`CC:\a`, dt.ErrInvalidCharacter),

		both(`C:a`, dt.ErrDriveRelativePath),
		both(`C:`, dt.ErrDriveRelativePath),
		both(`C:..\a`, dt.ErrDriveRelativePath),

		both(`\\server\share\a`, nil),
		both(`//server/share/a`, nil),
		both(`\\server\C$\a`, nil),
		{input: `\\server\share`, wantFileErr: dt.ErrIsADirectory},
		{input: `\\server\share\`, wantFileErr: dt.ErrTrailingSeparator},
		both(`\\`, dt.ErrIncompleteUNCPath),
		both(`\\server`, dt.ErrIncompleteUNCPath),
		both(`\\server\`, dt.ErrIncompleteUNCPath),
		both(`\\server\\a`, dt.ErrIncompleteUNCPath),
		both(`\\\server\share`, dt.ErrIncompleteUNCPath),
		both(`\\..\share\a`, dt.ErrDotSegment),
		both(`\\server\sh|are\a`, dt.ErrInvalidCharacter),

		both(`\\?\C:\a\b`, nil),
		both(`\\?\C:\a.`, nil),
		both(`\\?\C:\a \b`, nil),
		both(`\\?\C:\NUL`, nil),
		both(`\\?\C:\nul.txt`, nil),
		both(`\\?\UNC\server\share\a`, nil),
		both(`\\?\unc\server\share\a`, nil),
		both(volume+`\a`, nil),
		{input: `\\?\C:\`, wantFileErr: dt.ErrTrailingSeparator},
		{input: `\\?\C:\a\`, wantFileErr: dt.ErrTrailingSeparator},
		{input: volume + `\`, wantFileErr: dt.ErrTrailingSeparator},
		{input: `\\?\UNC\server\share`, wantFileErr: dt.ErrIsADirectory},
		both(`\\?\C:\a/b`, dt.ErrContainsSlash),
		both(`\\?\C:/a`, dt.ErrContainsSlash),
		both(`\\?\C:\a\..\b`, dt.ErrDotSegment),
		both(`\\?\C:\.\b`, dt.ErrDotSegment),
		both(`\\?\C:\a\\b`, dt.ErrEmptySegment),
		both(`\\?\C:\a?b`, dt.ErrInvalidCharacter),
		both(`\\?\C:\`+strings.Repeat("x", 256), dt.ErrTooLong),
		both(`\\?\UNC\server`, dt.ErrIncompleteUNCPath),
		both(`\\?\`, dt.ErrInvalidVolume),
		both(`\\?\C:`, dt.ErrInvalidVolume),
		both(`\\?\C:a`, dt.ErrInvalidVolume),
		both(`\\?\a\b`, dt.ErrInvalidVolume),
		both(volume, dt.ErrInvalidVolume),
		both(`\\?\Volume{01234567-89ab-cdef-0123-456789ABCDEG}\a`, dt.ErrInvalidVolume),
		both(`//?/C:/a`, dt.ErrInvalidCharacter),
		both(`\??\C:\a`, dt.ErrInvalidCharacter),

		both(`\\.\pipe\a`, dt.ErrDevicePath),
		both(`//./COM56`, dt.ErrDevicePath),
		both(`\\.`, dt.ErrDevicePath),
	}
	for _, tt := range tests {
		checkPathParsers(t, windows, tt)
	}
}

func TestPathParsers_Options(t *testing.T) {
	for _, input := range []string{"~", "~/a"} {
		ep, err := dt.ParseLinuxEntryPath(input, &dt.LinuxPathArgs{AllowTilde: true})
		checkParsed(t, input, ep, err, input, nil, nil)
		ep, err = dt.ParseDarwinEntryPath(input, &dt.DarwinPathArgs{AllowTilde: true})
		checkParsed(t, input, ep, err, input, nil, nil)
		ep, err = dt.ParseWindowsEntryPath(input, &dt.WindowsPathArgs{AllowTilde: true})
		checkParsed(t, input, ep, err, input, nil, nil)
	}
	for _, tt := range []pathTest{
		both(`C:a\b`, nil),
		both(`C:..\a`, nil),
		{input: `C:`, wantFileErr: dt.ErrIsADirectory},
		both(`C:a|b`, dt.ErrInvalidCharacter),
	} {
		args := &dt.WindowsPathArgs{AllowDriveRelative: true}
		dp, err := dt.ParseWindowsDirPath(tt.input, args)
		checkParsed(t, tt.input, dp, err, tt.input, dt.ErrInvalidDirPath, tt.wantErr)
		fp, err := dt.ParseWindowsFilepath(tt.input, args)
		checkParsed(t, tt.input, fp, err, tt.input, dt.ErrInvalidFilepath, tt.wantFileErr)
	}
	for _, tt := range []pathTest{
		both(`\\.\pipe\a`, nil),
		both(`//./COM56`, nil),
		both(`\\.\C:`, nil),
		{input: `\\.\C:\`, wantFileErr: dt.ErrTrailingSeparator},
		both(`\\.`, dt.ErrInvalidVolume),
		both(`\\.\`, dt.ErrInvalidVolume),
		both("\\\\.\\a\nb", dt.ErrControlCharacter),
	} {
		args := &dt.WindowsPathArgs{AllowDevicePaths: true}
		dp, err := dt.ParseWindowsDirPath(tt.input, args)
		checkParsed(t, tt.input, dp, err, tt.input, dt.ErrInvalidDirPath, tt.wantErr)
		fp, err := dt.ParseWindowsFilepath(tt.input, args)
		checkParsed(t, tt.input, fp, err, tt.input, dt.ErrInvalidFilepath, tt.wantFileErr)
	}
	input := `C:\nul.txt`
	fp, err := dt.ParseWindowsFilepath(input, &dt.WindowsPathArgs{Build: dt.Windows11OrLaterBuild})
	checkParsed(t, input, fp, err, input, nil, nil)
}

// hostInputs are inputs on which the OSes disagree, and some on which they
// agree.
var hostInputs = []string{
	"", ".", "..", "a", "a/b", "/a", `a\b`, "a:b", `C:\a`, "C:a", `\\s\h\a`, `\\.\a`,
	`\\?\C:\a.`, "a ", "a.", "NUL", "nul.txt", "a\x00b", "a\xff", "a//b", "a/", "a/../b",
	`a\..\..\x`, strings.Repeat("é", 200), "~a",
}

// sameResult fails t unless a Host parser and the parser for the running OS
// agree on input.
func sameResult[S ~string](t *testing.T, input string, host S, hostErr error, want S, wantErr error) {
	t.Helper()
	if host != want || (hostErr == nil) != (wantErr == nil) {
		t.Errorf("input %q: Host parser gave %q, %v; the OS's parser gave %q, %v", input, host, hostErr, want, wantErr)
	}
	if hostErr != nil && wantErr != nil && hostErr.Error() != wantErr.Error() {
		t.Errorf("input %q: Host parser error %q, the OS's parser error %q", input, hostErr, wantErr)
	}
}

func TestHostParsers_AgreeWithRunningOS(t *testing.T) {
	for _, s := range hostInputs {
		ep, epErr := dt.ParseHostEntryPath(s, nil)
		dp, dpErr := dt.ParseHostDirPath(s, nil)
		fp, fpErr := dt.ParseHostFilepath(s, nil)
		rf, rfErr := dt.ParseHostRelFilepath(s, nil)
		rd, rdErr := dt.ParseHostRelDirPath(s, nil)
		fn, fnErr := dt.ParseHostFilename(s, nil)
		ps, psErr := dt.ParseHostPathSegment(s, nil)

		var ep2 dt.EntryPath
		var dp2 dt.DirPath
		var fp2 dt.Filepath
		var rf2 dt.RelFilepath
		var rd2 dt.RelDirPath
		var fn2 dt.Filename
		var ps2 dt.PathSegment
		var e1, e2, e3, e4, e5, e6, e7 error
		switch hostTarget() {
		case windows:
			ep2, e1 = dt.ParseWindowsEntryPath(s, nil)
			dp2, e2 = dt.ParseWindowsDirPath(s, nil)
			fp2, e3 = dt.ParseWindowsFilepath(s, nil)
			rf2, e4 = dt.ParseWindowsRelFilepath(s, nil)
			rd2, e5 = dt.ParseWindowsRelDirPath(s, nil)
			fn2, e6 = dt.ParseWindowsFilename(s, nil)
			ps2, e7 = dt.ParseWindowsPathSegment(s, nil)
		case darwin:
			ep2, e1 = dt.ParseDarwinEntryPath(s, nil)
			dp2, e2 = dt.ParseDarwinDirPath(s, nil)
			fp2, e3 = dt.ParseDarwinFilepath(s, nil)
			rf2, e4 = dt.ParseDarwinRelFilepath(s, nil)
			rd2, e5 = dt.ParseDarwinRelDirPath(s, nil)
			fn2, e6 = dt.ParseDarwinFilename(s, nil)
			ps2, e7 = dt.ParseDarwinPathSegment(s, nil)
		default:
			ep2, e1 = dt.ParseLinuxEntryPath(s, nil)
			dp2, e2 = dt.ParseLinuxDirPath(s, nil)
			fp2, e3 = dt.ParseLinuxFilepath(s, nil)
			rf2, e4 = dt.ParseLinuxRelFilepath(s, nil)
			rd2, e5 = dt.ParseLinuxRelDirPath(s, nil)
			fn2, e6 = dt.ParseLinuxFilename(s, nil)
			ps2, e7 = dt.ParseLinuxPathSegment(s, nil)
		}
		sameResult(t, s, ep, epErr, ep2, e1)
		sameResult(t, s, dp, dpErr, dp2, e2)
		sameResult(t, s, fp, fpErr, fp2, e3)
		sameResult(t, s, rf, rfErr, rf2, e4)
		sameResult(t, s, rd, rdErr, rd2, e5)
		sameResult(t, s, fn, fnErr, fn2, e6)
		sameResult(t, s, ps, psErr, ps2, e7)
	}
	for _, s := range []string{".", ".."} {
		ps, err := dt.ParseHostPathSegment(s, &dt.HostPathSegmentArgs{AllowDotSegments: true})
		checkParsed(t, s, ps, err, s, nil, nil)
	}
}

func TestHostPathParsers_ExpandTilde(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	tests := []struct {
		pathTest
		want string
	}{
		{pathTest: both("~/a/b.txt", nil), want: filepath.Join(home, "a", "b.txt")},
		{pathTest: both("~//a", nil), want: filepath.Join(home, "a")},
		{pathTest: pathTest{input: "~", wantFileErr: dt.ErrIsADirectory}, want: home},
		{pathTest: pathTest{input: "~/", wantFileErr: dt.ErrTrailingSeparator}, want: home},
		{pathTest: pathTest{input: "~/a/..", wantFileErr: dt.ErrDotSegment}, want: home},
		{pathTest: both("~/a\x00", dt.ErrControlCharacter)},
	}
	for _, tt := range tests {
		ep, err := dt.ParseHostEntryPath(tt.input, nil)
		checkParsed(t, tt.input, ep, err, tt.want, dt.ErrInvalidEntryPath, tt.wantErr)
		dp, err := dt.ParseHostDirPath(tt.input, nil)
		checkParsed(t, tt.input, dp, err, tt.want, dt.ErrInvalidDirPath, tt.wantErr)
		fp, err := dt.ParseHostFilepath(tt.input, nil)
		checkParsed(t, tt.input, fp, err, tt.want, dt.ErrInvalidFilepath, tt.wantFileErr)

		// The tilde types keep the "~", and take the same rules.
		kept := filepath.FromSlash(tt.input)
		te, err := dt.ParseTildeEntryPath(tt.input)
		checkParsed(t, tt.input, te, err, kept, dt.ErrInvalidTildeEntryPath, tt.wantErr)
		td, err := dt.ParseTildeDirPath(tt.input)
		checkParsed(t, tt.input, td, err, kept, dt.ErrInvalidTildeDirPath, tt.wantErr)
		tf, err := dt.ParseTildeFilepath(tt.input)
		checkParsed(t, tt.input, tf, err, kept, dt.ErrInvalidTildeFilepath, tt.wantFileErr)
	}
	for input, wantErr := range map[string]error{"": dt.ErrEmpty, "a": dt.ErrNotTildePath, "~a": dt.ErrNotTildePath, "/~": dt.ErrNotTildePath} {
		te, err := dt.ParseTildeEntryPath(input)
		checkParsed(t, input, te, err, "", dt.ErrInvalidTildeEntryPath, wantErr)
	}
}

func TestParseTildeEntryPath_WindowsRules(t *testing.T) {
	var wantErr error
	want := "~/a:b"
	if hostTarget() == windows {
		wantErr = dt.ErrInvalidCharacter
	}
	te, err := dt.ParseTildeEntryPath("~/a:b")
	checkParsed(t, "~/a:b", te, err, want, dt.ErrInvalidTildeEntryPath, wantErr)
}

func parseRelFilepathFor(target, s string) (dt.RelFilepath, error) {
	switch target {
	case linux:
		return dt.ParseLinuxRelFilepath(s, nil)
	case darwin:
		return dt.ParseDarwinRelFilepath(s, nil)
	}
	return dt.ParseWindowsRelFilepath(s, &dt.WindowsRelPathArgs{Build: pre11})
}

func parseRelDirPathFor(target, s string) (dt.RelDirPath, error) {
	switch target {
	case linux:
		return dt.ParseLinuxRelDirPath(s, nil)
	case darwin:
		return dt.ParseDarwinRelDirPath(s, nil)
	}
	return dt.ParseWindowsRelDirPath(s, &dt.WindowsRelPathArgs{Build: pre11})
}

func TestRelPathParsers(t *testing.T) {
	type relTest struct {
		input string
		want  string // the input when empty
		err   error
	}
	every := []relTest{
		{input: "a"},
		{input: "a/b.txt"},
		{input: "~/a"},
		{input: "..a"},
		{input: "", err: dt.ErrEmpty},
		{input: "/a", err: dt.ErrAbsolutePath},
		{input: "/", err: dt.ErrAbsolutePath},
		{input: "a/", err: dt.ErrTrailingSeparator},
		{input: "a//b", err: dt.ErrEmptySegment},
		{input: "./a", err: dt.ErrDotSegment},
		{input: "a/.", err: dt.ErrDotSegment},
		{input: "..", err: dt.ErrDotSegment},
		{input: "../a", err: dt.ErrDotSegment},
		{input: "a/../b", err: dt.ErrDotSegment},
		{input: "a/\x00", err: dt.ErrControlCharacter},
	}
	unix := []relTest{
		{input: `a\b`},
		{input: `a\..\..\x`},
		{input: `\a`},
		{input: `C:\a`},
		{input: "a/NUL"},
	}
	perOS := map[string][]relTest{
		linux:  append([]relTest{{input: "a/\xff"}}, unix...),
		darwin: append([]relTest{{input: "a/\xff", err: dt.ErrInvalidUTF8}}, unix...),
		windows: {
			{input: `a\b`, want: "a/b"},
			{input: `a\b/c`, want: "a/b/c"},
			{input: `a\..\..\x`, err: dt.ErrDotSegment},
			{input: `..\x`, err: dt.ErrDotSegment},
			{input: `\a`, err: dt.ErrAbsolutePath},
			{input: `\\s\h\a`, err: dt.ErrAbsolutePath},
			{input: `C:\a`, err: dt.ErrAbsolutePath},
			{input: `C:/a`, err: dt.ErrAbsolutePath},
			{input: `C:a`, err: dt.ErrDriveRelativePath},
			{input: `C:`, err: dt.ErrDriveRelativePath},
			{input: `a\`, err: dt.ErrTrailingSeparator},
			{input: `a\\b`, err: dt.ErrEmptySegment},
			{input: "a/NUL", err: dt.ErrReservedDeviceName},
			{input: "a/b:c", err: dt.ErrInvalidCharacter},
		},
	}
	for _, target := range allTargets {
		t.Run(target, func(t *testing.T) {
			for _, tt := range append(every, perOS[target]...) {
				want := tt.want
				if want == "" {
					want = tt.input
				}
				fp, err := parseRelFilepathFor(target, tt.input)
				checkParsed(t, tt.input, fp, err, want, dt.ErrInvalidRelFilepath, tt.err)
				dp, err := parseRelDirPathFor(target, tt.input)
				checkParsed(t, tt.input, dp, err, want, dt.ErrInvalidRelDirPath, tt.err)
			}
			fp, err := parseRelFilepathFor(target, ".")
			checkParsed(t, ".", fp, err, "", dt.ErrInvalidRelFilepath, dt.ErrDotSegment)
			dp, err := parseRelDirPathFor(target, ".")
			checkParsed(t, ".", dp, err, ".", nil, nil)
		})
	}
}

func TestFilenameParsers(t *testing.T) {
	tests := []struct {
		input   string
		linux   error
		darwin  error
		windows error
	}{
		{input: "file.txt"},
		{input: ".hidden"},
		{input: "", linux: dt.ErrEmpty, darwin: dt.ErrEmpty, windows: dt.ErrEmpty},
		{input: ".", linux: dt.ErrDotSegment, darwin: dt.ErrDotSegment, windows: dt.ErrDotSegment},
		{input: "..", linux: dt.ErrDotSegment, darwin: dt.ErrDotSegment, windows: dt.ErrDotSegment},
		{input: "a/b", linux: dt.ErrContainsSlash, darwin: dt.ErrContainsSlash, windows: dt.ErrInvalidCharacter},
		{input: `a\b`, windows: dt.ErrInvalidCharacter},
		{input: "a\xff", darwin: dt.ErrInvalidUTF8},
		{input: "a.", windows: dt.ErrTrailingPeriod},
		{input: "a ", windows: dt.ErrTrailingSpace},
		{input: "nul.txt", windows: dt.ErrReservedDeviceName},
		{input: strings.Repeat("x", 256), linux: dt.ErrTooLong, darwin: dt.ErrTooLong, windows: dt.ErrTooLong},
	}
	for _, tt := range tests {
		fn, err := dt.ParseLinuxFilename(tt.input, nil)
		checkParsed(t, tt.input, fn, err, tt.input, dt.ErrInvalidFilename, tt.linux)
		fn, err = dt.ParseDarwinFilename(tt.input, nil)
		checkParsed(t, tt.input, fn, err, tt.input, dt.ErrInvalidFilename, tt.darwin)
		fn, err = dt.ParseWindowsFilename(tt.input, &dt.WindowsFilenameArgs{Build: pre11})
		checkParsed(t, tt.input, fn, err, tt.input, dt.ErrInvalidFilename, tt.windows)
	}
	fn, err := dt.ParseWindowsFilename("nul.txt", &dt.WindowsFilenameArgs{Build: dt.Windows11OrLaterBuild})
	checkParsed(t, "nul.txt", fn, err, "nul.txt", nil, nil)
}
