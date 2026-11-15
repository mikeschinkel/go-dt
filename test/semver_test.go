package test

import (
	"errors"
	"slices"
	"strconv"
	"testing"

	"github.com/mikeschinkel/go-dt"
)

// semVerSpecValid holds the valid examples from semver.org's regular
// expression test set (https://regex101.com/r/Ly7O1x/3/), less the one whose
// numbers are too large for an int; see TestParseSemVerTooLarge.
var semVerSpecValid = []string{
	"0.0.4",
	"1.2.3",
	"10.20.30",
	"1.1.2-prerelease+meta",
	"1.1.2+meta",
	"1.1.2+meta-valid",
	"1.0.0-alpha",
	"1.0.0-beta",
	"1.0.0-alpha.beta",
	"1.0.0-alpha.beta.1",
	"1.0.0-alpha.1",
	"1.0.0-alpha0.valid",
	"1.0.0-alpha.0valid",
	"1.0.0-alpha-a.b-c-somethinglong+build.1-aef.1-its-okay",
	"1.0.0-rc.1+build.1",
	"2.0.0-rc.1+build.123",
	"1.2.3-beta",
	"10.2.3-DEV-SNAPSHOT",
	"1.2.3-SNAPSHOT-123",
	"1.0.0",
	"2.0.0",
	"1.1.7",
	"2.0.0+build.1848",
	"2.0.1-alpha.1227",
	"1.0.0-alpha+beta",
	"1.2.3----RC-SNAPSHOT.12.9.1--.12+788",
	"1.2.3----R-S.12.9.1--.12+meta",
	"1.2.3----RC-SNAPSHOT.12.9.1--.12",
	"1.0.0+0.build.1-rc.10000aaa-kk-0.1",
	"1.0.0-0A.is.legal",
}

// semVerSpecInvalid holds the invalid examples from the same test set.
var semVerSpecInvalid = []string{
	"1",
	"1.2",
	"1.2.3-0123",
	"1.2.3-0123.0123",
	"1.1.2+.123",
	"+invalid",
	"-invalid",
	"-invalid+invalid",
	"-invalid.01",
	"alpha",
	"alpha.beta",
	"alpha.beta.1",
	"alpha.1",
	"alpha+beta",
	"alpha_beta",
	"alpha.",
	"alpha..",
	"beta",
	"1.0.0-alpha_beta",
	"-alpha.",
	"1.0.0-alpha..",
	"1.0.0-alpha..1",
	"1.0.0-alpha...1",
	"1.0.0-alpha....1",
	"1.0.0-alpha.....1",
	"1.0.0-alpha......1",
	"1.0.0-alpha.......1",
	"01.1.1",
	"1.01.1",
	"1.1.01",
	"1.2.3.DEV",
	"1.2-SNAPSHOT",
	"1.2.31.2.3----RC-SNAPSHOT.12.09.1--..12+788",
	"1.2-RC-SNAPSHOT",
	"-1.0.3-gamma+b7718",
	"+justmeta",
	"9.8.7+meta+meta",
	"9.8.7-whatever+meta+meta",
	"99999999999999999999999.999999999999999999.99999999999999999----RC-SNAPSHOT.12.09.1--------------------------------..12",
}

func TestParseSemVerSpecExamples(t *testing.T) {
	for _, s := range semVerSpecValid {
		for _, in := range []string{s, "v" + s} {
			sv, err := dt.ParseSemVer(in, nil)
			if err != nil || string(sv) != in || !sv.Valid() {
				t.Errorf("ParseSemVer(%q) = %q, %v; want it as given", in, sv, err)
			}
		}
	}
	for _, s := range semVerSpecInvalid {
		sv, err := dt.ParseSemVer(s, &dt.ParseSemVerArgs{})
		if sv != "" || !errors.Is(err, dt.ErrInvalidSemVer) {
			t.Errorf("ParseSemVer(%q) = %q, %v; want ErrInvalidSemVer", s, sv, err)
		}
		if dt.SemVer(s).Valid() {
			t.Errorf("SemVer(%q).Valid() = true", s)
		}
	}
}

