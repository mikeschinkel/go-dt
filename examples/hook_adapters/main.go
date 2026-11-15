// Command hook_adapters compile-checks the PublicSuffixClassifier and
// IDNAConverter adapters that go-dt's README shows for golang.org/x/net, and
// demonstrates them through dt.ParseInternetDomain. public_suffix.go and
// idna.go hold the same code as the README; keep them identical.
package main

import (
	"errors"
	"fmt"

	"github.com/mikeschinkel/go-dt"
)

func main() {
	args := &dt.ParseInternetDomainArgs{
		PublicSuffixClassifier: dt.ClassifyPublicSuffixFunc(classifyPublicSuffix),
		IDNAConverter:          dt.ToASCIIHostDomainNameFunc(toASCIIHostDomainName),
	}
	for _, input := range []string{
		"foo.cromulent",
		"foo.github.io",
		"example.co.uk",
		"co.uk",
		"bücher.de",
		"bücher.example",
	} {
		d, err := dt.ParseInternetDomain(input, args)
		fmt.Printf("%-16s %s\n", input, describe(d, err))
	}

	// "example" (RFC 2606) is on no public suffix list, so the classifier
	// rejects bücher.example above. AcceptedSuffixes lets a caller accept
	// names under a suffix the list does not know.
	args.AcceptedSuffixes = []dt.HostDomainName{"example"}
	d, err := dt.ParseInternetDomain("bücher.example", args)
	fmt.Printf("%-16s %s (with AcceptedSuffixes: example)\n", "bücher.example", describe(d, err))
}

// describe says whether ParseInternetDomain accepted a domain and, if not, why.
func describe(d dt.InternetDomain, err error) (s string) {
	switch {
	case err == nil:
		s = "accepted as " + string(d)
	case errors.Is(err, dt.ErrUnlistedPublicSuffix):
		s = "rejected: unlisted public suffix"
	case errors.Is(err, dt.ErrIsPublicSuffix):
		s = "rejected: is a public suffix"
	default:
		s = "rejected: " + err.Error()
	}
	return s
}
