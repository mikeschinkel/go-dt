package test

import (
	"errors"
	"runtime"
	"strings"
	"testing"

	"github.com/mikeschinkel/go-dt"
)

// pathSegmentTest is one input to a per-OS path segment parser. A nil wantErr
// means the parser accepts the input.
type pathSegmentTest struct {
	name    string
	input   string
	wantErr error
}

// checkPathSegment fails t unless a parser's result for tt is what tt wants:
// the input unchanged, or an empty segment with an error wrapping both
// ErrInvalidPathSegment and tt.wantErr.
func checkPathSegment(t *testing.T, tt pathSegmentTest, ps dt.PathSegment, err error) {
	t.Helper()
	if tt.wantErr == nil {
		if err != nil {
			t.Fatalf("input %q: unexpected error: %v", tt.input, err)
		}
		if string(ps) != tt.input {
			t.Errorf("input %q: got %q, want the input unchanged", tt.input, ps)
		}
		return
	}
	if ps != "" {
		t.Errorf("input %q: got %q, want an empty segment", tt.input, ps)
	}
	if !errors.Is(err, tt.wantErr) {
		t.Errorf("input %q: error %v does not wrap %q", tt.input, err, tt.wantErr)
	}
	if !errors.Is(err, dt.ErrInvalidPathSegment) {
		t.Errorf("input %q: error %v does not wrap ErrInvalidPathSegment", tt.input, err)
	}
}

func TestParseLinuxPathSegment(t *testing.T) {
	tests := []pathSegmentTest{
		{name: "Plain", input: "file.txt"},
		{name: "LeadingDot", input: ".hidden"},
		{name: "ThreeDots", input: "..."},
		{name: "WindowsReservedCharacters", input: `a<>:"\|?*b`},
		{name: "ControlCharacter", input: "a\nb"},
		{name: "TrailingSpace", input: "a "},
		{name: "TrailingPeriod", input: "a."},
		{name: "WindowsDeviceName", input: "NUL"},
		{name: "InvalidUTF8", input: "a\xff"},
		{name: "Empty", input: "", wantErr: dt.ErrEmpty},
		{name: "Dot", input: ".", wantErr: dt.ErrDotSegment},
		{name: "DotDot", input: "..", wantErr: dt.ErrDotSegment},
		{name: "Slash", input: "a/b", wantErr: dt.ErrContainsSlash},
		{name: "NUL", input: "a\x00b", wantErr: dt.ErrControlCharacter},
		{name: "ASCII255Bytes", input: strings.Repeat("a", 255)},
		{name: "ASCII256Bytes", input: strings.Repeat("a", 256), wantErr: dt.ErrTooLong},
		{name: "Accented254Bytes", input: strings.Repeat("é", 127)},
		{name: "Accented256Bytes", input: strings.Repeat("é", 128), wantErr: dt.ErrTooLong},
		{name: "Emoji252Bytes", input: strings.Repeat("😀", 63)},
		{name: "Emoji256Bytes", input: strings.Repeat("😀", 64), wantErr: dt.ErrTooLong},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ps, err := dt.ParseLinuxPathSegment(tt.input, nil)
			checkPathSegment(t, tt, ps, err)
		})
	}
}

func TestParseDarwinPathSegment(t *testing.T) {
	tests := []pathSegmentTest{
		{name: "Plain", input: "file.txt"},
		{name: "LeadingDot", input: ".hidden"},
		{name: "ThreeDots", input: "..."},
		{name: "WindowsReservedCharacters", input: `a<>:"\|?*b`},
		{name: "ControlCharacter", input: "a\nb"},
		{name: "TrailingSpace", input: "a "},
		{name: "TrailingPeriod", input: "a."},
		{name: "WindowsDeviceName", input: "NUL"},
		{name: "InvalidUTF8", input: "a\xff", wantErr: dt.ErrInvalidUTF8},
		{name: "Empty", input: "", wantErr: dt.ErrEmpty},
		{name: "Dot", input: ".", wantErr: dt.ErrDotSegment},
		{name: "DotDot", input: "..", wantErr: dt.ErrDotSegment},
		{name: "Slash", input: "a/b", wantErr: dt.ErrContainsSlash},
		{name: "NUL", input: "a\x00b", wantErr: dt.ErrControlCharacter},
		{name: "ASCII255Units", input: strings.Repeat("a", 255)},
		{name: "ASCII256Units", input: strings.Repeat("a", 256), wantErr: dt.ErrTooLong},
		{name: "Accented255Units", input: strings.Repeat("é", 255)},
		{name: "Accented256Units", input: strings.Repeat("é", 256), wantErr: dt.ErrTooLong},
		{name: "Emoji254Units", input: strings.Repeat("😀", 127)},
		{name: "Emoji256Units", input: strings.Repeat("😀", 128), wantErr: dt.ErrTooLong},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ps, err := dt.ParseDarwinPathSegment(tt.input, nil)
			checkPathSegment(t, tt, ps, err)
		})
	}
}

