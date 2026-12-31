// Package visitstart is the rule of a visit (GLOSSARY: Visit, ADR 0425): what is kept of the page a
// person came in on, and whether that page starts a visit or goes on with one.
package visitstart

import (
	"maps"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"golang.org/x/net/idna"
	"golang.org/x/net/publicsuffix"
)

// Idle is how long a browser is without activity before its next page starts a visit.
const Idle = 30 * time.Minute

// The properties of a visit beside its campaign.
const (
	propertyURL      = "url"
	propertyReferrer = "referrer"
)

const campaignPrefix = "utm_"

// clickIDs are the parameters an ad platform adds to the address of a click.
var clickIDs = map[string]bool{
	"gclid": true, "gbraid": true, "wbraid": true, "msclkid": true, "fbclid": true, "ttclid": true,
}

// Entry is the page a person came in on, with what a visit keeps of it and nothing else.
type Entry struct {
	// URL is the page's scheme, host and path.
	URL string
	// Referrer is the scheme, host and path of the page before it, empty when it is not known.
	Referrer string
	// Campaign is the `utm_*` parameters and the click IDs of the page's address, by their names.
	Campaign map[string]string
}

// Placeholder matches a campaign value that is as a whole a placeholder of an ad platform, `{x}`,
// `{{x}}` or `__X__`: one the platform did not fill. Go and PostgreSQL read it alike.
const Placeholder = `^(\{[^{}]+\}|\{\{[^{}]+\}\}|__[A-Z0-9_]+__)$`

var placeholder = regexp.MustCompile(Placeholder)

// Filled is e as its campaign is read: a value no platform filled is absent. What is stored, and what
// tells one visit from the next, stays as it came.
func (e Entry) Filled() Entry {
	e.Campaign = maps.Clone(e.Campaign)
	maps.DeleteFunc(e.Campaign, func(_, value string) bool { return placeholder.MatchString(value) })
	return e
}

// Read is the Entry of the page at address, reached from referrer; false when address is no web
// address. The rest of the query, the fragment and the credentials may carry a token or an email
// address, so they are in no Entry.
func Read(address, referrer string) (Entry, bool) {
	page, ok := parse(address)
	if !ok || (page.Scheme != "http" && page.Scheme != "https") {
		return Entry{}, false
	}
	entry := Entry{URL: bare(page), Campaign: map[string]string{}}
	// A malformed pair is left out, and the others are still read.
	for name, values := range page.Query() {
		if IsCampaign(name) && storable(name) && values[0] != "" && storable(values[0]) {
			entry.Campaign[name] = values[0]
		}
	}
	if from, ok := parse(referrer); ok {
		entry.Referrer = bare(from)
	}
	return entry, true
}

// ReadProperties is Read of the `url` and the `referrer` of an Event's properties.
func ReadProperties(properties map[string]any) (Entry, bool) {
	address, _ := properties[propertyURL].(string)
	referrer, _ := properties[propertyReferrer].(string)
	return Read(address, referrer)
}

// Kept is the Entry whose Properties a visit was recorded with.
func Kept(properties map[string]any) Entry {
	entry := Entry{Campaign: map[string]string{}}
	entry.URL, _ = properties[propertyURL].(string)
	entry.Referrer, _ = properties[propertyReferrer].(string)
	for name, value := range properties {
		if text, ok := value.(string); ok && IsCampaign(name) {
			entry.Campaign[name] = text
		}
	}
	return entry
}

// Properties is what a visit is recorded with.
func (e Entry) Properties() map[string]any {
	properties := map[string]any{propertyURL: e.URL}
	if e.Referrer != "" {
		properties[propertyReferrer] = e.Referrer
	}
	for name, value := range e.Campaign {
		properties[name] = value
	}
	return properties
}

// Starts reports whether entry starts a visit. current is the visit the browser is in, nil when it
// is in none: it has had no activity for Idle, or no visit of it is known. A visit goes on until a
// page is entered from another site or with another campaign than the visit's own: a reload, a second
// tab of the same link and a single-page app, whose referrer stays the entry's, repeat both.
func Starts(current *Entry, entry Entry) bool {
	if current == nil {
		return true
	}
	entered := entry.Referrer != "" && entry.Referrer != current.Referrer && !SameSite(entry.URL, entry.Referrer)
	return entered || len(entry.Campaign) > 0 && !maps.Equal(entry.Campaign, current.Campaign)
}

// IsCampaign says whether the property of a visit is a part of its campaign: a `utm_*` parameter or a click ID.
func IsCampaign(name string) bool {
	return clickIDs[name] || strings.HasPrefix(name, campaignPrefix) && name != campaignPrefix
}

// storable says whether decoded text can be stored: Postgres takes neither a NUL nor broken UTF-8.
func storable(text string) bool { return utf8.ValidString(text) && !strings.ContainsRune(text, 0) }

func parse(address string) (*url.URL, bool) {
	u, err := url.Parse(address)
	if err != nil || u.Hostname() == "" || !storable(u.Host) {
		return nil, false
	}
	return u, true
}

// bare is the scheme, the host and the path of u, which stays escaped as it was.
func bare(u *url.URL) string {
	path := u.EscapedPath()
	if path == "" {
		path = "/"
	}
	return u.Scheme + "://" + strings.ToLower(u.Host) + path
}

// ASCII is a host in the form hosts are compared in: in lower case, an internationalized name as punycode,
// with no final dot. A server may send either form of such a name. A host that is no domain name (an IP
// address, an app's name) stays as it is in lower case.
func ASCII(host string) string {
	host = strings.ToLower(host)
	if ascii, err := idna.Lookup.ToASCII(host); err == nil {
		host = ascii
	}
	return strings.TrimSuffix(host, ".")
}

// SameSite reports whether two addresses are of one site: their hosts share a registrable domain.
func SameSite(a, b string) bool { return site(a) == site(b) }

// site is the registrable domain of an address, which the site's subdomains share, and the host
// itself where there is none (an IP address, localhost).
func site(address string) string {
	u, ok := parse(address)
	if !ok {
		return ""
	}
	host := ASCII(u.Hostname())
	if registrable, err := publicsuffix.EffectiveTLDPlusOne(host); err == nil {
		return registrable
	}
	return host
}
