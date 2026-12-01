package test

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/mikeschinkel/go-dt"
)

func TestParseVersionValid(t *testing.T) {
	tests := []struct {
		input   string
		epoch   int
		numbers []int
		suffix  string
	}{
		{input: "1", numbers: []int{1}},
		{input: "1.2", numbers: []int{1, 2}},
		{input: "1.2.3", numbers: []int{1, 2, 3}},
		{input: "v1.2.3", numbers: []int{1, 2, 3}},
		{input: "v1.0.0-rc.1+build.5", numbers: []int{1, 0, 0}, suffix: "-rc.1+build.5"},
		{input: "1!2.0", epoch: 1, numbers: []int{2, 0}},
		{input: "1:2.30-1", epoch: 1, numbers: []int{2, 30}, suffix: "-1"},
		{input: "2:8.2.2637-20.el9", epoch: 2, numbers: []int{8, 2, 2637}, suffix: "-20.el9"},
		{input: "2.50.1 (Apple Git-155)", numbers: []int{2, 50, 1}, suffix: " (Apple Git-155)"},
		{input: "2.45.1.windows.1", numbers: []int{2, 45, 1}, suffix: ".windows.1"},
		{input: "1.8.5.6", numbers: []int{1, 8, 5, 6}},
		{input: "1.1.1w", numbers: []int{1, 1, 1}, suffix: "w"},
		{input: "17.0.2+8", numbers: []int{17, 0, 2}, suffix: "+8"},
		{input: "2024.10", numbers: []int{2024, 10}},
		{input: "20240203", numbers: []int{20240203}},
		{input: "5.1.8-6.el9.x86_64", numbers: []int{5, 1, 8}, suffix: "-6.el9.x86_64"},
		{input: "01.2", numbers: []int{1, 2}},
		{input: "1.0rc1", numbers: []int{1, 0}, suffix: "rc1"},
		{input: "1.2x", numbers: []int{1, 2}, suffix: "x"},
		{input: "1.0.post1", numbers: []int{1, 0}, suffix: ".post1"},
		{input: "1.", numbers: []int{1}, suffix: "."},
		{input: "2147483647", numbers: []int{2147483647}},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			v, err := dt.ParseVersion(tt.input, nil)
			if err != nil {
				t.Fatalf("ParseVersion(%q) error = %v", tt.input, err)
			}
			if string(v) != tt.input {
				t.Errorf("ParseVersion(%q) = %q; want the text as given", tt.input, v)
			}
			if !v.Valid() || v.Validate() != nil {
				t.Errorf("Valid() = false for %q", v)
			}
			if got := v.Epoch(); got != tt.epoch {
				t.Errorf("Epoch() = %d; want %d", got, tt.epoch)
			}
			if got := v.Numbers(); !slices.Equal(got, tt.numbers) {
				t.Errorf("Numbers() = %v; want %v", got, tt.numbers)
			}
			if got := v.Suffix(); got != tt.suffix {
				t.Errorf("Suffix() = %q; want %q", got, tt.suffix)
			}
			want := append(slices.Clone(tt.numbers), 0, 0, 0)
			if v.Major() != want[0] || v.Minor() != want[1] || v.Patch() != want[2] {
				t.Errorf("Major/Minor/Patch = %d/%d/%d; want %d/%d/%d",
					v.Major(), v.Minor(), v.Patch(), want[0], want[1], want[2])
			}
		})
	}
}

