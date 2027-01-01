package analyticsreport_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
)

func subscribedAt(t *testing.T, env *testhelper.TestEnv, ws int64, p reportday.Period, now time.Time) *analyticsreport.SubscribedPeople {
	t.Helper()
	m := newReport(env, func() time.Time { return now })
	report, err := m.SubscribedPeople(t.Context(), scoped.New(env.DB, ws), p)
	require.NoError(t, err)
	return report
}

// subscribedOn is the part of the report about ch; the zero part when the report has none, which
// the assertion on it then shows.
func subscribedOn(report *analyticsreport.SubscribedPeople, ch channels.Channel) analyticsreport.ChannelSubscribers {
	part, _ := lo.Find(report.Channels, func(c analyticsreport.ChannelSubscribers) bool { return c.Channel == ch })
	return part
}

// subscribedByDay is the points of a Channel's flow by their date.
func subscribedByDay(part analyticsreport.ChannelSubscribers) map[string]analyticsreport.SubscribedPoint {
	return lo.KeyBy(part.Series, func(p analyticsreport.SubscribedPoint) string { return p.From })
}

// currentOf is each Channel's current number.
func currentOf(report *analyticsreport.SubscribedPeople) map[channels.Channel]int {
	return lo.SliceToMap(report.Channels, func(c analyticsreport.ChannelSubscribers) (channels.Channel, int) { return c.Channel, c.Current })
}

// The report has a part per Channel, in the order email, Telegram, SMS, WhatsApp.
func TestSubscribedPeopleHasAPartPerChannel(t *testing.T) {
	env := testhelper.Setup(t)
	report := subscribedAt(t, env, fixtures.GothamID, reportday.Last(7), time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC))

	got := lo.Map(report.Channels, func(c analyticsreport.ChannelSubscribers, _ int) channels.Channel { return c.Channel })

	assert.Equal(t, []channels.Channel{channels.Email, channels.Telegram, channels.SMS, channels.WhatsApp}, got)
}

// Fixtures (Gotham, America/New_York), the window being 4-10 March 2026. Email's subscribed is the
// email.confirmed Event, its unsubscribed the email.unsubscribed Event, each on the Report day of
// its occurred_at: 6 March one confirmed,
// 7 March one (23:59 EST), 8 March two confirmed and one unsubscribed (the midnight EST one, the
// 23:59 EDT one and the 01:00 one), 9 March one confirmed (backfilled: recorded on the 10th) and
// one unsubscribed (midnight EDT). A signup Event, an unsubscribe from February and the SMS and
// Telegram consent Events count nowhere in email's flow.
//
// A Contact created with marketing allowed adds nothing of its own: Absence means subscribed
// (GLOSSARY "Unsubscribe"), a Contact has no marketing flag, and the email.confirmed Event is
// the one record of a person subscribing, so counting creations too would count them twice.
func TestEmailsSubscribedAndUnsubscribedAreCountedPerReportDay(t *testing.T) {
	env := testhelper.Setup(t)
	report := subscribedAt(t, env, fixtures.GothamID, reportday.Last(7), time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC))

	want := []analyticsreport.SubscribedPoint{
		{From: "2026-03-04", To: "2026-03-04"},
		{From: "2026-03-05", To: "2026-03-05"},
		{From: "2026-03-06", To: "2026-03-06", Subscribed: 1, Net: 1},
		{From: "2026-03-07", To: "2026-03-07", Subscribed: 1, Net: 1},
		{From: "2026-03-08", To: "2026-03-08", Subscribed: 2, Unsubscribed: 1, Net: 1},
		{From: "2026-03-09", To: "2026-03-09", Subscribed: 1, Unsubscribed: 1, Net: 0},
		{From: "2026-03-10", To: "2026-03-10"},
	}
	assert.Equal(t, want, subscribedOn(report, channels.Email).Series)
}