func TestParseSemVerFaults(t *testing.T) {
	tests := []struct {
		input  string
		faults []error
	}{
		{input: "", faults: []error{dt.ErrEmpty}},
		{input: "v", faults: []error{dt.ErrInvalidMajorVersion}},
		{input: "x.2.3", faults: []error{dt.ErrInvalidMajorVersion}},
		{input: "V1.2.3", faults: []error{dt.ErrInvalidMajorVersion}},
		{input: "1", faults: []error{dt.ErrInvalidMinorVersion}},
		{input: "1.x.3", faults: []error{dt.ErrInvalidMinorVersion}},
		{input: "1.2", faults: []error{dt.ErrInvalidPatchVersion}},
		{input: "1.2-rc.1", faults: []error{dt.ErrInvalidPatchVersion}},
		{input: "1.2.3.4", faults: []error{dt.ErrInvalidPatchVersion}},
		{input: "1.2.3 ", faults: []error{dt.ErrInvalidPatchVersion}},
		{input: "01.2.3", faults: []error{dt.ErrInvalidMajorVersion, dt.ErrLeadingZero}},
		{input: "1.02.3", faults: []error{dt.ErrInvalidMinorVersion, dt.ErrLeadingZero}},
		{input: "1.2.03", faults: []error{dt.ErrInvalidPatchVersion, dt.ErrLeadingZero}},
		{input: "1.2.3-", faults: []error{dt.ErrInvalidPreRelease}},
		{input: "1.2.3-a..b", faults: []error{dt.ErrInvalidPreRelease}},
		{input: "1.2.3-a_b", faults: []error{dt.ErrInvalidPreRelease}},
		{input: "1.2.3-é", faults: []error{dt.ErrInvalidPreRelease}},
		{input: "1.2.3-rc.01", faults: []error{dt.ErrInvalidPreRelease, dt.ErrLeadingZero}},
		{input: "1.2.3+", faults: []error{dt.ErrInvalidBuildMetadata}},
		{input: "1.2.3+a+b", faults: []error{dt.ErrInvalidBuildMetadata}},
		{input: "1.2.3-rc+a..b", faults: []error{dt.ErrInvalidBuildMetadata}},
	}
	for _, tt := range tests {
		t.Run(strconv.Quote(tt.input), func(t *testing.T) {
			_, err := dt.ParseSemVer(tt.input, nil)
			if !errors.Is(err, dt.ErrInvalidSemVer) {
				t.Fatalf("ParseSemVer(%q) error = %v; want ErrInvalidSemVer", tt.input, err)
			}
			for _, fault := range tt.faults {
				if !errors.Is(err, fault) {
					t.Errorf("ParseSemVer(%q) error = %v; want %v", tt.input, err, fault)
				}
			}
		})
	}
	// Build metadata may have leading zeros (SemVer 2.0.0 section 10).
	if _, err := dt.ParseSemVer("1.2.3+001", nil); err != nil {
		t.Errorf("ParseSemVer(\"1.2.3+001\") error = %v; want nil", err)
	}
}

// TestParseSemVerTooLarge checks that numbers SemVer allows but an int cannot
// hold fail with the part's sentinel and strconv.ErrRange.
func TestParseSemVerTooLarge(t *testing.T) {
	_, err := dt.ParseSemVer("99999999999999999999999.999999999999999999.99999999999999999", nil)
	if !errors.Is(err, dt.ErrInvalidSemVer) || !errors.Is(err, dt.ErrInvalidMajorVersion) || !errors.Is(err, strconv.ErrRange) {
		t.Errorf("error = %v; want ErrInvalidSemVer, ErrInvalidMajorVersion and strconv.ErrRange", err)
	}
	// A huge pre-release number is text, not an int, so it parses and compares.
	a := dt.SemVer("1.0.0-rc.99999999999999999999")
	b := dt.SemVer("1.0.0-rc.100000000000000000000")
	if !a.Valid() || a.Compare(b) != -1 {
		t.Errorf("%q.Compare(%q) = %d (valid %v); want -1", a, b, a.Compare(b), a.Valid())
	}
}

