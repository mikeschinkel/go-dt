package dt

import (
	"net/url"
	"strings"
	"unicode"
)

// GitRemoteURL is the address of a git repository as git-remote(1) stores and
// prints it, which need not be a URL. It is one of:
//
//   - a URL whose scheme is ssh, git, http, https, ftp, ftps or file, or the
//     older git+ssh or ssh+git, in lowercase as git requires
//   - [user@]host:path, the form scp uses. As in git, no "/" may come before
//     the first ":".
//   - a local path. A drive, such as C:\repo, makes it one on every OS.
//
// It rejects:
//   - control characters, and whitespace at the start or end
//   - a leading '-', also in the user or host, which git or ssh would read as
//     an option
//   - <helper>::<address>, and a URL with any other scheme. git runs a separate
//     program for these, so an address from an untrusted source could run one.
type GitRemoteURL string

// ParseGitRemoteURL returns s as a GitRemoteURL, or an error wrapping
// ErrInvalidGitRemoteURL and the sentinel of the rule s breaks. For an address
// that needs a remote helper, that is ErrUnsupportedSyntax.
func ParseGitRemoteURL(s string) (u GitRemoteURL, err error) {
	err = GitRemoteURL(s).Validate()
	if err != nil {
		goto end
	}
	u = GitRemoteURL(s)
end:
	return u, err
}

// Validate applies ParseGitRemoteURL's rules to u.
func (u GitRemoteURL) Validate() (err error) {
	rule := checkGitRemoteURL(string(u))
	if rule == nil {
		goto end
	}
	err = newParseErr(ErrInvalidGitRemoteURL, rule, string(u), nil)
end:
	return err
}

// ErrKV returns u as error metadata under the key "git_remote_url".
func (u GitRemoteURL) ErrKV() ErrKV {
	return kv{k: "git_remote_url", v: u}
}

// checkGitRemoteURL returns the sentinel of the first rule s breaks, or nil.
func checkGitRemoteURL(s string) (rule error) {
	var scheme, rest string

	switch {
	case s == "":
		rule = ErrEmpty
	case strings.ContainsFunc(s, unicode.IsControl):
		rule = ErrControlCharacter
	case strings.TrimSpace(s) != s:
		rule = ErrSurroundingWhitespace
	case s[0] == '-':
		rule = ErrLeadingDash
	}
	if rule != nil {
		goto end
	}
	scheme, rest = cutGitScheme(s)
	switch {
	case strings.HasPrefix(rest, "::"):
		rule = ErrUnsupportedSyntax
	case scheme != "" && strings.HasPrefix(rest, "://"):
		rule = checkGitURL(s, scheme)
	case isGitSCPForm(s):
		rule = checkGitSCPForm(s)
	}
end:
	return rule
}

// cutGitScheme splits s after the characters git allows in a URL's scheme or a
// helper's name.
func cutGitScheme(s string) (scheme, rest string) {
	i := strings.IndexFunc(s, func(r rune) bool {
		return !isLetter(r, true) && !isDigit(r, true) && r != '+' && r != '-' && r != '.'
	})
	if i < 0 {
		i = len(s)
	}
	return s[:i], s[i:]
}

// checkGitURL checks the form of s that is a URL with the given scheme.
func checkGitURL(s, scheme string) (rule error) {
	var parsed *url.URL
	var err error

	switch scheme {
	case "ssh", "git", "http", "https", "ftp", "ftps", "file", "git+ssh", "ssh+git":
	default:
		rule = ErrUnsupportedSyntax
		goto end
	}
	parsed, err = url.Parse(s)
	switch {
	case err != nil:
		rule = ErrMalformedURL
	case scheme == "file":
		// A file URL needs no host.
	case parsed.Hostname() == "":
		rule = ErrMissingHost
	case strings.HasPrefix(parsed.Hostname(), "-") || strings.HasPrefix(parsed.User.Username(), "-"):
		rule = ErrLeadingDash
	}
end:
	return rule
}

// isGitSCPForm reports whether git reads s, which is not a URL, as
// [user@]host:path rather than as a local path.
func isGitSCPForm(s string) bool {
	colon := strings.IndexByte(s, ':')
	slash := strings.IndexByte(s, '/')
	return colon >= 0 && (slash < 0 || colon < slash) && !hasDriveRoot(s)
}

// checkGitSCPForm checks the form of s that is [user@]host:path. An IPv6 host
// is in brackets.
func checkGitSCPForm(s string) (rule error) {
	var path string
	var found bool

	host := s
	at := strings.IndexByte(s, '@')
	if at >= 0 && at < strings.IndexByte(s, ':') {
		host = s[at+1:]
	}
	if strings.HasPrefix(host, "[") {
		host, path, found = strings.Cut(host[1:], "]:")
	} else {
		host, path, found = strings.Cut(host, ":")
	}
	switch {
	case !found || host == "":
		rule = ErrMissingHost
	case host[0] == '-':
		rule = ErrLeadingDash
	case strings.ContainsFunc(host, unicode.IsSpace):
		rule = ErrInvalidCharacter
	case path == "":
		rule = ErrMissingPath
	}
	return rule
}
