package test

import (
	"testing"

	"github.com/mikeschinkel/go-dt"
)

func TestURLSegments_Base(t *testing.T) {
	tests := []struct {
		name string
		uss  dt.URLSegments
		want dt.URLSegment
	}{
		{name: "last of several", uss: "api/v1/users", want: "users"},
		{name: "single", uss: "users", want: "users"},
		{name: "trailing slash", uss: "api/v1/", want: "v1"},
		{name: "backslash is not a separator", uss: `a\b`, want: `a\b`},
		{name: "backslash inside last segment", uss: `api/a\b`, want: `a\b`},
		{name: "empty", uss: "", want: "."},
		{name: "root", uss: "/", want: "/"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.uss.Base(); got != tt.want {
				t.Errorf("Base() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestURLSegment_Contains(t *testing.T) {
	us := dt.URLSegment("foo-bar")
	tests := []struct {
		name string
		got  bool
		want bool
	}{
		{name: "untyped constant", got: us.Contains("bar"), want: true},
		{name: "string variable", got: us.Contains(string("oo-b")), want: true},
		{name: "URLSegment", got: us.Contains(dt.URLSegment("bar")), want: true},
		{name: "URLSegments", got: us.Contains(dt.URLSegments("foo")), want: true},
		{name: "absent URLSegment", got: us.Contains(dt.URLSegment("baz")), want: false},
		{name: "URLSegments with slash", got: us.Contains(dt.URLSegments("foo/bar")), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("Contains() = %v, want %v", tt.got, tt.want)
			}
		})
	}
}

func TestURL_Join(t *testing.T) {
	base := dt.URL("https://x.com")
	segs := dt.URLSegments("api/v1")
	seg := dt.URLSegment("users")
	join := func(u dt.URL, err error) dt.URL {
		t.Helper()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		return u
	}
	tests := []struct {
		name string
		got  dt.URL
		want dt.URL
	}{
		{name: "Join mixes URLSegments and URLSegment", got: join(base.Join(segs, seg)), want: "https://x.com/api/v1/users"},
		{name: "Join3 mixes all three types", got: join(base.Join3(segs, seg, "123")), want: "https://x.com/api/v1/users/123"},
		{name: "Join4", got: join(base.Join4("a", seg, segs, "b")), want: "https://x.com/a/users/api/v1/b"},
		{name: "Join5", got: join(base.Join5("a", "b", "c", "d", "e")), want: "https://x.com/a/b/c/d/e"},
		{name: "StrictJoin one type", got: join(base.StrictJoin(seg, dt.URLSegment("123"))), want: "https://x.com/users/123"},
		{name: "JoinPath is StrictJoin", got: join(base.JoinPath(segs, dt.URLSegments("users"))), want: "https://x.com/api/v1/users"},
		{name: "StrictJoin single element", got: join(base.StrictJoin("a")), want: "https://x.com/a"},
		{name: "dot-dot resolved in path", got: join(dt.URL("https://x.com/a").JoinPath("../b")), want: "https://x.com/b"},
		{name: "dot-dot cannot climb above host", got: join(base.Join("..", "b")), want: "https://x.com/b"},
		{name: "backslash stays in segment", got: join(base.Join(`a\b`, "c")), want: `https://x.com/a%5Cb/c`},
		{name: "query kept", got: join(dt.URL("https://x.com/a?q=1").Join("b", "c")), want: "https://x.com/a/b/c?q=1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("got %q, want %q", tt.got, tt.want)
			}
		})
	}
}

func TestURLSegments_Join(t *testing.T) {
	segs := dt.URLSegments("api/v1")
	seg := dt.URLSegment("users")
	tests := []struct {
		name string
		got  dt.URLSegments
		want dt.URLSegments
	}{
		{name: "Join mixes types", got: segs.Join(seg, "123"), want: "api/v1/users/123"},
		{name: "Join3", got: segs.Join3(seg, dt.URLSegments("x/y"), "z"), want: "api/v1/users/x/y/z"},
		{name: "Join4", got: segs.Join4("a", "b", "c", "d"), want: "api/v1/a/b/c/d"},
		{name: "Join5", got: segs.Join5("a", "b", "c", "d", seg), want: "api/v1/a/b/c/d/users"},
		{name: "StrictJoin", got: segs.StrictJoin(seg, dt.URLSegment("123")), want: "api/v1/users/123"},
		{name: "JoinPath is StrictJoin", got: segs.JoinPath("a", "b"), want: "api/v1/a/b"},
		{name: "dot-dot resolved", got: segs.Join("..", "v2"), want: "api/v2"},
		{name: "backslash is not a separator", got: segs.Join(`a\b`, "c"), want: `api/v1/a\b/c`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("got %q, want %q", tt.got, tt.want)
			}
		})
	}
}

