package reputation_test

import (
	"context"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/sendingdomain"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/mailboxprovider"
)

const day = 24 * time.Hour

// ratesOf is the module with the Complaint rate's floor at floor.
func ratesOf(floor int) *reputation.Module {
	return reputation.New(floor, time.Now)
}

func byDomain(t *testing.T, rates []reputation.DomainRates) map[string]reputation.DomainRates {
	t.Helper()
	out := map[string]reputation.DomainRates{}
	for _, r := range rates {
		out[r.Domain.Domain] = r
	}
	return out
}

// Fixtures (events.yml): in the trailing 7 days mail.acme.com has 8 sent, 1 hard
// bounce (a soft one is excluded), 6 delivered, 5 of them to a provider that reports complaints,
// and 1 complaint; older events fall outside.
func TestRatesOverTheTrailingWindow(t *testing.T) {
	env := testhelper.Setup(t)
	rates, err := ratesOf(1).Rates(t.Context(), env.DB.Scoped(fixtures.AcmeID), reputation.Trailing(7*day, time.Now()))
	require.NoError(t, err)

	mail := byDomain(t, rates)["mail.acme.com"]
	assert.Equal(t, 1, mail.Complaint.Numerator)
	assert.Equal(t, 5, mail.Complaint.Denominator, "complaints are over the counted deliveries, not sent")
	require.NotNil(t, mail.Complaint.Rate)
	assert.InDelta(t, 1.0/5.0, *mail.Complaint.Rate, 1e-9)
	assert.Equal(t, 5, mail.ComplaintCoverage.Numerator)
	assert.Equal(t, 6, mail.ComplaintCoverage.Denominator, "the delivery to a domain with no record is not counted")
	require.NotNil(t, mail.ComplaintCoverage.Rate)
	assert.InDelta(t, 5.0/6.0, *mail.ComplaintCoverage.Rate, 1e-9)
	assert.Equal(t, 1, mail.Bounce.Numerator)
	assert.Equal(t, 8, mail.Bounce.Denominator)
	require.NotNil(t, mail.Bounce.Rate)
	assert.InDelta(t, 1.0/8.0, *mail.Bounce.Rate, 1e-9)
}

// A complaint with no delivery notice in the window has no denominator: the Complaint rate is
// undefined, never infinite, while the Bounce rate (over sent) is unaffected.
func TestComplaintRateIsUndefinedWithoutDeliveryNotices(t *testing.T) {
	env := testhelper.Setup(t)
	w := reputation.Window{Since: time.Now().Add(-39*day - 12*time.Hour), Until: time.Now().Add(-39*day + 12*time.Hour)}
	rates, err := ratesOf(1).Rates(t.Context(), env.DB.Scoped(fixtures.VandelayID), w)
	require.NoError(t, err)

	mail := byDomain(t, rates)["mail.vandelay.test"]
	assert.Equal(t, 10, mail.Complaint.Numerator)
	assert.Zero(t, mail.Complaint.Denominator)
	assert.Nil(t, mail.Complaint.Rate)
	assert.Nil(t, mail.ComplaintCoverage.Rate, "nothing delivered, nothing to cover")
	assert.Equal(t, 40, mail.Bounce.Denominator)
	require.NotNil(t, mail.Bounce.Rate)
	assert.Zero(t, *mail.Bounce.Rate)
}

// Under its volume floor the Complaint rate is undefined, its counts still shown, while the Bounce
// rate over the same window keeps its value: its floor is not the Complaint rate's (ADR 0185).
func TestUnderItsFloorTheComplaintRateIsUndefinedWhileTheBounceRateIsDefined(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)
	w := reputation.Trailing(7*day, time.Now())

	under, err := ratesOf(6).Rates(t.Context(), acme, w)
	require.NoError(t, err)
	at, err := ratesOf(5).Rates(t.Context(), acme, w)
	require.NoError(t, err)

	mail := byDomain(t, under)["mail.acme.com"]
	assert.Nil(t, mail.Complaint.Rate, "5 counted deliveries are under a floor of 6")
	assert.Equal(t, 1, mail.Complaint.Numerator)
	assert.Equal(t, 5, mail.Complaint.Denominator)
	require.NotNil(t, mail.Bounce.Rate)
	assert.InDelta(t, 1.0/8.0, *mail.Bounce.Rate, 1e-9)
	require.NotNil(t, mail.ComplaintCoverage.Rate, "the share has no floor")
	reached := byDomain(t, at)["mail.acme.com"]
	require.NotNil(t, reached.Complaint.Rate, "5 counted deliveries reach a floor of 5")
	assert.InDelta(t, 1.0/5.0, *reached.Complaint.Rate, 1e-9)
}