// TestParseWindowsPathSegment covers the rules that hold for every version of
// Windows, so each input runs against both builds.
func TestParseWindowsPathSegment(t *testing.T) {
	tests := []pathSegmentTest{
		{name: "Plain", input: "file.txt"},
		{name: "LeadingDot", input: ".hidden"},
		{name: "InteriorSpace", input: "a b"},
		{name: "InvalidUTF8", input: "a\xff"},
		{name: "Empty", input: "", wantErr: dt.ErrEmpty},
		{name: "Dot", input: ".", wantErr: dt.ErrDotSegment},
		{name: "DotDot", input: "..", wantErr: dt.ErrDotSegment},
		{name: "ThreeDots", input: "...", wantErr: dt.ErrTrailingPeriod},
		{name: "TrailingPeriod", input: "a.", wantErr: dt.ErrTrailingPeriod},
		{name: "TrailingSpace", input: "a ", wantErr: dt.ErrTrailingSpace},
		{name: "TrailingPeriodThenSpace", input: "a. ", wantErr: dt.ErrTrailingSpace},
		{name: "TrailingSpaceThenPeriod", input: "a .", wantErr: dt.ErrTrailingPeriod},
		{name: "NUL", input: "a\x00b", wantErr: dt.ErrControlCharacter},
		{name: "ControlCharacter", input: "a\x1fb", wantErr: dt.ErrControlCharacter},
		{name: "LessThan", input: "a<b", wantErr: dt.ErrInvalidCharacter},
		{name: "GreaterThan", input: "a>b", wantErr: dt.ErrInvalidCharacter},
		{name: "Colon", input: "a:b", wantErr: dt.ErrInvalidCharacter},
		{name: "DoubleQuote", input: `a"b`, wantErr: dt.ErrInvalidCharacter},
		{name: "Slash", input: "a/b", wantErr: dt.ErrInvalidCharacter},
		{name: "Backslash", input: `a\b`, wantErr: dt.ErrInvalidCharacter},
		{name: "Pipe", input: "a|b", wantErr: dt.ErrInvalidCharacter},
		{name: "QuestionMark", input: "a?b", wantErr: dt.ErrInvalidCharacter},
		{name: "Asterisk", input: "a*b", wantErr: dt.ErrInvalidCharacter},
		{name: "LowercaseDevice", input: "nul", wantErr: dt.ErrReservedDeviceName},
		{name: "MixedCaseConsole", input: "ConIn$", wantErr: dt.ErrReservedDeviceName},
		{name: "DeviceNamePrefix", input: "NULL"},
		{name: "COM0", input: "COM0"},
		{name: "COM10", input: "COM10"},
		{name: "SuperscriptFour", input: "COM⁴"},
		{name: "DotlessI", input: "conın$"},
		{name: "DeviceNameAsExtension", input: "file.nul"},
		{name: "ASCII255Units", input: strings.Repeat("a", 255)},
		{name: "ASCII256Units", input: strings.Repeat("a", 256), wantErr: dt.ErrTooLong},
		{name: "Accented255Units", input: strings.Repeat("é", 255)},
		{name: "Accented256Units", input: strings.Repeat("é", 256), wantErr: dt.ErrTooLong},
		{name: "Emoji254Units", input: strings.Repeat("😀", 127)},
		{name: "Emoji256Units", input: strings.Repeat("😀", 128), wantErr: dt.ErrTooLong},
	}
	for _, name := range windowsDeviceNames {
		tests = append(tests, pathSegmentTest{name: name, input: name, wantErr: dt.ErrReservedDeviceName})
	}
	for _, tt := range tests {
		t.Run(tt.name+"/Pre11", func(t *testing.T) {
			ps, err := dt.ParseWindowsPathSegment(tt.input, &dt.WindowsPathSegmentArgs{Build: dt.WindowsPre11Build})
			checkPathSegment(t, tt, ps, err)
		})
		t.Run(tt.name+"/11OrLater", func(t *testing.T) {
			ps, err := dt.ParseWindowsPathSegment(tt.input, &dt.WindowsPathSegmentArgs{Build: dt.Windows11OrLaterBuild})
			checkPathSegment(t, tt, ps, err)
		})
	}
}

