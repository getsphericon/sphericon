package outboundmessages_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/consentorder"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/twilio/twiliotest"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
	"github.com/getsphericon/sphericon/internal/vocabulary/zonejudgment"
)

// The Sending window (ADR 0134) at the Outbound send seam: a marketing text goes out only while the
// Workspace's window is open in every zone the recipient may be in, and waits for it otherwise. The
// fixture windows hold the hours each test needs: a test names its Workspace. The texters have
// Boston numbers, in New York's zone alone. The Instance runs on the test's clock, set to a moment
// after the real one, so the fixtures' times keep their meaning.

// windowStack is a fixture Workspace a Sending window test runs in, with the account of its SMS
// Integration.
type windowStack struct {
	ws, integration int64
	sid, token      string
}

// The fixture Workspaces of the Sending window tests: one whose SMS window is 8:00 to 20:00 and one
// from 9:00 to 12:00, each under the cap of three texts a day.
var (
	window820  = windowStack{fixtures.DomWindow820ID, fixtures.IntegrationDomWindow820SmsID, "AC00000000000000000000000000950101", "fixturedomwindow820twilioauthtoken950101"}
	windowLate = windowStack{fixtures.DomWindowLateID, fixtures.IntegrationDomWindowLateSmsID, "AC00000000000000000000000000950102", "fixturedomwindowlatetwilioauthtoken950102"}
)

// windowTest is a test of a Workspace's Sending window on the Instance's clock.
type windowTest struct {
	env     *testhelper.TestEnv
	clock   *testhelper.Clock
	account testhelper.TwilioAccount
	ws      int64
}

func newWindowTest(t *testing.T, at time.Time, st windowStack) *windowTest {
	t.Helper()
	c := testhelper.NewClock(at)
	env := testhelper.Setup(t, testhelper.WithClock(c.Now))
	return &windowTest{env: env, clock: c, ws: st.ws, account: env.FixtureTwilio(t, fixtures.DomCap1OwnerEmail, st.ws, st.integration, st.sid, st.token)}
}

// broadcast is the SMS Broadcast of the Workspace.
func (wt *windowTest) broadcast() int64 {
	return map[int64]int64{
		fixtures.DomWindow820ID:  fixtures.BroadcastDomWindow820SmsID,
		fixtures.DomWindowLateID: fixtures.BroadcastDomWindowLateSmsID,
	}[wt.ws]
}

func (wt *windowTest) scope() *ent.Scoped { return wt.env.DB.Scoped(wt.ws) }

// newYork is the zone of the texters' numbers.
var newYork = lo.Must(time.LoadLocation("America/New_York"))

// tomorrowAt is hour o'clock in loc on the day after today there: a moment after the real one.
func tomorrowAt(loc *time.Location, hour int) time.Time {
	return sameDayAt(time.Now().In(loc).AddDate(0, 0, 1), hour)
}

// sameDayAt is hour o'clock on the day t reads in its location.
func sameDayAt(t time.Time, hour int) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), hour, 0, 0, 0, t.Location())
}

// text sends the Workspace's Broadcast text under key to the Contact's number now, and requires no error.
func (wt *windowTest) text(t *testing.T, contactID int64, key string) outboundmessages.Result {
	t.Helper()
	c := wt.env.Unscoped.Contact.GetX(t.Context(), contactID)
	id := testhelper.Key(wt.account.Integration.ID)
	// test writes: Send is the operation under test: every caller asserts whether the sending window lets it through
	res, err := testhelper.Module[*outboundmessages.Module](wt.env).Send(t.Context(), wt.scope(), outboundmessages.Request{
		Ref: outboundmessages.BroadcastRef{BroadcastID: wt.broadcast()}, Key: key,
		Destination: lo.FromPtr(c.Phone), Contact: c, Content: outboundmessages.SMSContent{Text: "Sale"}, IntegrationID: &id,
	})
	require.NoError(t, err)
	return res
}

// message is the Workspace's Outbound message under key, nil when none is recorded.
func (wt *windowTest) message(t *testing.T, key string) *ent.OutboundMessage {
	t.Helper()
	msg, err := wt.env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.WorkspaceID(wt.ws), outboundmessage.IdempotencyKey(key)).Only(t.Context())
	if ent.IsNotFound(err) {
		return nil
	}
	require.NoError(t, err)
	return msg
}

// readsAt reports whether t reads as hour:00 in loc.
func readsAt(t time.Time, loc *time.Location, hour int) bool {
	local := t.In(loc)
	return local.Hour() == hour && local.Minute() == 0 && local.Second() == 0
}

// nextAt is the first hour o'clock in loc after t.
func nextAt(t time.Time, loc *time.Location, hour int) time.Time {
	at := sameDayAt(t.In(loc), hour)
	return lo.Ternary(at.After(t), at, sameDayAt(t.In(loc).AddDate(0, 0, 1), hour))
}