// Each Channel's flow counts its own Events (ADR 0211), Gotham, 4-10 March 2026: SMS a confirmation
// on 6 March (sms.confirmed) and a STOP on 8 March (sms.unsubscribed); Telegram a chat bound on 7
// March (23:30 EST), and on 9 March a return by /start (telegram.resubscribed) and a stop.
func TestEachChannelsFlowCountsItsOwnEvents(t *testing.T) {
	env := testhelper.Setup(t)
	report := subscribedAt(t, env, fixtures.GothamID, reportday.Last(7), time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC))

	sms := []analyticsreport.SubscribedPoint{
		{From: "2026-03-04", To: "2026-03-04"},
		{From: "2026-03-05", To: "2026-03-05"},
		{From: "2026-03-06", To: "2026-03-06", Subscribed: 1, Net: 1},
		{From: "2026-03-07", To: "2026-03-07"},
		{From: "2026-03-08", To: "2026-03-08", Unsubscribed: 1, Net: -1},
		{From: "2026-03-09", To: "2026-03-09"},
		{From: "2026-03-10", To: "2026-03-10"},
	}
	telegram := []analyticsreport.SubscribedPoint{
		{From: "2026-03-04", To: "2026-03-04"},
		{From: "2026-03-05", To: "2026-03-05"},
		{From: "2026-03-06", To: "2026-03-06"},
		{From: "2026-03-07", To: "2026-03-07", Subscribed: 1, Net: 1},
		{From: "2026-03-08", To: "2026-03-08"},
		{From: "2026-03-09", To: "2026-03-09", Subscribed: 1, Unsubscribed: 1, Net: 0},
		{From: "2026-03-10", To: "2026-03-10"},
	}
	assert.Equal(t, sms, subscribedOn(report, channels.SMS).Series)
	assert.Equal(t, telegram, subscribedOn(report, channels.Telegram).Series)
}

func TestAZoneChangeMovesSubscriptionsToOtherDays(t *testing.T) {
	env := testhelper.Setup(t)
	now := time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)
	inNewYork := subscribedAt(t, env, fixtures.GothamID, reportday.Last(7), now)

	// The zone change is the transition under test: the report re-buckets its whole history the moment the zone changes.
	// test writes: the zone change is the operation under test: it must move the subscriptions to other days
	_, err := testhelper.Module[*workspaces.Module](env).SetTimezone(t.Context(), scoped.New(env.DB, fixtures.GothamID), nil, "UTC")
	require.NoError(t, err)
	inUTC := subscribedAt(t, env, fixtures.GothamID, reportday.Last(7), now)
	email, emailInUTC := subscribedByDay(subscribedOn(inNewYork, channels.Email)), subscribedByDay(subscribedOn(inUTC, channels.Email))
	telegram, telegramInUTC := subscribedByDay(subscribedOn(inNewYork, channels.Telegram)), subscribedByDay(subscribedOn(inUTC, channels.Telegram))

	assert.Equal(t, 1, email["2026-03-07"].Subscribed, "23:59 EST on the 7th")
	assert.Equal(t, 0, emailInUTC["2026-03-07"].Subscribed, "23:59 EST on the 7th is the 8th in UTC")
	assert.Equal(t, 2, emailInUTC["2026-03-08"].Subscribed)
	assert.Equal(t, 2, emailInUTC["2026-03-09"].Subscribed)
	assert.Equal(t, 1, telegram["2026-03-07"].Subscribed, "the chat bound at 23:30 EST on the 7th")
	assert.Equal(t, 1, telegramInUTC["2026-03-08"].Subscribed, "is bound on the 8th in UTC")
}

func TestAWorkspaceWithoutSubscriptionChangesHasAZeroFilledSeriesOnEveryChannel(t *testing.T) {
	env := testhelper.Setup(t)
	report := subscribedAt(t, env, fixtures.GothamID, reportday.Last(30), time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC))

	zeros := lo.Map(testhelper.TrailingDays(time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC), 30), func(day string, _ int) analyticsreport.SubscribedPoint {
		return analyticsreport.SubscribedPoint{From: day, To: day}
	})
	assert.Equal(t, zeros, subscribedOn(report, channels.Email).Series)
	assert.Equal(t, zeros, subscribedOn(report, channels.Telegram).Series)
	assert.Equal(t, zeros, subscribedOn(report, channels.SMS).Series)
	assert.Equal(t, zeros, subscribedOn(report, channels.WhatsApp).Series)
}

