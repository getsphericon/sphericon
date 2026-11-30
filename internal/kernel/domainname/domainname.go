// Package domainname reads a domain name as the Sending, Tracking and Join domains store it, and
// names the resolver their TXT records are read with. It is a leaf, so a module that takes a
// domain from a person (a Join domain, the domain of an email address) does not import the
// Sending domain's DKIM primitives (internal/domain/sending/sendingdomains).
package domainname

import (
	"context"
	"errors"
	"net"
	"strings"

	"golang.org/x/net/idna"
)

// TXTLookup resolves TXT records for a name. net.Resolver satisfies it; tests
// inject a stub.
type TXTLookup func(ctx context.Context, name string) ([]string, error)

// MXLookup resolves the mail exchangers of a domain.
type MXLookup func(context.Context, string) ([]*net.MX, error)

// Pattern is the form Normalize returns: lower-case ASCII labels of letters, digits and hyphens (a
// punycode label included), at least two of them, joined by single dots and with no dot at the end.
// The database checks a stored Sending, Tracking or Join domain against it (ent/schema), so a write
// that skipped Normalize fails.
const Pattern = `^[a-z0-9-]+(\.[a-z0-9-]+)+$`

// Normalize validates raw as a registrable domain name (IDNA registration rules:
// label syntax, length limits, punycode) with at least one dot and not an IP address, and
// returns its lower-case ASCII (punycode) form, the form DNS records and stored domains
// use. ok is false for anything else.
func Normalize(raw string) (string, bool) {
	d := strings.TrimSuffix(strings.ToLower(strings.TrimSpace(raw)), ".")
	if !strings.Contains(d, ".") || net.ParseIP(d) != nil {
		return "", false
	}
	ascii, err := idna.Registration.ToASCII(d)
	if err != nil {
		return "", false
	}
	return ascii, true
}

// NotFound reports whether err is DNS's definite "no such record": NXDOMAIN, or a name without
// records of the type asked for. A timeout or a server failure is not, so a check that reads a
// missing record as an answer never takes an unreachable resolver for one.
func NotFound(err error) bool {
	dnsErr, ok := errors.AsType[*net.DNSError](err)
	return ok && dnsErr.IsNotFound && !dnsErr.IsTimeout && !dnsErr.IsTemporary
}

// RecordStatus is the outcome of a DNS lookup. Unknown covers an unanswered lookup and
// a record whose first lookup has not run.
type RecordStatus string

const (
	RecordUnknown RecordStatus = "unknown"
	RecordFound   RecordStatus = "found"
	RecordMissing RecordStatus = "missing"
)

// Values lists the outcomes the database can store.
func (RecordStatus) Values() []string {
	return []string{string(RecordUnknown), string(RecordFound), string(RecordMissing)}
}
