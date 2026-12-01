package mailboxproviders_test

import (
	"net"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/sending/mailboxproviders"
)

// exchangers is an MX answer of one host per preference, in the order given.
func exchangers(hosts ...string) []*net.MX {
	out := make([]*net.MX, len(hosts))
	for i, h := range hosts {
		out[i] = &net.MX{Host: h, Pref: uint16(10 * (i + 1))}
	}
	return out
}

// The mail exchangers the providers publish (ADR 0185): each suffix of the table names its
// provider, as DNS answers it (with the root's dot) or not, in any case.
func TestEachExchangerOfTheTableNamesItsProvider(t *testing.T) {
	cases := []struct {
		host string
		want mailboxproviders.Provider
	}{
		{"gmail-smtp-in.l.google.com.", mailboxproviders.Gmail},
		{"aspmx.l.google.com.", mailboxproviders.Gmail},
		{"smtp.google.com", mailboxproviders.Gmail},
		{"alt1.aspmx.l.google.com.", mailboxproviders.Gmail},
		{"aspmx2.googlemail.com.", mailboxproviders.Gmail},
		{"outlook-com.olc.protection.outlook.com.", mailboxproviders.MicrosoftConsumer},
		{"contoso-com.mail.protection.outlook.com.", mailboxproviders.Microsoft365},
		{"contoso-com.l-v1.mx.microsoft.", mailboxproviders.Microsoft365},
		{"contoso.mail.eo.outlook.com.", mailboxproviders.Microsoft365},
		{"contoso-de.mail.protection.outlook.de.", mailboxproviders.Microsoft365},
		{"mta6.am0.yahoodns.net.", mailboxproviders.Yahoo},
		{"MX-AOL.MAIL.GM0.YAHOODNS.NET.", mailboxproviders.Yahoo},
		{"mx01.mail.icloud.com.", mailboxproviders.ICloud},
		{"mx.example.com.", mailboxproviders.Other},
		{"notgoogle.com.", mailboxproviders.Other},
		{"google.com.evil.example.", mailboxproviders.Other},
		{"protection.outlook.com.", mailboxproviders.Other},
	}
	for _, tc := range cases {
		got := mailboxproviders.Classify(exchangers(tc.host))
		assert.Equal(t, tc.want, got, tc.host)
	}
}

// Microsoft's consumer mail (Outlook.com, Hotmail) reports complaints and its business tenants do
// not, so the consumer exchanger is told from a tenant's, and a tenant named like the consumer
// suffix is still a tenant.
func TestAnOutlookComExchangerIsConsumerMailAndATenantsIsMicrosoft365(t *testing.T) {
	consumer := mailboxproviders.Classify(exchangers("hotmail-com.olc.protection.outlook.com."))
	tenant := mailboxproviders.Classify(exchangers("olc-example-com.mail.protection.outlook.com."))

	assert.Equal(t, mailboxproviders.MicrosoftConsumer, consumer)
	assert.Equal(t, mailboxproviders.Microsoft365, tenant)
}

// Mail goes to the most preferred exchangers: a backup at another provider does not move the
// domain, and among exchangers of equal preference the one the table knows names it.
func TestTheMostPreferredExchangersNameTheProvider(t *testing.T) {
	gatewayFirst := mailboxproviders.Classify(exchangers("mx.gateway.example.", "aspmx.l.google.com."))
	googleFirst := mailboxproviders.Classify(exchangers("aspmx.l.google.com.", "mx.gateway.example."))
	tied := mailboxproviders.Classify([]*net.MX{
		{Host: "mx.gateway.example.", Pref: 10},
		{Host: "mta5.am0.yahoodns.net.", Pref: 10},
		{Host: "aspmx.l.google.com.", Pref: 20},
	})

	assert.Equal(t, mailboxproviders.Other, gatewayFirst)
	assert.Equal(t, mailboxproviders.Gmail, googleFirst)
	assert.Equal(t, mailboxproviders.Yahoo, tied)
}

// A domain that takes no mail (a null MX, RFC 7505) or publishes no exchanger is other.
func TestADomainWithoutAnExchangerIsOther(t *testing.T) {
	null := mailboxproviders.Classify(exchangers("."))
	none := mailboxproviders.Classify(nil)

	assert.Equal(t, mailboxproviders.Other, null)
	assert.Equal(t, mailboxproviders.Other, none)
}

// Only Microsoft's consumer mail and the Yahoo family send per-message complaints (ADR 0185).
func TestOnlyMicrosoftsConsumerMailAndTheYahooFamilyReportComplaints(t *testing.T) {
	reports := map[mailboxproviders.Provider]bool{}
	for _, p := range mailboxproviders.Providers() {
		reports[p] = mailboxproviders.ReportsComplaints(p)
	}

	assert.Equal(t, map[mailboxproviders.Provider]bool{
		mailboxproviders.Gmail:             false,
		mailboxproviders.MicrosoftConsumer: true,
		mailboxproviders.Microsoft365:      false,
		mailboxproviders.Yahoo:             true,
		mailboxproviders.ICloud:            false,
		mailboxproviders.Other:             false,
	}, reports)
}

// knownHosts is an exchanger of each provider of the table, and one of none.
var knownHosts = map[string]mailboxproviders.Provider{
	"aspmx.l.google.com":                     mailboxproviders.Gmail,
	"alt2.gmail-smtp-in.l.googlemail.com":    mailboxproviders.Gmail,
	"hotmail-com.olc.protection.outlook.com": mailboxproviders.MicrosoftConsumer,
	"acme.mail.protection.outlook.com":       mailboxproviders.Microsoft365,
	"acme.l-v1.mx.microsoft":                 mailboxproviders.Microsoft365,
	"mta7.am0.yahoodns.net":                  mailboxproviders.Yahoo,
	"mx02.mail.icloud.com":                   mailboxproviders.ICloud,
	"mx.acme.example":                        mailboxproviders.Other,
}

// The provider is the exchanger's last labels': a label more on the left, another case or the
// root's dot never changes it.
func TestTheProviderIgnoresLeftLabelsCaseAndTheRootsDot(t *testing.T) {
	hosts := make([]string, 0, len(knownHosts))
	for h := range knownHosts {
		hosts = append(hosts, h)
	}
	rapid.Check(t, func(rt *rapid.T) {
		host := rapid.SampledFrom(hosts).Draw(rt, "host")
		labels := rapid.SliceOfN(rapid.StringMatching(`[a-z0-9]([a-z0-9-]{0,10}[a-z0-9])?`), 0, 3).Draw(rt, "labels")
		upper := rapid.Bool().Draw(rt, "upper")
		dot := rapid.Bool().Draw(rt, "dot")
		name := strings.Join(append(labels, host), ".")
		name = map[bool]string{true: strings.ToUpper(name), false: name}[upper]
		name += map[bool]string{true: ".", false: ""}[dot]

		got := mailboxproviders.Classify(exchangers(name))

		assert.Equal(rt, knownHosts[host], got, name)
	})
}