// windowsDeviceNames is every name Windows reserves for a device.
var windowsDeviceNames = []string{
	"CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$",
	"COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9",
	"COM¹", "COM²", "COM³",
	"LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9",
	"LPT¹", "LPT²", "LPT³",
}

// TestParseWindowsPathSegment_DeviceNameWithExtension covers the one rule that
// depends on the version of Windows.
func TestParseWindowsPathSegment_DeviceNameWithExtension(t *testing.T) {
	for _, name := range windowsDeviceNames {
		for _, ext := range []string{".txt", ".tar.gz", " .txt"} {
			input := name + ext
			t.Run(input, func(t *testing.T) {
				ps, err := dt.ParseWindowsPathSegment(input, &dt.WindowsPathSegmentArgs{Build: dt.WindowsPre11Build})
				checkPathSegment(t, pathSegmentTest{input: input, wantErr: dt.ErrReservedDeviceName}, ps, err)

				ps, err = dt.ParseWindowsPathSegment(input, &dt.WindowsPathSegmentArgs{Build: dt.Windows11OrLaterBuild})
				checkPathSegment(t, pathSegmentTest{input: input}, ps, err)
			})
		}
	}
}

// TestParseWindowsPathSegment_BuildBoundary pins where the Windows 11 rule
// begins: its first build has it and the build before does not.
func TestParseWindowsPathSegment_BuildBoundary(t *testing.T) {
	ps, err := dt.ParseWindowsPathSegment("NUL.txt", &dt.WindowsPathSegmentArgs{Build: 21999})
	checkPathSegment(t, pathSegmentTest{input: "NUL.txt", wantErr: dt.ErrReservedDeviceName}, ps, err)

	ps, err = dt.ParseWindowsPathSegment("NUL.txt", &dt.WindowsPathSegmentArgs{Build: 22000})
	checkPathSegment(t, pathSegmentTest{input: "NUL.txt"}, ps, err)
}

// TestParseWindowsPathSegment_DefaultBuildOffWindows checks that an unset
// Build means the stricter rules when there is no running Windows to ask.
func TestParseWindowsPathSegment_DefaultBuildOffWindows(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("on Windows the default is the running version; see TestParseWindowsPathSegment_AgreesWithWindows")
	}
	want := pathSegmentTest{input: "NUL.txt", wantErr: dt.ErrReservedDeviceName}

	ps, err := dt.ParseWindowsPathSegment("NUL.txt", nil)
	checkPathSegment(t, want, ps, err)

	ps, err = dt.ParseWindowsPathSegment("NUL.txt", &dt.WindowsPathSegmentArgs{})
	checkPathSegment(t, want, ps, err)
}

func TestParsePathSegment_AllowDotSegments(t *testing.T) {
	tests := []pathSegmentTest{
		{name: "Dot", input: "."},
		{name: "DotDot", input: ".."},
		{name: "Empty", input: "", wantErr: dt.ErrEmpty},
	}
	for _, tt := range tests {
		t.Run("Linux/"+tt.name, func(t *testing.T) {
			ps, err := dt.ParseLinuxPathSegment(tt.input, &dt.LinuxPathSegmentArgs{AllowDotSegments: true})
			checkPathSegment(t, tt, ps, err)
		})
		t.Run("Darwin/"+tt.name, func(t *testing.T) {
			ps, err := dt.ParseDarwinPathSegment(tt.input, &dt.DarwinPathSegmentArgs{AllowDotSegments: true})
			checkPathSegment(t, tt, ps, err)
		})
		t.Run("Windows/"+tt.name, func(t *testing.T) {
			ps, err := dt.ParseWindowsPathSegment(tt.input, &dt.WindowsPathSegmentArgs{AllowDotSegments: true})
			checkPathSegment(t, tt, ps, err)
		})
	}
	t.Run("Windows/ThreeDots", func(t *testing.T) {
		ps, err := dt.ParseWindowsPathSegment("...", &dt.WindowsPathSegmentArgs{AllowDotSegments: true})
		checkPathSegment(t, pathSegmentTest{input: "...", wantErr: dt.ErrTrailingPeriod}, ps, err)
	})
}
