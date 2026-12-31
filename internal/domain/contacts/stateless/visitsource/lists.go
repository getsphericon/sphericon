package visitsource

import (
	"embed"
	"net/url"
	"slices"
	"strings"
	"sync"

	"go.yaml.in/yaml/v4"
	"golang.org/x/net/publicsuffix"

	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/visitstart"
)

// lists are the published lists of search engines, social networks and AI assistants, kept as they are
// (lists/README.md), and ours of the pages a person only passes through.
//
//go:embed lists/*.yml
var lists embed.FS

// anySuffix stands in the published lists for a country: `google.{}` and `{}.search.yahoo.com`.
const anySuffix = "{}"

// catalog is the lists as they are asked: by the name of a service and by its address.
type catalog struct {
	// names are the services by their names, plain.
	names map[string]origin
	// search are the search engines by their hosts, each with the paths its results are below, an empty one
	// for the whole host. A host is matched exactly: a subdomain of one is often another product
	// (mail.google.com).
	search map[string][]string
	// assistants and social are hosts that stand for their subdomains too, or a host and a path that
	// stand for the pages below them.
	assistants, social []string
	// passThrough are the hosts of payment and sign-in pages, with their subdomains.
	passThrough []string
}

var known = sync.OnceValue(func() catalog {
	c := catalog{names: map[string]origin{}, search: map[string][]string{}}
	for name, engines := range read[map[string][]struct {
		URLs []string `yaml:"urls"`
	}]("SearchEngines.yml") {
		c.names[plain(name)] = fromSearch
		for _, engine := range engines {
			for _, address := range engine.URLs {
				host, below, _ := strings.Cut(address, "/")
				host = bare(host)
				c.search[host] = append(c.search[host], strings.Trim(below, "/"))
			}
		}
	}
	for name, hosts := range read[map[string][]string]("Socials.yml") {
		c.names[plain(name)] = fromSocial
		c.social = append(c.social, hosts...)
	}
	for name, hosts := range read[map[string][]string]("AIAssistants.yml") {
		c.names[plain(name)] = fromAssistant
		c.assistants = append(c.assistants, hosts...)
	}
	for _, hosts := range read[map[string][]string]("PassThrough.yml") {
		c.passThrough = append(c.passThrough, hosts...)
	}
	for _, name := range socialAliases {
		c.names[name] = fromSocial
	}
	for _, name := range searchAliases {
		c.names[name] = fromSearch
	}
	return c
})

// The names ad platforms and people give a source beside the service's own. Meta fills `fb`, `ig`,
// `msg`, `an` (Audience Network) and `th` (Threads) in place of its {{site_source_name}}.
var (
	socialAliases = []string{"fb", "ig", "msg", "an", "th", "meta", "messenger", "x", "whatsapp"}
	searchAliases = []string{"adwords", "googleads", "bingads", "microsoft"}
)

func read[T any](name string) T {
	raw, err := lists.ReadFile("lists/" + name)
	if err != nil {
		panic(err)
	}
	var out T
	if err := yaml.Unmarshal(raw, &out); err != nil {
		panic("visitsource: " + name + ": " + err.Error())
	}
	return out
}

// messengers are the messengers opened in a browser or as an app, which the published lists have among
// the social networks. A Workspace sends to people there, so a link opened in one may be a message's.
var messengers = []string{"web.telegram.org", "org.telegram.messenger"}

// leadsHere reports whether the page at address, which no message of the Workspace is read on, is what
// led the person to the site: a search engine, a social network or an assistant.
func (c catalog) leadsHere(address string) bool {
	if host, _ := split(address); covers(messengers, host, "") {
		return false
	}
	switch c.originOf(address) {
	case fromSearch, fromSocial, fromAssistant:
		return true
	case fromElsewhere, fromMail:
		return false
	}
	return false
}

// originOf is what the page at address belongs to, fromElsewhere when no list has it. The published lists
// have a network's own search among the engines too (www.facebook.com), and it is the network's.
func (c catalog) originOf(address string) origin {
	host, path := split(address)
	switch {
	case host == "":
		return fromElsewhere
	case covers(c.assistants, host, path):
		return fromAssistant
	case covers(c.social, host, path):
		return fromSocial
	case c.isSearch(host, path):
		return fromSearch
	case isMailbox(host):
		return fromMail
	}
	return fromElsewhere
}

// plain is a name without its case and what people put between its words: google_ads, Google Ads.
func plain(name string) string { return betweenWords.Replace(strings.ToLower(name)) }

var betweenWords = strings.NewReplacer(" ", "", "-", "", "_", "")

// originNamed is what `utm_source` names: a service by its name or by its host.
func (c catalog) originNamed(source string) origin {
	if named, ok := c.names[plain(source)]; ok {
		return named
	}
	if strings.Contains(source, ".") {
		return c.originOf("https://" + source)
	}
	return fromElsewhere
}

// isSearch looks for the page at path of host as it is, with its public suffix left open, and with each
// label left open that may be a country's.
func (c catalog) isSearch(host, path string) bool {
	listed := func(host string) bool {
		return slices.ContainsFunc(c.search[host], func(below string) bool { return within(strings.Trim(path, "/"), below) })
	}
	if listed(host) {
		return true
	}
	// A suffix a company gives out (github.io) is no country of the engine's.
	if suffix, registry := publicsuffix.PublicSuffix(host); registry && listed(strings.TrimSuffix(host, suffix)+anySuffix) {
		return true
	}
	labels := strings.Split(host, ".")
	for i, label := range labels[:len(labels)-1] {
		if len(label) == 2 && listed(strings.Join(slices.Concat(labels[:i], []string{anySuffix}, labels[i+1:]), ".")) {
			return true
		}
	}
	return false
}

// covers reports whether one of entries is host, a domain above it, or a page of it at or above path.
func covers(entries []string, host, path string) bool {
	for _, entry := range entries {
		domain, below, _ := strings.Cut(entry, "/")
		if (host == domain || strings.HasSuffix(host, "."+domain)) && within(strings.Trim(path, "/"), below) {
			return true
		}
	}
	return false
}

func within(path, below string) bool {
	return below == "" || path == below || strings.HasPrefix(path, below+"/")
}

// mailLabels are the labels a mailbox opened in a browser has in its host: mail.google.com,
// us-mg5.mail.yahoo.com, outlook.office.com.
var mailLabels = map[string]bool{"mail": true, "webmail": true, "email": true, "outlook": true}

// gmailApp is the referrer of the Gmail app on Android.
const gmailApp = "com.google.android.gm"

func isMailbox(host string) bool {
	if host == gmailApp {
		return true
	}
	labels := strings.Split(host, ".")
	for _, label := range labels[:len(labels)-1] {
		if mailLabels[label] {
			return true
		}
	}
	return false
}

// split is the host of an address, bare, and its path.
func split(address string) (host, path string) {
	u, err := url.Parse(address)
	if err != nil {
		return "", ""
	}
	return bare(u.Hostname()), u.Path
}

// bare is a host in the form hosts are compared in, whether of a referrer, of a list or of a setting:
// visitstart.ASCII without `www.`, unless that is all it has before its suffix (www.com).
func bare(host string) string {
	host = visitstart.ASCII(host)
	if rest, ok := strings.CutPrefix(host, "www."); ok && strings.Contains(rest, ".") {
		return rest
	}
	return host
}
