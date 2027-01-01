package external_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Gotham's provider mix (fixtures BroadcastGothamProviderMix) went to two Google-hosted addresses, one
// Yahoo-hosted and one at a domain whose lookup gets no answer, so it stays not looked up.
func providerMixExchangers() *testhelper.MailExchangers {
	dns := testhelper.NewMailExchangers(map[string]string{
		"hosted-by-google.test": "aspmx.l.google.com",
		"hosted-by-yahoo.test":  "mta6.am0.yahoodns.net",
	})
	dns.Fail("not-looked-up.test")
	return dns
}

func triple(numerator, denominator int32, rate float64) externalapi.RateTriple {
	return externalapi.RateTriple{Numerator: numerator, Denominator: denominator, Rate: externalapi.NewNilFloat64(rate)}
}

// undefined is a triple over nothing: its rate is null, never 0.
var undefined = externalapi.RateTriple{Rate: externalapi.NilFloat64{Null: true}}

func providerRow(p externalapi.MailboxProvider, delivered, bounced, clicked externalapi.RateTriple, complained int32, complaintRate externalapi.NilRateTriple) externalapi.MailboxProviderFigures {
	return externalapi.MailboxProviderFigures{
		Provider: externalapi.NewNilMailboxProvider(p), Delivered: delivered, Bounced: bounced, Clicked: clicked,
		ComplainedCount: complained, ComplaintRate: complaintRate,
	}
}

var silent = externalapi.NilRateTriple{Null: true}

// emptyRow is a provider's row with no message, its complaint rate undefined where it reports
// complaints and null where it reports none.
func emptyRow(p externalapi.MailboxProvider, complaintRate externalapi.NilRateTriple) externalapi.MailboxProviderFigures {
	return providerRow(p, undefined, undefined, undefined, 0, complaintRate)
}

// gothamSplit is the rows of BroadcastGothamProviderMix once the lookup job has run.
func gothamSplit() []externalapi.MailboxProviderFigures {
	return []externalapi.MailboxProviderFigures{
		providerRow(externalapi.MailboxProviderGmail, triple(1, 2, 0.5), triple(1, 2, 0.5), triple(1, 1, 1), 0, silent),
		emptyRow(externalapi.MailboxProviderMicrosoftConsumer, externalapi.NewNilRateTriple(undefined)),
		emptyRow(externalapi.MailboxProviderMicrosoft365, silent),
		providerRow(externalapi.MailboxProviderYahoo, triple(1, 1, 1), triple(0, 1, 0), triple(0, 1, 0), 1,
			externalapi.NewNilRateTriple(triple(1, 1, 1))),
		emptyRow(externalapi.MailboxProviderIcloud, silent),
		emptyRow(externalapi.MailboxProviderOther, silent),
		{
			Provider:  externalapi.NilMailboxProvider{Null: true},
			Delivered: triple(1, 1, 1), Bounced: triple(0, 1, 0), Clicked: triple(0, 1, 0),
			ComplainedCount: 0, ComplaintRate: silent,
		},
	}
}

// gothamReport is the parameters of the report of BroadcastGothamProviderMix.
var gothamReport = externalapi.EmailBroadcastsReportParams{BroadcastID: entityIDString(fixtures.BroadcastGothamProviderMixID)}

func gothamReader(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GothamID, apitokens.ScopeBroadcastsRead))
}

