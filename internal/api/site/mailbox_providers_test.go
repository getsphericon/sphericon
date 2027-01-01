package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func providerTriple(numerator, denominator int32, rate float64) siteapi.RateTriple {
	return siteapi.RateTriple{Numerator: numerator, Denominator: denominator, Rate: siteapi.NewNilFloat64(rate)}
}

// overNothing is a triple with no denominator: its rate is null, never 0.
var overNothing = siteapi.RateTriple{Rate: siteapi.NilFloat64{Null: true}}

func providerRow(p siteapi.MailboxProvider, delivered, bounced, clicked siteapi.RateTriple, complained int32, complaintRate siteapi.NilRateTriple) siteapi.MailboxProviderFigures {
	return siteapi.MailboxProviderFigures{
		Provider: siteapi.NewNilMailboxProvider(p), Delivered: delivered, Bounced: bounced, Clicked: clicked,
		ComplainedCount: complained, ComplaintRate: complaintRate,
	}
}

// Gotham's only email of the last 7 days is its provider mix (fixtures BroadcastGothamProviderMix), to two
// Google-hosted addresses, one Yahoo-hosted and one at a domain whose lookup gets no answer. Once the
// lookup job has run, the Broadcast's report and the Workspace's deliverability over the last 7
// days read the same rows: the complaint rate only on the Yahoo row, as the providers that report
// complaints are Microsoft's consumer mail and the Yahoo family alone (ADR 0185).

// gothamExchangers answers for the domains Gotham's email went to, but for the one with no answer.
func gothamExchangers() *testhelper.MailExchangers {
	dns := testhelper.NewMailExchangers(map[string]string{
		"hosted-by-google.test": "aspmx.l.google.com",
		"hosted-by-yahoo.test":  "mta6.am0.yahoodns.net",
	})
	dns.Fail("not-looked-up.test")
	return dns
}

// gothamProviders are the rows of Gotham's provider mix.
func gothamProviders() []siteapi.MailboxProviderFigures {
	silent := siteapi.NilRateTriple{Null: true}
	reporting := siteapi.NewNilRateTriple(overNothing)
	return []siteapi.MailboxProviderFigures{
		providerRow(siteapi.MailboxProviderGmail, providerTriple(1, 2, 0.5), providerTriple(1, 2, 0.5), providerTriple(1, 1, 1), 0, silent),
		providerRow(siteapi.MailboxProviderMicrosoftConsumer, overNothing, overNothing, overNothing, 0, reporting),
		providerRow(siteapi.MailboxProviderMicrosoft365, overNothing, overNothing, overNothing, 0, silent),
		providerRow(siteapi.MailboxProviderYahoo, providerTriple(1, 1, 1), providerTriple(0, 1, 0), providerTriple(0, 1, 0), 1,
			siteapi.NewNilRateTriple(providerTriple(1, 1, 1))),
		providerRow(siteapi.MailboxProviderIcloud, overNothing, overNothing, overNothing, 0, silent),
		providerRow(siteapi.MailboxProviderOther, overNothing, overNothing, overNothing, 0, silent),
		{
			Provider:  siteapi.NilMailboxProvider{Null: true},
			Delivered: providerTriple(1, 1, 1), Bounced: providerTriple(0, 1, 0), Clicked: providerTriple(0, 1, 0),
			ComplaintRate: silent,
		},
	}
}

func TestSiteBroadcastReportSplitsItsEmailByMailboxProvider(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMailResolver(gothamExchangers()))
	env.LookUpMailboxProviders(t)
	gus := env.SiteActor(t, fixtures.GothamOwnerGusEmail)
	params := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: eid(fixtures.GothamID), BroadcastID: eid(fixtures.BroadcastGothamProviderMixID)}

	broadcast, err := gus.SiteEmailBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, gothamProviders(), broadcast.Stats.MailboxProviders)
}

func TestSiteDeliverabilitySplitsTheWorkspacesEmailByMailboxProvider(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMailResolver(gothamExchangers()))
	env.LookUpMailboxProviders(t)
	gus := env.SiteActor(t, fixtures.GothamOwnerGusEmail)
	params := siteapi.SiteAnalyticsDeliverabilityParams{WorkspaceID: eid(fixtures.GothamID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d)}

	deliverability, err := gus.SiteAnalyticsDeliverability(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, gothamProviders(), deliverability.MailboxProviders)
}
