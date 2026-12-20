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
func TestSiteBroadcastReportAndDeliverabilitySplitTheSameRowsByMailboxProvider(t *testing.T) {
	dns := testhelper.NewMailExchangers(map[string]string{
		"hosted-by-google.test": "aspmx.l.google.com",
		"hosted-by-yahoo.test":  "mta6.am0.yahoodns.net",
	})
	dns.Fail("not-looked-up.test")
	env := testhelper.Setup(t, testhelper.WithMailResolver(dns))
	c := env.SiteActor(t, fixtures.GothamOwnerGusEmail)

	env.LookUpMailboxProviders(t)
	broadcast, err := c.SiteEmailBroadcastsGet(t.Context(), siteapi.SiteEmailBroadcastsGetParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GothamID), BroadcastId: testhelper.EID[siteapi.EntityId](fixtures.BroadcastGothamProviderMixID),
	})
	require.NoError(t, err)
	deliverability, err := c.SiteAnalyticsDeliverability(t.Context(), siteapi.SiteAnalyticsDeliverabilityParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GothamID), Range: siteapi.NewOptSiteAnalyticsRange(siteapi.SiteAnalyticsRange7d),
	})
	require.NoError(t, err)

	silent := siteapi.NilRateTriple{Null: true}
	reporting := siteapi.NewNilRateTriple(overNothing)
	want := []siteapi.MailboxProviderFigures{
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
	assert.Equal(t, want, broadcast.Stats.MailboxProviders)
	assert.Equal(t, want, deliverability.MailboxProviders)
}
