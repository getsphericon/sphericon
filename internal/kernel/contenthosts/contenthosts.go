// Package contenthosts lists the hosts a message reaches (ADR 0132): every host its links send a
// recipient to and its images load from, each once with what uses it, and the URLs whose host a
// merge tag decides per recipient, kept as written. The review before a send shows them, and a
// send a person confirmed makes them known. There is one extraction per Channel (Of), one of the
// HTTP calls a version adds (Called), and one normalisation of a host (Normalize) that every caller
// compares with.
package contenthosts

import (
	"cmp"
	"net"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/net/idna"

	"github.com/getsphericon/sphericon/internal/kernel/telegramrender"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/telegram"
	"github.com/getsphericon/sphericon/libs/liquid"
	messagelinks "github.com/getsphericon/sphericon/libs/message-links"
)

// Use is what reaches a host: a link a recipient follows, an image their client loads, or an HTTP
// call the server makes.
type Use string

const (
	// Link is a link a recipient may follow.
	Link Use = "link"
	// Image is an image the recipient's client loads.
	Image Use = "image"
	// HTTP is an HTTP step's or an HTTP Action's call, which the server makes.
	HTTP Use = "http"
)

// useRank orders the uses of a listed host.
var useRank = map[Use]int{Link: 0, Image: 1, HTTP: 2}

// Ref is one URL of a message: the host it reaches, or, when a merge tag decides that host, the
// URL as written.
type Ref struct {
	Use Use
	// Host is the normalized host; empty when PerRecipient.
	Host string
	// PerRecipient is a URL whose host comes from a merge tag, so each recipient's data decides it.
	PerRecipient bool
	// URL is the URL as written, set only when PerRecipient.
	URL string
}

// Host is a host a message reaches, listed once with every use of it, or a URL as written whose
// host is decided per recipient, listed once per spelling.
type Host struct {
	// Host is the normalized host; empty when PerRecipient.
	Host         string
	PerRecipient bool
	// URL is the URL as written, set only when PerRecipient.
	URL string
	// Uses are what reach it, links before images.
	Uses []Use
}

// Message is a message's content as its Channel holds it, as much of it as the extraction reads.
type Message struct {
	Channel channels.Channel
	// HTML is an email's body as written, its merge tags unrendered.
	HTML string
	// Text is an SMS's or a Telegram message's text as written, its merge tags unrendered: plain
	// for an SMS, Telegram's subset of HTML for Telegram, the values of a WhatsApp template's variables
	// one a line.
	Text string
	// ImageURL is a Telegram message's image or a WhatsApp header's media; blank for none.
	ImageURL string
	// Buttons are a Telegram message's link buttons, as written.
	Buttons []telegram.Button
}

// Of is every URL of the message that reaches a host, in the order written, by its Channel's
// extraction.
func Of(m Message) []Ref {
	switch m.Channel {
	case channels.Email:
		return email(m.HTML)
	case channels.SMS:
		return read(messagelinks.Links(m.Text), Link)
	case channels.WhatsApp:
		// The links its values carry, and the image its media header loads.
		return append(read(messagelinks.Links(m.Text), Link), read([]string{m.ImageURL}, Image)...)
	case channels.Telegram:
		return telegramRefs(m)
	}
	return nil
}

// telegramRefs is the extraction of a Telegram message: the links of its text and its buttons, and its
// image.
func telegramRefs(m Message) []Ref {
	links, written := telegramrender.Links(m.Text)
	refs := read(links, Link)
	for _, w := range written {
		refs = append(refs, Ref{Use: Link, PerRecipient: true, URL: w})
	}
	refs = append(refs, read([]string{m.ImageURL}, Image)...)
	urls := make([]string, len(m.Buttons))
	for i, b := range m.Buttons {
		urls[i] = b.URL
	}
	return append(refs, read(urls, Link)...)
}

// read is the URLs of raws that reach a host, each for use.
func read(raws []string, use Use) []Ref {
	var refs []Ref
	for _, raw := range raws {
		if r, ok := Read(raw, use); ok {
			refs = append(refs, r)
		}
	}
	return refs
}

// List merges refs into hosts: one entry per host with its uses, then one per URL decided per
// recipient. Hosts come first, ordered by name, then those URLs, ordered as written.
func List(refs []Ref) []Host {
	type key struct {
		perRecipient bool
		name         string
	}
	byKey := map[key]*Host{}
	var hosts []*Host
	for _, r := range refs {
		k := key{perRecipient: r.PerRecipient, name: r.Host}
		if r.PerRecipient {
			k.name = r.URL
		}
		h, ok := byKey[k]
		if !ok {
			h = &Host{Host: r.Host, PerRecipient: r.PerRecipient, URL: r.URL}
			byKey[k] = h
			hosts = append(hosts, h)
		}
		if !slices.Contains(h.Uses, r.Use) {
			h.Uses = append(h.Uses, r.Use)
		}
	}
	out := make([]Host, 0, len(hosts))
	for _, h := range hosts {
		slices.SortFunc(h.Uses, func(a, b Use) int { return cmp.Compare(useRank[a], useRank[b]) })
		out = append(out, *h)
	}
	slices.SortFunc(out, func(a, b Host) int {
		if a.PerRecipient != b.PerRecipient {
			if a.PerRecipient {
				return 1
			}
			return -1
		}
		return cmp.Or(cmp.Compare(a.Host, b.Host), cmp.Compare(a.URL, b.URL))
	})
	return out
}

