package analyticsreport_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// Oceanic's fixtures are of 4-10 March 2026 and the week before (outbound_messages.yml, events.yml).
var oceanicNow = time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)

func whatsAppOfOceanic(t *testing.T, env *testhelper.TestEnv) *analyticsreport.WhatsAppReport {
	t.Helper()
	m := newReport(env, func() time.Time { return oceanicNow })
	report, err := m.WhatsApp(t.Context(), env.DB.Scoped(fixtures.OceanicID), reportday.Last(7))
	require.NoError(t, err)
	return report
}

// Four messages went out: a clicked one delivered and read, a delivered one, an untracked one read
// with no delivery report, which counts as delivered, and one Meta did not deliver. One failed and
// one was skipped. The texts beside them count nowhere here.
func TestTheWhatsAppReportCountsOnlyTheWorkspacesWhatsAppMessages(t *testing.T) {
	env := testhelper.Setup(t)

	report := whatsAppOfOceanic(t, env)

	got := report.Current
	got.From, got.To = "", ""
	assert.Equal(t, analyticsreport.WhatsAppPeriod{
		ChannelPeriod: analyticsreport.ChannelPeriod{
			Sent:     4,
			Surfaces: analyticsreport.Surfaces{Broadcast: 1, Automation: 3},
			Cohort:   analyticsreport.ClickCohort{Tracked: 3, Clicked: 1, Untracked: 1, ClickRate: float32(1) / 3},
		},
		Delivered:        3,
		Read:             2,
		Undelivered:      1,
		UndeliveredRate:  0.25,
		UndeliveredCodes: []analyticsreport.UndeliveredCode{{Code: new("131049"), Messages: 1}},
		Failed:           1,
		Skipped:          1,
		Unsubscribed:     1,
		Received:         1,
	}, got)
}

func TestTheWhatsAppReportReadsThePeriodJustBeforeTheWindowToo(t *testing.T) {
	env := testhelper.Setup(t)

	report := whatsAppOfOceanic(t, env)

	got := report.Previous
	got.From, got.To = "", ""
	assert.Equal(t, analyticsreport.WhatsAppPeriod{
		ChannelPeriod: analyticsreport.ChannelPeriod{
			Sent:     1,
			Surfaces: analyticsreport.Surfaces{Automation: 1},
			Cohort:   analyticsreport.ClickCohort{Tracked: 1},
		},
		Delivered:        1,
		UndeliveredCodes: []analyticsreport.UndeliveredCode{},
		Failed:           1,
	}, got)
}

func TestTheWhatsAppSeriesIsOnTheDayEachMessageWasSent(t *testing.T) {
	env := testhelper.Setup(t)

	report := whatsAppOfOceanic(t, env)

	byDay := lo.KeyBy(report.Series, func(p analyticsreport.WhatsAppPoint) string { return p.From })
	assert.Equal(t, analyticsreport.WhatsAppPoint{From: "2026-03-06", To: "2026-03-06", Sent: 2, Clicked: 1}, byDay["2026-03-06"])
	assert.Equal(t, analyticsreport.WhatsAppPoint{From: "2026-03-08", To: "2026-03-08", Sent: 1, Undelivered: 1}, byDay["2026-03-08"])
}

// The Workspace has no Integration: each Channel has a row for what it sent, and WhatsApp's reads are
// in no other row.
func TestTheOverviewHasAWhatsAppRowOfItsOwn(t *testing.T) {
	env := testhelper.Setup(t)

	ov, err := newReport(env, func() time.Time { return oceanicNow }).Overview(t.Context(), env.DB.Scoped(fixtures.OceanicID), reportday.Last(7))

	require.NoError(t, err)
	order := rowChannels(ov)
	assert.Equal(t, []channels.Channel{channels.SMS, channels.WhatsApp}, order)
	row := rowOf(t, ov, channels.WhatsApp).Current
	assert.Equal(t, []int{4, 3, 1, 1}, []int{row.Sent, row.Tracked, row.Clicked, row.Unsubscribed})
}

// Ana and Bo are confirmed on WhatsApp; Cy left it, Di is confirmed for texts alone and Ed for
// nothing. The flow counts whatsapp.confirmed and whatsapp.unsubscribed, not the text Confirmation.
func TestSubscribedPeopleCountsWhatsAppsOwnConsent(t *testing.T) {
	env := testhelper.Setup(t)

	report := subscribedAt(t, env, fixtures.OceanicID, reportday.Last(7), oceanicNow)

	current := currentOf(report)
	assert.Equal(t, map[channels.Channel]int{channels.Email: 0, channels.Telegram: 0, channels.SMS: 1, channels.WhatsApp: 2}, current)
	assert.Equal(t, []analyticsreport.SubscribedPoint{
		{From: "2026-03-04", To: "2026-03-04"},
		{From: "2026-03-05", To: "2026-03-05", Subscribed: 1, Net: 1},
		{From: "2026-03-06", To: "2026-03-06", Subscribed: 2, Net: 2},
		{From: "2026-03-07", To: "2026-03-07"},
		{From: "2026-03-08", To: "2026-03-08", Unsubscribed: 1, Net: -1},
		{From: "2026-03-09", To: "2026-03-09"},
		{From: "2026-03-10", To: "2026-03-10"},
	}, subscribedOn(report, channels.WhatsApp).Series)
}

// The Results, which the external API answers, hold the same figures.
func TestTheResultsHoldWhatsAppsFigures(t *testing.T) {
	env := testhelper.Setup(t)

	results, err := newReport(env, func() time.Time { return oceanicNow }).Results(t.Context(), env.DB.Scoped(fixtures.OceanicID), analyticsreport.ResultsInput{Period: reportday.Last(7)})

	require.NoError(t, err)
	row := resultsRow(t, results, channels.WhatsApp)
	got := row.WhatsApp.Current
	assert.Equal(t, []int{4, 3, 2, 1, 1, 1}, []int{got.Sent, got.Delivered, got.Read, got.Undelivered, got.Failed, got.Skipped})
	assert.Equal(t, analyticsreport.Flow{Subscribed: 3, Unsubscribed: 1}, got.Flow)
	assert.Equal(t, 2, row.Reachable)
}
