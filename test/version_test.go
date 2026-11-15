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
		numbers []int
		suffix  string
	}{
		{input: "1", numbers: []int{1}},
		{input: "1.2", numbers: []int{1, 2}},
		{input: "1.2.3", numbers: []int{1, 2, 3}},
		{input: "v1.2.3", numbers: []int{1, 2, 3}},
		{input: "1.8.5.6", numbers: []int{1, 8, 5, 6}},
		{input: "01.002.3", numbers: []int{1, 2, 3}},
		{input: "2.45.1.windows.1", numbers: []int{2, 45, 1}, suffix: ".windows.1"},
		{input: "2.50.1 (Apple Git-155)", numbers: []int{2, 50, 1}, suffix: " (Apple Git-155)"},
		{input: "1.0rc1", numbers: []int{1, 0}, suffix: "rc1"},
		{input: "1.0-rc1", numbers: []int{1, 0}, suffix: "-rc1"},
		{input: "1.0.rc1", numbers: []int{1, 0}, suffix: ".rc1"},
		{input: "1.RC1", numbers: []int{1}, suffix: ".RC1"},
		{input: "1.2.beta", numbers: []int{1, 2}, suffix: ".beta"},
		{input: "1.0.dev3", numbers: []int{1, 0}, suffix: ".dev3"},
		{input: "1.2x", numbers: []int{1, 2}, suffix: "x"},
		{input: "1.2.3-SNAPSHOT", numbers: []int{1, 2, 3}, suffix: "-SNAPSHOT"},
		{input: "v1.0.0-alpha+beta", numbers: []int{1, 0, 0}, suffix: "-alpha+beta"},
		{input: "1.2.3.4.5.x", numbers: []int{1, 2, 3, 4, 5}, suffix: ".x"},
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
	tooBig := "99999999999999999999"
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
		{input: "1.2 ", fault: dt.ErrSurroundingWhitespace},
		{input: "1.2\xff", fault: dt.ErrInvalidUTF8},
		{input: "latest", fault: dt.ErrInvalidMajorVersion},
		{input: "r1234", fault: dt.ErrInvalidMajorVersion},
		{input: "v", fault: dt.ErrInvalidMajorVersion},
		{input: "V1.2", fault: dt.ErrInvalidMajorVersion},
		{input: "vv1", fault: dt.ErrInvalidMajorVersion},
		{input: ".1", fault: dt.ErrInvalidMajorVersion},
		{input: "1.x", fault: dt.ErrInvalidMinorVersion},
		{input: "1.x.7", fault: dt.ErrInvalidMinorVersion},
		{input: "1.", fault: dt.ErrInvalidMinorVersion},
		{input: "1..2", fault: dt.ErrInvalidMinorVersion},
		{input: "1.alpine", fault: dt.ErrInvalidMinorVersion},
		{input: "1.2.x", fault: dt.ErrInvalidPatchVersion},
		{input: "1.2.", fault: dt.ErrInvalidPatchVersion},
		{input: "1.0.post1", fault: dt.ErrInvalidPatchVersion},
		{input: tooBig, fault: dt.ErrInvalidMajorVersion, rangeErr: true},
		{input: "1." + tooBig, fault: dt.ErrInvalidMinorVersion, rangeErr: true},
		{input: "1.2." + tooBig, fault: dt.ErrInvalidPatchVersion, rangeErr: true},
		{input: "1.2.3." + tooBig, fault: dt.ErrInvalidVersion, rangeErr: true},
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
			if bad.Major() != 0 || bad.Minor() != 0 || bad.Patch() != 0 || bad.Numbers() != nil || bad.Suffix() != "" {
				t.Errorf("an invalid Version's accessors must return zero values")
			}
		})
	}
}

func TestVersionCompare(t *testing.T) {
	// Each row's versions sort strictly ascending.
	ascending := [][]string{
		{"1", "1.0.1", "1.1", "1.2", "1.10", "2"},
		{"1.0.dev1", "1.0a1", "1.0b1", "1.0pre1", "1.0rc1", "1.0-SNAPSHOT", "1.0"},
		{"1.0-dev", "1.0-alpha", "1.0-beta", "1.0-preview", "1.0-rc", "1.0-zzz", "1.0"},
		{"1.0rc2", "1.0rc10"},
		{"1.0-rc.2", "1.0-rc.10"},
		{"1.0a1", "1.0a2", "1.0b1"},
		{"1.0-foo.2", "1.0-foo.10", "1.0-foo.a"},
		{"1.0-foo", "1.0-foo.1"},
		{"1.8.5.6", "1.8.5.7", "1.8.6"},
		{"2.45.1", "2.45.2.windows.1"},
	}
	for _, row := range ascending {
		for i := range row {
			for j := range row {
				a, b := dt.Version(row[i]), dt.Version(row[j])
				if got, want := a.Compare(b), cmpInt(i, j); got != want {
					t.Errorf("Version(%q).Compare(%q) = %d; want %d", a, b, got, want)
				}
			}
		}
	}

	equal := [][2]string{
		{"1.2", "1.2.0"},
		{"1", "1.0.0.0"},
		{"v1.2.3", "1.2.3"},
		{"01.2", "1.2"},
		{"2.50.1 (Apple Git-155)", "2.50.1"},
		{"2.45.1.windows.1", "2.45.1"},
		{"1.0a1", "1.0-alpha.1"},
		{"1.0c1", "1.0RC1"},
		{"1.0-rc", "1.0rc0"},
		{"1.0pre2", "1.0.preview2"},
		{"1.0-1", "1.0"},
		{"1.0+local.7", "1.0"},
		{"1.0-foo+build.1", "1.0-foo+build.2"},
		{"bogus", "0"},
	}
	for _, pair := range equal {
		a, b := dt.Version(pair[0]), dt.Version(pair[1])
		if got := a.Compare(b); got != 0 {
			t.Errorf("Version(%q).Compare(%q) = %d; want 0", a, b, got)
		}
		if got := b.Compare(a); got != 0 {
			t.Errorf("Version(%q).Compare(%q) = %d; want 0", b, a, got)
		}
	}
}