// counts are a domain's three rates as their numerators and denominators.
type counts struct {
	complaints, counted, delivered, hard, sent int
}

func countsOf(r reputation.DomainRates) counts {
	return counts{
		complaints: r.Complaint.Numerator,
		counted:    r.Complaint.Denominator,
		delivered:  r.ComplaintCoverage.Denominator,
		hard:       r.Bounce.Numerator,
		sent:       r.Bounce.Denominator,
	}
}

// Fixtures (events.yml): one read gives each of Acme's Sending domains the figures of its own
// Events in the trailing 7 days, never another domain's.
func TestRatesCountEachDomainsOwnEvents(t *testing.T) {
	env := testhelper.Setup(t)
	rates, err := ratesOf(1).Rates(t.Context(), env.DB.Scoped(fixtures.AcmeID), reputation.Trailing(7*day, time.Now()))
	require.NoError(t, err)

	got := lo.MapValues(byDomain(t, rates), func(r reputation.DomainRates, _ string) counts { return countsOf(r) })
	assert.Equal(t, map[string]counts{
		"mail.acme.com":   {complaints: 1, counted: 5, delivered: 6, hard: 1, sent: 8},
		"launch.acme.com": {complaints: 1, counted: 5, delivered: 6, hard: 2, sent: 7},
		"lost.acme.com":   {hard: 1, sent: 1},
		"old.acme.com":    {complaints: 1, sent: 4},
		"codebasics.dev":  {counted: 2, delivered: 2, sent: 2},
		"news.acme.com":   {},
	}, got)
}

func TestRatesListsEveryDomainOrderedByIDWithUndefinedRatesForNoTraffic(t *testing.T) {
	env := testhelper.Setup(t)
	rates, err := ratesOf(1).Rates(t.Context(), env.DB.Scoped(fixtures.AcmeID), reputation.Trailing(7*day, time.Now()))
	require.NoError(t, err)

	want, err := env.DB.Scoped(fixtures.AcmeID).SendingDomain().QueryWithDiscarded().Order(ent.Asc(sendingdomain.FieldID)).IDs(t.Context())
	require.NoError(t, err)
	domainIDs := lo.Map(rates, func(r reputation.DomainRates, _ int) int64 { return r.Domain.ID })
	require.Equal(t, want, domainIDs, "every Sending domain of the Workspace, ordered by id")

	news := byDomain(t, rates)["news.acme.com"] // unverified, never sent from
	assert.Zero(t, news.Complaint.Denominator)
	assert.Nil(t, news.Complaint.Rate, "no traffic means an undefined rate, not zero")
	assert.Nil(t, news.Bounce.Rate)
}

func TestRatesWindowSelectsByTheEventsOwnTimestamp(t *testing.T) {
	env := testhelper.Setup(t)
	m := ratesOf(1)

	narrow, err := m.Rates(t.Context(), env.DB.Scoped(fixtures.AcmeID), reputation.Trailing(7*day, time.Now()))
	require.NoError(t, err)
	wide, err := m.Rates(t.Context(), env.DB.Scoped(fixtures.AcmeID), reputation.Trailing(365*day, time.Now()))
	require.NoError(t, err)

	n, w := byDomain(t, narrow)["mail.acme.com"], byDomain(t, wide)["mail.acme.com"]
	assert.Greater(t, w.Bounce.Denominator, n.Bounce.Denominator, "the 40-day-old sends join a wider window")
}

func TestRatesAreWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)
	rates, err := ratesOf(1).Rates(t.Context(), env.DB.Scoped(fixtures.GlobexID), reputation.Trailing(7*day, time.Now()))
	require.NoError(t, err)
	domains := lo.Map(rates, func(r reputation.DomainRates, _ int) string { return r.Domain.Domain })
	require.Equal(t, []string{"mail.globex.test"}, domains, "only Globex's own domain is listed")
	assert.Zero(t, rates[0].Bounce.Denominator, "Acme's events never leak into another workspace")
	assert.Nil(t, rates[0].Bounce.Rate)
}