func TestURLJoinFuncs(t *testing.T) {
	join := func(u dt.URL, err error) dt.URL {
		t.Helper()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		return u
	}
	tests := []struct {
		name string
		got  dt.URL
		want dt.URL
	}{
		{name: "URLJoin keeps scheme", got: join(dt.URLJoin("https://x.com", "a")), want: "https://x.com/a"},
		{name: "URLJoin URL base", got: join(dt.URLJoin(dt.URL("https://x.com"), dt.URLSegment("a"))), want: "https://x.com/a"},
		{name: "URLJoin3 mixes types", got: join(dt.URLJoin3(dt.URL("https://x.com"), dt.URLSegments("api/v1"), dt.URLSegment("users"))), want: "https://x.com/api/v1/users"},
		{name: "URLJoin4", got: join(dt.URLJoin4("https://x.com", "a", "b", "c")), want: "https://x.com/a/b/c"},
		{name: "URLJoin5", got: join(dt.URLJoin5("https://x.com/a", "..", "b", "c", "d")), want: "https://x.com/b/c/d"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("got %q, want %q", tt.got, tt.want)
			}
		})
	}
}

func TestURLSegmentsJoinFuncs(t *testing.T) {
	tests := []struct {
		name string
		got  dt.URLSegments
		want dt.URLSegments
	}{
		{name: "URLSegmentsJoin strings", got: dt.URLSegmentsJoin("org", "repo"), want: "org/repo"},
		{name: "URLSegmentsJoin mixes types", got: dt.URLSegmentsJoin(dt.URLSegments("api/v1"), dt.URLSegment("users")), want: "api/v1/users"},
		{name: "URLSegmentsJoin3", got: dt.URLSegmentsJoin3("a", dt.URLSegment("b"), "c"), want: "a/b/c"},
		{name: "URLSegmentsJoin4", got: dt.URLSegmentsJoin4("a", "b", "c", "d"), want: "a/b/c/d"},
		{name: "URLSegmentsJoin5", got: dt.URLSegmentsJoin5("a", "b", "..", "c", "d"), want: "a/c/d"},
		{name: "backslash is not a separator", got: dt.URLSegmentsJoin(`a\b`, "c"), want: `a\b/c`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Errorf("got %q, want %q", tt.got, tt.want)
			}
		})
	}
}

func TestURLJoin_BadBase(t *testing.T) {
	const bad = "http://[::1"
	checks := []struct {
		name string
		err  error
	}{
		{name: "URLJoin", err: joinErr(dt.URLJoin(bad, "a"))},
		{name: "URLJoin3", err: joinErr(dt.URLJoin3(bad, "a", "b"))},
		{name: "URLJoin4", err: joinErr(dt.URLJoin4(bad, "a", "b", "c"))},
		{name: "URLJoin5", err: joinErr(dt.URLJoin5(bad, "a", "b", "c", "d"))},
		{name: "URL.Join", err: joinErr(dt.URL(bad).Join("a", "b"))},
		{name: "URL.Join3", err: joinErr(dt.URL(bad).Join3("a", "b", "c"))},
		{name: "URL.Join4", err: joinErr(dt.URL(bad).Join4("a", "b", "c", "d"))},
		{name: "URL.Join5", err: joinErr(dt.URL(bad).Join5("a", "b", "c", "d", "e"))},
		{name: "URL.StrictJoin", err: joinErr(dt.URL(bad).StrictJoin("a"))},
		{name: "URL.JoinPath", err: joinErr(dt.URL(bad).JoinPath("a"))},
	}
	for _, c := range checks {
		t.Run(c.name, func(t *testing.T) {
			if c.err == nil {
				t.Errorf("%s(%q, …) returned no error", c.name, bad)
			}
		})
	}
}

func joinErr[T any](_ T, err error) error {
	return err
}
