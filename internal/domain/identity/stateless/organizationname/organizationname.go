// Package organizationname is the names' rule of ADR 0411: what an Organization is called, read
// from its Owner's address.
package organizationname

import (
	"net/netip"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/net/idna"
	"golang.org/x/net/publicsuffix"

	"github.com/getsphericon/sphericon/internal/kernel/addresscheck"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/validationbounds"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// workspaceSuffix follows the Organization's name in the name of a first Workspace that cannot be
// named by a domain. It is English, as what the app writes into a message is: recipients read it.
const workspaceSuffix = " workspace"

// FromAddress is the registrable label of the domain of address, capitalized ("Acme" of
// ada@mail.acme.com), and false for an address that names no company: one of a free mailbox
// domain, or of a domain with no registrable part.
func FromAddress(address emailaddress.Address) (string, bool) {
	domain, ok := companyDomain(address)
	if !ok {
		return "", false
	}
	label, _, _ := strings.Cut(domain, ".")
	first, size := utf8.DecodeRuneInString(label)
	return string(unicode.ToUpper(first)) + label[size:], true
}

// FirstWorkspace is the name of the first Workspace of the Organization organization, made for the
// person at address: the domain of their company ("acme.com"), and "<organization> workspace"
// without one, or when the two names would be equal.
func FirstWorkspace(organization string, address emailaddress.Address) string {
	domain, ok := companyDomain(address)
	if ok && !strings.EqualFold(domain, organization) && utf8.RuneCountInString(domain) <= validationbounds.NameMaxLength {
		return domain
	}
	runes := []rune(organization)
	room := validationbounds.NameMaxLength - len(workspaceSuffix)
	return strings.TrimSpace(string(runes[:min(len(runes), room)])) + workspaceSuffix
}

// companyDomain is the registrable domain of address in Unicode, and false when it names no company.
func companyDomain(address emailaddress.Address) (string, bool) {
	domain := address.Domain()
	if _, err := netip.ParseAddr(strings.Trim(domain, "[]")); err == nil {
		return "", false
	}
	registrable, err := publicsuffix.EffectiveTLDPlusOne(domain)
	if err != nil || addresscheck.FreeDomain(registrable) || addresscheck.FreeDomain(domain) {
		return "", false
	}
	if unicoded, err := idna.ToUnicode(registrable); err == nil {
		registrable = unicoded
	}
	return registrable, true
}
