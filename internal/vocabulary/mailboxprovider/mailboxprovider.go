// Package mailboxprovider names the Mailbox providers (GLOSSARY "Mailbox provider", ADR 0185): who
// runs a recipient domain's mail, the closed list the recipient domains' records store and the
// contracts' MailboxProvider carries. It is a leaf, so the ent schema types its column with it; the
// table that reads a provider from a domain's MX hosts, and which providers report complaints, are
// internal/domain/sending/mailboxproviders'.
package mailboxprovider

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Provider is a Mailbox provider.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new provider is added by
// adding its constant, then following the lint errors, which name order below among the tables and
// switches that do not list it.
type Provider string

// The Mailbox providers.
const (
	// Gmail is Gmail and Google Workspace.
	Gmail Provider = "gmail"
	// MicrosoftConsumer is Microsoft's consumer mail: Outlook.com, Hotmail, Live.
	MicrosoftConsumer Provider = "microsoft_consumer"
	// Microsoft365 is Microsoft 365's business tenants.
	Microsoft365 Provider = "microsoft_365"
	// Yahoo is the Yahoo family: Yahoo, AOL and the domains Yahoo hosts.
	Yahoo Provider = "yahoo"
	// ICloud is Apple iCloud.
	ICloud Provider = "icloud"
	// Other is every domain whose mail goes to none of the above.
	Other Provider = "other"
)

// order is every provider, in the order a split by provider lists them, other last.
var order = closedset.Order[Provider]{
	Gmail: 0, MicrosoftConsumer: 1, Microsoft365: 2, Yahoo: 3, ICloud: 4, Other: 5,
}

// All is every provider, other last.
func All() []Provider { return order.Members() }

// Values is every provider, as an ent enum column takes them.
func (Provider) Values() []string { return order.Values() }
