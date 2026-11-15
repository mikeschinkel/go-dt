package main

import (
	"strings"

	"github.com/mikeschinkel/go-dt"
	"golang.org/x/net/publicsuffix"
)

// classifyPublicSuffix implements dt.PublicSuffixClassifier, through
// dt.ClassifyPublicSuffixFunc, over golang.org/x/net/publicsuffix. That package
// reports icann false both for a private-section suffix ("github.io") and for
// an unlisted top-level label ("cromulent"); only a private suffix holds a dot.
func classifyPublicSuffix(domain dt.HostDomainName) (suffix dt.HostDomainName, kind dt.PublicSuffixKind) {
	s, icann := publicsuffix.PublicSuffix(string(domain))
	suffix = dt.HostDomainName(s)
	switch {
	case icann:
		kind = dt.ICANNPublicSuffix
	case strings.Contains(s, "."):
		kind = dt.PrivatePublicSuffix
	default:
		kind = dt.UnlistedPublicSuffix
	}
	return suffix, kind
}