// Ada's number holds the Workspace's cap of three texts a day (fixture sends as the run starts), and
// the window is 8:00 to 20:00. A text at the first 22:00 after them, inside their day, is not read
// against the cap: the window, read first, defers it until 8:00 the next morning, and nothing is
// recorded. At the first opening after the earlier texts have aged out of the cap, it is sent.
func TestATextAt22InItsZoneIsDeferredUntil8ThereAndThenSentUnderTheCap(t *testing.T) {
	wt := newWindowTest(t, time.Now(), window820)
	earlier := wt.env.FixturesNow()
	night := nextAt(earlier, newYork, 22)
	wt.clock.Set(night)

	waits := wt.text(t, fixtures.ContactDomWindow820AdaBostonID, "window:night")

	assert.Equal(t, outboundmessages.Deferral, waits.Outcome)
	assert.Equal(t, deferralcause.SendingWindow, waits.Cause)
	assert.WithinDuration(t, nextAt(night, newYork, 8), waits.Until, 0, "until 8:00 the next morning in New York")
	deferred := wt.message(t, "window:night")
	assert.Nil(t, deferred, "a Deferral records nothing")
	assert.Empty(t, wt.env.Twilio.Messages(), "nothing went to the provider")

	wt.clock.Set(nextAt(earlier.Add(24*time.Hour), newYork, 8))
	sent := wt.text(t, fixtures.ContactDomWindow820AdaBostonID, "window:night")

	assert.Equal(t, outboundmessages.Sent, sent.Outcome)
	sentTexts := providerIDsOf(t, wt.env, sent.MessageID)
	texts := wt.env.Twilio.Messages()
	assert.Equal(t, sentTexts, textSIDs(texts))
	msg := wt.message(t, "window:night")
	require.NotNil(t, msg)
	assert.Equal(t, zonejudgment.OneZone, msg.WindowZones, "a Boston number is judged by New York alone")
}

// Ada texted STOP overnight: when her window opens, the text that waited is read again from the top
// and Skipped for her opt-out, not sent.
func TestATextThatWaitedForTheWindowIsSkippedForASTOPReceivedOvernight(t *testing.T) {
	night := tomorrowAt(newYork, 22)
	wt := newWindowTest(t, night, window820)
	waits := wt.text(t, fixtures.ContactDomWindow820AdaBostonID, "window:stop")
	require.Equal(t, outboundmessages.Deferral, waits.Outcome)
	// The transition under test: Ada texts STOP between the deferral and the window opening.
	// test writes: the STOP received overnight is the operation under test: the waiting text must be skipped
	_, err := testhelper.Module[*unsubscribes.Module](wt.env).AddSMS(t.Context(), wt.scope(), unsubscribes.AddSMSInput{
		Number: fixtures.ContactDomWindow820AdaBostonPhone, Via: unsubscribevia.Keyword, At: consentorder.At(wt.clock.Now()),
	})
	require.NoError(t, err)

	wt.clock.Set(waits.Until)
	res := wt.text(t, fixtures.ContactDomWindow820AdaBostonID, "window:stop")

	assert.Equal(t, outboundmessages.Skipped, res.Outcome)
	assert.Equal(t, skipreason.UnsubscribedEverything, res.SkippedReason)
	assert.Empty(t, wt.env.Twilio.Messages())
}

var honolulu = lo.Must(time.LoadLocation("Pacific/Honolulu"))

// A toll-free number is judged by every zone of the United States, Honolulu's included: at 9:00 in
// New York it is night there, so the text waits until 8:00 in Honolulu.
func TestATextToANumberWhosePrefixMapsNoZoneWaitsForEveryZoneOfItsCountry(t *testing.T) {
	wt := newWindowTest(t, tomorrowAt(newYork, 9), window820)

	res := wt.text(t, fixtures.ContactDomWindow820AdaTollFreeID, "window:toll-free")

	assert.Equal(t, outboundmessages.Deferral, res.Outcome)
	assert.True(t, readsAt(res.Until, honolulu, 8), "until 8:00 in Honolulu: %s", res.Until.In(honolulu))
}

// From 9:00 to 12:00, New York and Honolulu are never open at once: a toll-free number has no local
// time, and its text is Skipped with the reason, recorded under its key.
func TestATextToANumberWhoseZonesNeverShareAnOpenMomentIsSkippedWithNoLocalTime(t *testing.T) {
	wt := newWindowTest(t, tomorrowAt(newYork, 10), windowLate)

	res := wt.text(t, fixtures.ContactDomWindowLateAdaTollFreeID, "window:nowhere")

	assert.Equal(t, outboundmessages.Skipped, res.Outcome)
	assert.Equal(t, skipreason.NoLocalTime, res.SkippedReason)
	msg := wt.message(t, "window:nowhere")
	require.NotNil(t, msg)
	assert.Equal(t, skipreason.NoLocalTime, lo.FromPtr(msg.SkippedReason))
	assert.Equal(t, zonejudgment.SeveralZones, msg.WindowZones)
	assert.Empty(t, wt.env.Twilio.Messages())
}