// Called is the host of every URL of urls, HTTP calls in the clear, that live, the calls the live
// version makes, does not hold: only the URLs a version adds are reviewed (ADR 0132). Each is its
// host alone, used by HTTP: its path, query and credentials, which may carry a secret, never leave
// it, and no URL is ever kept. A URL is compared as written, so another URL on a host live calls is
// listed. A call's URL is sent as written, never rendered, so no host is decided per recipient; a
// URL with no host to read, which saving a call refuses, is left out.
func Called(urls, live []string) []Ref {
	var refs []Ref
	for _, raw := range urls {
		if slices.Contains(live, raw) {
			continue
		}
		u, err := url.Parse(raw)
		if err != nil {
			continue
		}
		if host := Normalize(u.Host); host != "" {
			refs = append(refs, Ref{Use: HTTP, Host: host})
		}
	}
	return refs
}

// scheme is a URL's scheme and its colon (RFC 3986).
var scheme = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*:`)

// Read reads one URL a message holds, as written, for use. ok is false for a URL that reaches no
// host: empty, an anchor, a relative one, or one of a scheme without an authority (`mailto:`,
// `tel:`, `data:`). A merge tag (`{{ }}` or `{% %}`) in its scheme or host makes it PerRecipient;
// one after the host leaves the host as written.
func Read(raw string, use Use) (Ref, bool) {
	written := strings.TrimSpace(raw)
	u := strings.Map(func(r rune) rune {
		if r == '\t' || r == '\n' || r == '\r' {
			return -1
		}
		return r
	}, written)
	// Where the first merge tag opens, or the URL's end when it has none.
	tag := len(liquid.Split(u)[0])
	perRecipient := Ref{Use: use, PerRecipient: true, URL: written}
	rest := u
	if s := scheme.FindString(u); s != "" && len(s) <= tag {
		rest = u[len(s):]
		if !strings.HasPrefix(rest, "//") {
			return Ref{}, false
		}
	} else if !strings.HasPrefix(u, "//") {
		// A relative URL reaches the page's own host, unless a merge tag before its path may make it
		// a whole URL.
		// So may one right after a single leading slash, which may render empty or as a second one.
		if tag < len(u) && (tag <= strings.IndexAny(u+"/", "/?#") || (tag == 1 && u[0] == '/')) {
			return perRecipient, true
		}
		return Ref{}, false
	}
	start := len(u) - len(rest) + 2
	end := start + strings.IndexAny(u[start:]+"/", `/?#\`)
	if tag < end {
		return perRecipient, true
	}
	authority := u[start:end]
	if at := strings.LastIndex(authority, "@"); at >= 0 {
		authority = authority[at+1:]
	}
	host := Normalize(authority)
	if host == "" {
		return Ref{}, false
	}
	return Ref{Use: use, Host: host}, true
}

// Normalize is the one form of a host (ADR 0132), so two spellings of one host compare equal and a
// subdomain is another host: without a port and a final dot, lower case and in
// its ASCII form (IDNA, punycode for a Unicode label). A host IDNA refuses (an underscore, a
// leading hyphen) keeps its lower-case punycode spelling rather than being dropped, and a
// percent-escape stays as written. An IP address stays as written, an IPv6 one with its brackets.
// Empty for an empty host and for what no host can be (a colon left after the port, an empty
// label such as `..` or `a..b`).
func Normalize(hostport string) string {
	h := hostport
	if strings.HasPrefix(h, "[") {
		if end := strings.Index(h, "]"); end >= 0 {
			return strings.ToLower(h[:end+1])
		}
	}
	if net.ParseIP(h) != nil {
		return strings.ToLower(h)
	}
	if i := strings.LastIndex(h, ":"); i >= 0 && !strings.Contains(h[:i], ":") && digits(h[i+1:]) {
		h = h[:i]
	}
	h = strings.TrimSuffix(strings.ToLower(h), ".")
	if h == "" || net.ParseIP(h) != nil {
		return h
	}
	if strings.HasPrefix(h, ".") || strings.HasSuffix(h, ".") || strings.Contains(h, "..") {
		// A host name has no empty label: only the one final dot of the root is dropped above.
		return ""
	}
	if ascii, err := idna.Lookup.ToASCII(h); err == nil && ascii != "" {
		h = strings.ToLower(ascii)
	} else if ascii, err := idna.Punycode.ToASCII(h); err == nil && ascii != "" {
		h = strings.ToLower(ascii)
	}
	if strings.Contains(h, ":") {
		// No host name holds a colon: what is left is no host.
		return ""
	}
	return h
}

// digits reports whether s is a port as a URL writes it: decimal digits, or nothing.
func digits(s string) bool {
	return strings.Trim(s, "0123456789") == ""
}