func TestParseVersionInvalid(t *testing.T) {
	tooBig := "2147483648"
	tests := []struct {
		input string
		fault error
		// rangeErr is true when the error must also wrap strconv.ErrRange.
		rangeErr bool
	}{
		{input: "", fault: dt.ErrEmpty},
		{input: "1.2\x00", fault: dt.ErrControlCharacter},
		{input: "1.2\n", fault: dt.ErrControlCharacter},
		{input: "1.2\u0085", fault: dt.ErrControlCharacter},
		{input: " 1.2", fault: dt.ErrSurroundingWhitespace},
		{input: "1.2 ", fault: dt.ErrSurroundingWhitespace},
		{input: "1.2　", fault: dt.ErrSurroundingWhitespace},
		{input: "1.2\xff", fault: dt.ErrInvalidUTF8},
		{input: "latest", fault: dt.ErrMissingLeadingDigit},
		{input: "r1234", fault: dt.ErrMissingLeadingDigit},
		{input: "v", fault: dt.ErrMissingLeadingDigit},
		{input: "V1.0", fault: dt.ErrMissingLeadingDigit},
		{input: "vv1", fault: dt.ErrMissingLeadingDigit},
		{input: ".1", fault: dt.ErrMissingLeadingDigit},
		{input: "1:", fault: dt.ErrMissingLeadingDigit},
		{input: "1!x", fault: dt.ErrMissingLeadingDigit},
		{input: "1.x", fault: dt.ErrVersionWildcard},
		{input: "1.2.x", fault: dt.ErrVersionWildcard},
		{input: "1.2.X", fault: dt.ErrVersionWildcard},
		{input: "1.x.7", fault: dt.ErrVersionWildcard},
		{input: "1.2.*", fault: dt.ErrVersionWildcard},
		{input: "2.x-dev", fault: dt.ErrVersionWildcard},
		{input: "1:2.x", fault: dt.ErrVersionWildcard},
		{input: tooBig, fault: dt.ErrNumberTooLarge, rangeErr: true},
		{input: "1." + tooBig, fault: dt.ErrNumberTooLarge, rangeErr: true},
		{input: "1.2.3." + tooBig, fault: dt.ErrNumberTooLarge, rangeErr: true},
		{input: "20240115123045.1", fault: dt.ErrNumberTooLarge, rangeErr: true},
		{input: tooBig + ":1.0", fault: dt.ErrNumberTooLarge, rangeErr: true},
	}
	for _, tt := range tests {
		t.Run(strconv.Quote(tt.input), func(t *testing.T) {
			v, err := dt.ParseVersion(tt.input, &dt.ParseVersionArgs{})
			if v != "" {
				t.Errorf("ParseVersion(%q) = %q; want \"\"", tt.input, v)
			}
			if !errors.Is(err, dt.ErrInvalidVersion) || !errors.Is(err, tt.fault) {
				t.Fatalf("ParseVersion(%q) error = %v; want ErrInvalidVersion and %v", tt.input, err, tt.fault)
			}
			if tt.rangeErr && !errors.Is(err, strconv.ErrRange) {
				t.Errorf("ParseVersion(%q) error = %v; want strconv.ErrRange", tt.input, err)
			}
			if !strings.Contains(err.Error(), "input") {
				t.Errorf("ParseVersion(%q) error = %v; want the input in its metadata", tt.input, err)
			}
			bad := dt.Version(tt.input)
			if bad.Valid() || !errors.Is(bad.Validate(), tt.fault) {
				t.Errorf("Validate() = %v; want %v", bad.Validate(), tt.fault)
			}
			if bad.Epoch() != 0 || bad.Major() != 0 || bad.Minor() != 0 || bad.Patch() != 0 ||
				bad.Numbers() != nil || bad.Suffix() != "" {
				t.Errorf("an invalid Version's methods must return zero values")
			}
		})
	}
}

func TestParseVersionLabel(t *testing.T) {
	for _, s := range []string{"latest", "stable", "go1.22", "r1234", "nightly build", "1.2.x", "版本"} {
		l, err := dt.ParseVersionLabel(s, nil)
		if err != nil || string(l) != s || !l.Valid() {
			t.Errorf("ParseVersionLabel(%q) = %q, %v; want it as given", s, l, err)
		}
	}
	invalid := []struct {
		input string
		fault error
	}{
		{input: "", fault: dt.ErrEmpty},
		{input: "a\x7fb", fault: dt.ErrControlCharacter},
		{input: "\tlatest", fault: dt.ErrControlCharacter},
		{input: "latest ", fault: dt.ErrSurroundingWhitespace},
		{input: "　latest", fault: dt.ErrSurroundingWhitespace},
		{input: "\xc3", fault: dt.ErrInvalidUTF8},
	}
	for _, tt := range invalid {
		l, err := dt.ParseVersionLabel(tt.input, &dt.ParseVersionLabelArgs{})
		if l != "" || !errors.Is(err, dt.ErrInvalidVersionLabel) || !errors.Is(err, tt.fault) {
			t.Errorf("ParseVersionLabel(%q) = %q, %v; want ErrInvalidVersionLabel and %v", tt.input, l, err, tt.fault)
		}
		if dt.VersionLabel(tt.input).Valid() {
			t.Errorf("VersionLabel(%q).Valid() = true", tt.input)
		}
	}
}

// TestVersionWidening checks that every valid Version is a valid
// VersionLabel, so the plain type conversion Version -> VersionLabel never
// produces an invalid value.
func TestVersionWidening(t *testing.T) {
	for _, s := range versionWideningSeeds {
		v, err := dt.ParseVersion(s, nil)
		if err != nil {
			t.Fatalf("ParseVersion(%q) error = %v", s, err)
		}
		if err := dt.VersionLabel(v).Validate(); err != nil {
			t.Errorf("Version %q is not a valid VersionLabel: %v", s, err)
		}
	}
}

// versionWideningSeeds are valid Versions that seed the widening checks.
var versionWideningSeeds = []string{
	"1", "v1.2", "1!2.0", "1:2.30-1", "2.50.1 (Apple Git-155)",
	"2.45.1.windows.1", "1.0rc1", "1.2.3-x y", "17.0.2+8",
}

// FuzzVersionWidening checks the widening property on arbitrary text.
func FuzzVersionWidening(f *testing.F) {
	for _, s := range versionWideningSeeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if dt.Version(s).Valid() && !dt.VersionLabel(s).Valid() {
			t.Errorf("Version %q is not a valid VersionLabel: %v", s, dt.VersionLabel(s).Validate())
		}
	})
}

func TestVersionErrKV(t *testing.T) {
	checkErrKV(t, dt.Version("1.2").ErrKV(), "version")
	checkErrKV(t, dt.VersionLabel("latest").ErrKV(), "version_label")
}
