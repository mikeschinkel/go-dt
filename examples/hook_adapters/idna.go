package main

import (
	"github.com/mikeschinkel/go-dt"
	"golang.org/x/net/idna"
)

// toASCIIHostDomainName implements dt.IDNAConverter, through
// dt.ToASCIIHostDomainNameFunc, over golang.org/x/net/idna. idna.Lookup applies
// RFC 5891 section 5, for looking up a name that already exists; use
// idna.Registration (RFC 5891 section 4) to apply the stricter rules for
// registering a new one.
func toASCIIHostDomainName(name string) (hdn dt.HostDomainName, err error) {
	var ascii string
	ascii, err = idna.Lookup.ToASCII(name)
	if err != nil {
		goto end
	}
	hdn = dt.HostDomainName(ascii)
end:
	return hdn, err
}