// A Broadcast's report splits its messages by the Mailbox provider of their recipient domain (ADR
// 0185): until the lookup job has run every domain is in the row of the domains not yet looked up. The
// complaint rate shows only on the rows of the providers that report complaints.
func TestExternalBroadcastReportHoldsEveryDomainAsNotLookedUpBeforeTheLookup(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMailResolver(providerMixExchangers()))
	c := gothamReader(t, env)

	got, err := c.EmailBroadcastsReport(t.Context(), gothamReport)

	require.NoError(t, err)
	reporting := externalapi.NewNilRateTriple(undefined)
	assert.Equal(t, []externalapi.MailboxProviderFigures{
		emptyRow(externalapi.MailboxProviderGmail, silent),
		emptyRow(externalapi.MailboxProviderMicrosoftConsumer, reporting),
		emptyRow(externalapi.MailboxProviderMicrosoft365, silent),
		emptyRow(externalapi.MailboxProviderYahoo, reporting),
		emptyRow(externalapi.MailboxProviderIcloud, silent),
		emptyRow(externalapi.MailboxProviderOther, silent),
		{
			Provider:  externalapi.NilMailboxProvider{Null: true},
			Delivered: triple(3, 4, 0.75), Bounced: triple(1, 4, 0.25), Clicked: triple(1, 3, 1.0/3),
			ComplainedCount: 1, ComplaintRate: silent,
		},
	}, got.MailboxProviders)
}

// After the lookup the Google-hosted and Yahoo-hosted messages move to their providers' rows, and the
// rows add up to the report's own counts.
func TestExternalBroadcastReportSplitsByMailboxProvider(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMailResolver(providerMixExchangers()))
	c := gothamReader(t, env)
	env.LookUpMailboxProviders(t)

	got, err := c.EmailBroadcastsReport(t.Context(), gothamReport)

	require.NoError(t, err)
	assert.Equal(t, gothamSplit(), got.MailboxProviders)
	totals := []int32{got.SentCount, got.DeliveredCount.Value, got.BouncedCount.Value, got.ComplainedCount.Value, got.ClickedCount}
	assert.Equal(t, []int32{4, 3, 1, 1, 1}, totals, "sent, delivered, bounced, complained and clicked: what the rows add up to")
}

// A Broadcast's split is read from its messages, which are kept at any age (ADR 0215): a thousand
// days on, its rows are the ones it had.
func TestExternalBroadcastReportSplitsByMailboxProviderAtAnyAge(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithMailResolver(providerMixExchangers()), testhelper.WithClock(clock.Now))
	c := gothamReader(t, env)
	env.LookUpMailboxProviders(t)
	clock.Advance(1000 * 24 * time.Hour)

	got, err := c.EmailBroadcastsReport(t.Context(), gothamReport)

	require.NoError(t, err)
	assert.Equal(t, gothamSplit(), got.MailboxProviders)
}

// Off email there is no domain to split by: the report has no provider rows.
func TestExternalBroadcastReportHasNoProviderRowsOffEmail(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.LacunaID, apitokens.ScopeBroadcastsRead))
	params := externalapi.SMSBroadcastsReportParams{BroadcastID: entityIDString(fixtures.BroadcastLacunaSmsHelloID)}

	got, err := c.SMSBroadcastsReport(t.Context(), params)

	require.NoError(t, err)
	assert.Nil(t, got.MailboxProviders)
}

// An email Broadcast that sent nothing has a row per provider and one for the domains not yet looked up,
// each over nothing.
func TestExternalBroadcastReportThatSentNothingHasEmptyProviderRows(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead)
	params := externalapi.EmailBroadcastsReportParams{BroadcastID: entityIDString(fixtures.BroadcastSentViaArchivedIntegrationID)}

	got, err := c.EmailBroadcastsReport(t.Context(), params)

	require.NoError(t, err)
	reporting := externalapi.NewNilRateTriple(undefined)
	assert.Equal(t, []externalapi.MailboxProviderFigures{
		emptyRow(externalapi.MailboxProviderGmail, silent),
		emptyRow(externalapi.MailboxProviderMicrosoftConsumer, reporting),
		emptyRow(externalapi.MailboxProviderMicrosoft365, silent),
		emptyRow(externalapi.MailboxProviderYahoo, reporting),
		emptyRow(externalapi.MailboxProviderIcloud, silent),
		emptyRow(externalapi.MailboxProviderOther, silent),
		{
			Provider:  externalapi.NilMailboxProvider{Null: true},
			Delivered: undefined, Bounced: undefined, Clicked: undefined, ComplaintRate: silent,
		},
	}, got.MailboxProviders)
}