// Ada's global service number is in no zone, and her time zone says New York: the window is judged
// there alone, so at 22:00 in New York her text waits until 8:00 there, and then goes, judged by
// one zone.
func TestATextToANumberInNoZoneIsJudgedByTheContactsZone(t *testing.T) {
	wt := newWindowTest(t, tomorrowAt(newYork, 22), window820)

	waits := wt.text(t, fixtures.ContactDomWindow820AdaGlobalNewYorkID, "window:global")
	wt.clock.Set(waits.Until)
	sent := wt.text(t, fixtures.ContactDomWindow820AdaGlobalNewYorkID, "window:global")

	assert.Equal(t, outboundmessages.Deferral, waits.Outcome)
	assert.True(t, readsAt(waits.Until, newYork, 8), "until 8:00 in New York: %s", waits.Until.In(newYork))
	assert.Equal(t, outboundmessages.Sent, sent.Outcome)
	msg := wt.message(t, "window:global")
	require.NotNil(t, msg)
	assert.Equal(t, zonejudgment.OneZone, msg.WindowZones)
}

// Without a time zone of hers, Ada's global service number is in no zone at all: her text has no
// local time, and its message says no zone judged it.
func TestATextToANumberInNoZoneOfAContactWithoutOneIsSkippedWithNoLocalTime(t *testing.T) {
	wt := newWindowTest(t, tomorrowAt(newYork, 10), window820)

	res := wt.text(t, fixtures.ContactDomWindow820AdaGlobalID, "window:global-alone")

	assert.Equal(t, outboundmessages.Skipped, res.Outcome)
	assert.Equal(t, skipreason.NoLocalTime, res.SkippedReason)
	msg := wt.message(t, "window:global-alone")
	require.NotNil(t, msg)
	assert.Equal(t, zonejudgment.NoZone, msg.WindowZones)
}

// At 22:00 in New York it is noon in Tokyo: a Contact whose time zone says Tokyo does not open the
// window her Boston number keeps closed. Her text waits for a moment open in both: 8:00 in Tokyo.
func TestAContactsTimeZoneThatIsOpenWhereHerNumberIsClosedDoesNotSendThen(t *testing.T) {
	wt := newWindowTest(t, tomorrowAt(newYork, 22), window820)

	res := wt.text(t, fixtures.ContactDomWindow820AdaTokyoID, "window:tokyo")

	assert.Equal(t, outboundmessages.Deferral, res.Outcome)
	tokyo := lo.Must(time.LoadLocation("Asia/Tokyo"))
	assert.True(t, readsAt(res.Until, tokyo, 8), "until 8:00 in Tokyo: %s", res.Until.In(tokyo))
	assert.Empty(t, wt.env.Twilio.Messages())
}

// A time zone the zone database does not know counts for nothing: at 10:00 in New York the text
// goes.
func TestAContactsTimeZoneThatIsNoZoneIsIgnored(t *testing.T) {
	wt := newWindowTest(t, tomorrowAt(newYork, 10), window820)

	res := wt.text(t, fixtures.ContactDomWindow820AdaMarsID, "window:mars")

	assert.Equal(t, outboundmessages.Sent, res.Outcome)
}

// A Test send goes to the number its author types: no window holds it, at any hour.
func TestATestSendAtNightGoesOut(t *testing.T) {
	wt := newWindowTest(t, tomorrowAt(newYork, 3), window820)
	b := wt.env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastDomWindow820SmsID)

	err := testhelper.Module[*outboundmessages.Module](wt.env).SendSMSBroadcastTest(t.Context(), wt.scope(), outboundmessages.BroadcastTest{Content: outboundmessages.SMSContent{Text: lo.FromPtr(b.Text), NoLinkTracking: !b.LinkTracking}, IntegrationID: b.IntegrationID}, outboundmessages.SMSTestAddress{Phone: fixtures.ContactDomWindow820AdaBostonPhone})

	require.NoError(t, err)
	texts := wt.env.Twilio.Messages()
	tos := lo.Map(texts, func(m twiliotest.Message, _ int) string { return m.To })
	assert.Equal(t, []string{fixtures.ContactDomWindow820AdaBostonPhone}, tos)
}

// No law sets hours for email: a marketing email at 3:00 goes, whatever the texts' window. DomWindow820's
// window is closed at that hour.
func TestAMarketingEmailAtNightGoesOut(t *testing.T) {
	wt := newWindowTest(t, tomorrowAt(newYork, 3), window820)

	res, err := testhelper.Module[*outboundmessages.Module](wt.env).Send(t.Context(), wt.scope(), marketing(t, wt.env, "window:email", fixtures.ContactDomWindow820ID))

	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Sent, res.Outcome)
	msg := byKeyIn(t, wt.env, wt.ws, "window:email")
	assert.Equal(t, zonejudgment.Unjudged, msg.WindowZones, "no window held it")
}
