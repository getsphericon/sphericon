package mailboxproviders

import (
	"cmp"
	"net"
	"slices"
	"strings"

	"github.com/getsphericon/sphericon/ent/recipientdomain"
)

// Provider is a Mailbox provider (GLOSSARY): who runs a recipient domain's mail.
type Provider = recipientdomain.Provider

// The Mailbox providers of the table (ADR 0185).
const (
	// Gmail is Gmail and Google Workspace.
	Gmail = recipientdomain.ProviderGmail
	// MicrosoftConsumer is Microsoft's consumer mail: Outlook.com, Hotmail, Live.
	MicrosoftConsumer = recipientdomain.ProviderMicrosoftConsumer
	// Microsoft365 is Microsoft 365's business tenants.
	Microsoft365 = recipientdomain.ProviderMicrosoft365
	// Yahoo is the Yahoo family: Yahoo, AOL and the domains Yahoo hosts.
	Yahoo = recipientdomain.ProviderYahoo
	// ICloud is Apple iCloud.
	ICloud = recipientdomain.ProviderIcloud
	// Other is every domain whose mail goes to none of the above.
	Other = recipientdomain.ProviderOther
)

// Providers is every Mailbox provider, in the table's order, other last.
func Providers() []Provider {
	return []Provider{Gmail, MicrosoftConsumer, Microsoft365, Yahoo, ICloud, Other}
}

// ReportsComplaints reports whether p sends per-message complaints to senders' providers (ADR
// 0185): only Microsoft's consumer mail and the Yahoo family, the two feedback loops every email
// provider the app sends through receives. Gmail and Google Workspace send aggregates only, Apple
// sends none, and Microsoft 365's tenants are outside Microsoft's loop.
func ReportsComplaints(p Provider) bool {
	switch p {
	case MicrosoftConsumer, Yahoo:
		return true
	case Gmail, Microsoft365, ICloud, Other:
		return false
	}
	return false
}

// reporting is the providers that report complaints, for the reads that join them.
func reporting() []Provider {
	return slices.DeleteFunc(Providers(), func(p Provider) bool { return !ReportsComplaints(p) })
}

// exchanger is a suffix of the MX host names a provider publishes, with the provider.
type exchanger struct {
	suffix   string
	provider Provider
}

// exchangers is the table, from the providers' own pages, longest suffix first, so a more specific
// suffix wins over a shorter one it ends in (Microsoft's consumer suffix over its tenants').
var exchangers = byLength([]exchanger{
	// Gmail and Google Workspace: gmail-smtp-in.l.google.com, aspmx.l.google.com, smtp.google.com.
	{"google.com", Gmail},
	{"googlemail.com", Gmail},
	// Microsoft's consumer mail, matched before the tenants' suffixes.
	{"olc.protection.outlook.com", MicrosoftConsumer},
	// Microsoft 365's tenants: <tenant>.mail.protection.outlook.com and the newer mx.microsoft.
	{"mail.protection.outlook.com", Microsoft365},
	{"mx.microsoft", Microsoft365},
	{"mail.eo.outlook.com", Microsoft365},
	{"mail.protection.outlook.de", Microsoft365},
	// The Yahoo family: Yahoo, AOL and the domains Yahoo hosts.
	{"yahoodns.net", Yahoo},
	// Apple iCloud.
	{"mail.icloud.com", ICloud},
})

func byLength(table []exchanger) []exchanger {
	slices.SortStableFunc(table, func(a, b exchanger) int { return cmp.Compare(len(b.suffix), len(a.suffix)) })
	return table
}

// Classify is the Mailbox provider of a domain whose MX answer is mx: the provider of its most
// preferred exchangers, those of the lowest preference, where mail goes. Among exchangers of equal
// preference the first the table knows names it; a backup of a higher preference never does. A
// domain with no exchanger, or a null MX (RFC 7505), is other.
func Classify(mx []*net.MX) Provider {
	if len(mx) == 0 {
		return Other
	}
	best := slices.MinFunc(mx, func(a, b *net.MX) int { return cmp.Compare(a.Pref, b.Pref) }).Pref
	for _, record := range mx {
		if record.Pref != best {
			continue
		}
		if p, ok := providerOf(record.Host); ok {
			return p
		}
	}
	return Other
}

// providerOf is the provider of an MX host the table knows: the host is a suffix of the table or
// ends in one on a label boundary, whatever its case and the root's dot.
func providerOf(host string) (Provider, bool) {
	name := strings.TrimSuffix(strings.ToLower(host), ".")
	for _, e := range exchangers {
		if name == e.suffix || strings.HasSuffix(name, "."+e.suffix) {
			return e.provider, true
		}
	}
	return "", false
}