func TestRatesReportsQueryErrors(t *testing.T) {
	env := testhelper.Setup(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := ratesOf(1).Rates(ctx, env.DB.Scoped(fixtures.AcmeID), reputation.Trailing(7*day, time.Now()))
	assert.Error(t, err)
}

// A failure while counting any of the figures aborts the whole read.
func TestRatesReportsCountErrors(t *testing.T) {
	env := testhelper.Setup(t)
	for _, n := range []int{1, 2, 3, 4, 5} {
		queries := 0
		client := env.DB
		testhelper.UnscopedOf(client).Event.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
			return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
				queries++
				if queries == n {
					return nil, assert.AnError
				}
				return next.Query(ctx, q)
			})
		}))
		_, err := ratesOf(1).Rates(t.Context(), client.Scoped(fixtures.AcmeID), reputation.Trailing(7*day, time.Now()))
		assert.ErrorIs(t, err, assert.AnError, "failing event count #%d", n)
	}
}

// TrailingRates reads the window off the module's clock: the same figures as Rates over the same
// days.
func TestTrailingRatesAreRatesOverTheClocksWindow(t *testing.T) {
	env := testhelper.Setup(t)
	m := ratesOf(1)
	scope := env.DB.Scoped(fixtures.AcmeID)

	trailing, err := m.TrailingRates(t.Context(), scope, 7)
	require.NoError(t, err)
	window, err := m.Rates(t.Context(), scope, reputation.Trailing(7*day, time.Now()))
	require.NoError(t, err)

	want, got := byDomain(t, window)["mail.acme.com"], byDomain(t, trailing)["mail.acme.com"]
	assert.Equal(t, want.Bounce, got.Bounce)
}

// rejectionDay is the window around the Sender rejections of Vandelay's fixtures (events.yml, day 51).
func rejectionDay() reputation.Window {
	return reputation.Window{Since: time.Now().Add(-1230 * time.Hour), Until: time.Now().Add(-1220 * time.Hour)}
}

func acceptsAll(int, int) bool { return true }

// Fixtures: on day 51 Vandelay sent 30 to Gmail and 10 to Yahoo. Gmail rejected 24 (22 with 5.7.26,
// 2 with 5.7.1, the latest with its own answer) and Yahoo 2 (5.7.1, and one with no code); a Test
// send's rejection at Gmail is counted nowhere.
func TestRejectedByReadsTheCountTheSendsTheCodeAndTheLatestAnswerOfEachProvider(t *testing.T) {
	env := testhelper.Setup(t)

	got, err := ratesOf(1).RejectedBy(t.Context(), env.DB.Scoped(fixtures.VandelayID), rejectionDay(), acceptsAll)

	require.NoError(t, err)
	type row struct {
		domain, code, answer string
		provider             mailboxprovider.Provider
		count, sent          int
	}
	rows := lo.Map(got, func(r reputation.Rejections, _ int) row {
		return row{r.Domain.Domain, r.Code, r.Answer, r.Provider, r.Count, r.Sent}
	})
	assert.Equal(t, []row{
		{fixtures.SendingDomainVandelayDomain, "5.7.26", "550 5.7.1 policy 44063", mailboxprovider.Gmail, 24, 30},
		{fixtures.SendingDomainVandelayDomain, "5.7.1", "554 refused, no code", mailboxprovider.Yahoo, 2, 10},
	}, rows)
}

// A provider the acceptance refuses is left out, and the acceptance is asked with the rejections
// and the sends of that provider alone.
func TestRejectedByLeavesOutTheProvidersTheAcceptanceRefuses(t *testing.T) {
	env := testhelper.Setup(t)
	atYahoo := func(rejected, sent int) bool { return rejected == 2 && sent == 10 }

	got, err := ratesOf(1).RejectedBy(t.Context(), env.DB.Scoped(fixtures.VandelayID), rejectionDay(), atYahoo)

	require.NoError(t, err)
	providers := lo.Map(got, func(r reputation.Rejections, _ int) mailboxprovider.Provider { return r.Provider })
	assert.Equal(t, []mailboxprovider.Provider{mailboxprovider.Yahoo}, providers)
}

// A Workspace reads only the rejections of its own Sending domains.
func TestRejectedByIsWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)

	got, err := ratesOf(1).RejectedBy(t.Context(), env.DB.Scoped(fixtures.AcmeID), rejectionDay(), acceptsAll)

	require.NoError(t, err)
	assert.Empty(t, got)
}