// The current number of a Channel is the Contacts a marketing Broadcast on it would reach now, read
// from state (ADR 0211). Tyrell's eligibility matrix (contacts.yml): on email the clean Contact, the
// one opted out of an Automation only and the confirmed one, not the suppressed ones, nor those
// opted out of everything or of Broadcasts; on SMS the confirmed phone only, not the clean phone,
// which has no Confirmation, nor the one with a Confirmation and a STOP; on Telegram nobody, the
// Workspace having no bot.
func TestTheCurrentNumberIsTheContactsABroadcastOnTheChannelWouldReach(t *testing.T) {
	env := testhelper.Setup(t)

	report, err := newReport(env, env.FixturesNow).SubscribedPeople(t.Context(), scoped.New(env.DB, fixtures.TyrellID), reportday.Last(7))

	require.NoError(t, err)
	assert.Equal(t, map[channels.Channel]int{channels.Email: 3, channels.Telegram: 0, channels.SMS: 1, channels.WhatsApp: 0}, currentOf(report))
}

// Lacuna's Contacts have no email, so none is in email's number. On SMS its four confirmed phones,
// not the unconfirmed one nor the suppressed one. On Telegram a Contact counts once however many
// eligible Bindings it has on the Workspace's bots: Tia (two chats on the first bot), Ben, Eve, Fay
// and Cal (on the second and the third), not Sid, whose one chat stopped Broadcasts.
func TestTheCurrentNumberCountsAContactOnceAcrossTheWorkspacesBots(t *testing.T) {
	env := testhelper.Setup(t)

	report, err := newReport(env, env.FixturesNow).SubscribedPeople(t.Context(), scoped.New(env.DB, fixtures.LacunaID), reportday.Last(7))

	require.NoError(t, err)
	assert.Equal(t, map[channels.Channel]int{channels.Email: 0, channels.Telegram: 5, channels.SMS: 4, channels.WhatsApp: 0}, currentOf(report))
}

// A bot that cannot send reaches nobody: the Bindings of a disabled bot leave Telegram's number.
// Benched's first bot is disabled, so only Cal is left, on its second.
func TestTheCurrentNumberLeavesOutTheBindingsOfADisabledBot(t *testing.T) {
	env := testhelper.Setup(t)

	report, err := newReport(env, env.FixturesNow).SubscribedPeople(t.Context(), scoped.New(env.DB, fixtures.BenchedID), reportday.Last(7))

	require.NoError(t, err)
	assert.Equal(t, 1, currentOf(report)[channels.Telegram])
}

// An address change carries the Contact's Unsubscribes to the new address, which is no unsubscribe:
// Subscribed people counts no one as unsubscribing (ADR 0265). Fixtures: Stark's Contact whose
// address holds opt-outs.
func TestACarriedUnsubscribeIsNotCountedAsAnUnsubscribe(t *testing.T) {
	env := testhelper.Setup(t)
	now := time.Now()
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.StarkID)
	id := int64(fixtures.ContactFollowedEmailID)
	unsubscribedIn := func() int {
		part := subscribedOn(subscribedAt(t, env, fixtures.StarkID, reportday.Last(7), now.Add(time.Hour)), channels.Email)
		return lo.SumBy(part.Series, func(p analyticsreport.SubscribedPoint) int { return p.Unsubscribed })
	}
	before := unsubscribedIn()

	// test writes: the address change is the operation under test: it carries the opt-outs and must count none
	_, err := testhelper.Module[*contacts.Module](env).Update(ctx, s, id, contacts.UpdateInput{
		Origin: createdvia.Manual, Revision: new(testhelper.ContactRevisionIn(ctx, t, s, id)), Email: patch.Set("moved@followed.example.com"),
	})
	require.NoError(t, err)

	assert.Equal(t, before, unsubscribedIn())
}