func TestVersionCompareFunc(t *testing.T) {
	var gotA, gotB string
	fn := func(a, b string) int {
		gotA, gotB = a, b
		return 42
	}
	c := dt.Version("1.2.3-x").CompareFunc("1.2.3.0 y", fn)
	if c != 42 || gotA != "-x" || gotB != " y" {
		t.Errorf("CompareFunc = %d with (%q, %q); want 42 with (\"-x\", \" y\")", c, gotA, gotB)
	}
	called := false
	c = dt.Version("1.2").CompareFunc("1.3", func(a, b string) int {
		called = true
		return 0
	})
	if c != -1 || called {
		t.Errorf("CompareFunc = %d, called = %v; want -1 without calling fn", c, called)
	}
}

func TestVersionToSemVer(t *testing.T) {
	sv, err := dt.Version("v1.2.3-rc.1").ToSemVer()
	if err != nil || sv != "v1.2.3-rc.1" {
		t.Errorf("ToSemVer() = %q, %v; want \"v1.2.3-rc.1\", nil", sv, err)
	}
	sv, err = dt.Version("1.2").ToSemVer()
	if sv != "" || !errors.Is(err, dt.ErrInvalidSemVer) || !errors.Is(err, dt.ErrInvalidPatchVersion) {
		t.Errorf("ToSemVer() = %q, %v; want ErrInvalidSemVer and ErrInvalidPatchVersion", sv, err)
	}
}

func TestParseVersionLabel(t *testing.T) {
	for _, s := range []string{"latest", "r1234", "nightly build", "1.2.3", "版本"} {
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

func TestVersionLabelCompareFunc(t *testing.T) {
	// Subversion revisions order by their number, which the caller knows.
	byRevision := func(a, b dt.VersionLabel) int {
		an, _ := strconv.Atoi(strings.TrimPrefix(string(a), "r"))
		bn, _ := strconv.Atoi(strings.TrimPrefix(string(b), "r"))
		return cmpInt(an, bn)
	}
	if c := dt.VersionLabel("r99").CompareFunc("r100", byRevision); c != -1 {
		t.Errorf("CompareFunc(r99, r100) = %d; want -1", c)
	}
	if c := dt.VersionLabel("r100").CompareFunc("r99", byRevision); c != 1 {
		t.Errorf("CompareFunc(r100, r99) = %d; want 1", c)
	}
}

// TestVersionWidening checks that every valid SemVer is a valid Version and
// every valid Version a valid VersionLabel, so the plain type conversions
// SemVer -> Version -> VersionLabel never produce an invalid value.
func TestVersionWidening(t *testing.T) {
	semvers := slices.Concat(semVerSpecValid, []string{"v1.2.3", "v0.0.0-0+0"})
	for _, s := range semvers {
		sv, err := dt.ParseSemVer(s, nil)
		if err != nil {
			continue
		}
		if err := dt.Version(sv).Validate(); err != nil {
			t.Errorf("SemVer %q is not a valid Version: %v", s, err)
		}
	}
	versions := []string{"1", "v1.2", "2.50.1 (Apple Git-155)", "2.45.1.windows.1", "1.0rc1", "1.2.3-x y"}
	for _, s := range versions {
		v, err := dt.ParseVersion(s, nil)
		if err != nil {
			t.Fatalf("ParseVersion(%q) error = %v", s, err)
		}
		if err := dt.VersionLabel(v).Validate(); err != nil {
			t.Errorf("Version %q is not a valid VersionLabel: %v", s, err)
		}
	}
}

// FuzzVersionWidening checks the widening property on arbitrary text.
func FuzzVersionWidening(f *testing.F) {
	for _, s := range semVerSpecValid {
		f.Add(s)
	}
	for _, s := range semVerSpecInvalid {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		if dt.SemVer(s).Valid() && !dt.Version(s).Valid() {
			t.Errorf("SemVer %q is not a valid Version: %v", s, dt.Version(s).Validate())
		}
		if dt.Version(s).Valid() && !dt.VersionLabel(s).Valid() {
			t.Errorf("Version %q is not a valid VersionLabel: %v", s, dt.VersionLabel(s).Validate())
		}
	})
}

func TestVersionErrKV(t *testing.T) {
	checkErrKV(t, dt.Version("1.2").ErrKV(), "version")
	checkErrKV(t, dt.SemVer("1.2.3").ErrKV(), "semver")
	checkErrKV(t, dt.VersionLabel("latest").ErrKV(), "version_label")
}

// cmpInt returns -1, 0 or +1 as a is less than, equal to or greater than b.
func cmpInt(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}