func TestSemVerAccessors(t *testing.T) {
	sv := dt.SemVer("v1.22.333-rc.1+build.5")
	if sv.Major() != 1 || sv.Minor() != 22 || sv.Patch() != 333 {
		t.Errorf("Major/Minor/Patch = %d/%d/%d; want 1/22/333", sv.Major(), sv.Minor(), sv.Patch())
	}
	if got := sv.Numbers(); !slices.Equal(got, []int{1, 22, 333}) {
		t.Errorf("Numbers() = %v; want [1 22 333]", got)
	}
	if sv.PreRelease() != "rc.1" || sv.BuildMetadata() != "build.5" || !sv.HasVPrefix() {
		t.Errorf("PreRelease/BuildMetadata/HasVPrefix = %q/%q/%v; want rc.1/build.5/true",
			sv.PreRelease(), sv.BuildMetadata(), sv.HasVPrefix())
	}
	plain := dt.SemVer("1.2.3")
	if plain.PreRelease() != "" || plain.BuildMetadata() != "" || plain.HasVPrefix() {
		t.Errorf("1.2.3: PreRelease/BuildMetadata/HasVPrefix = %q/%q/%v; want \"\"/\"\"/false",
			plain.PreRelease(), plain.BuildMetadata(), plain.HasVPrefix())
	}
	bad := dt.SemVer("1.2")
	if bad.Major() != 0 || bad.Numbers() != nil || bad.PreRelease() != "" || bad.Validate() == nil {
		t.Errorf("an invalid SemVer's accessors must return zero values")
	}
}

func TestSemVerCompare(t *testing.T) {
	// SemVer 2.0.0 section 11's own example, ascending.
	ascending := []dt.SemVer{
		"1.0.0-alpha",
		"1.0.0-alpha.1",
		"1.0.0-alpha.beta",
		"1.0.0-beta",
		"1.0.0-beta.2",
		"1.0.0-beta.11",
		"1.0.0-rc.1",
		"1.0.0",
		"1.0.1",
		"1.1.0",
		"2.0.0",
		"10.0.0",
	}
	for i := range ascending {
		for j := range ascending {
			if got, want := ascending[i].Compare(ascending[j]), cmpInt(i, j); got != want {
				t.Errorf("%q.Compare(%q) = %d; want %d", ascending[i], ascending[j], got, want)
			}
		}
	}
	equal := [][2]dt.SemVer{
		{"1.0.0+a", "1.0.0+b"},
		{"v1.0.0", "1.0.0"},
		{"1.0.0-rc.1+x", "1.0.0-rc.1"},
	}
	for _, pair := range equal {
		if c := pair[0].Compare(pair[1]); c != 0 {
			t.Errorf("%q.Compare(%q) = %d; want 0", pair[0], pair[1], c)
		}
	}
}

func TestSemVerCompareFunc(t *testing.T) {
	byBuild := func(a, b dt.SemVer) int {
		return cmpInt(len(a.BuildMetadata()), len(b.BuildMetadata()))
	}
	if c := dt.SemVer("1.0.0+a").CompareFunc("1.0.0+bb", byBuild); c != -1 {
		t.Errorf("CompareFunc on equal versions = %d; want fn's -1", c)
	}
	called := false
	c := dt.SemVer("1.0.0+zzz").CompareFunc("1.0.1+a", func(a, b dt.SemVer) int {
		called = true
		return 1
	})
	if c != -1 || called {
		t.Errorf("CompareFunc = %d, called = %v; want -1 without calling fn", c, called)
	}
}
