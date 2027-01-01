package site_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

func sendingRules(t *testing.T, c *siteapi.Client, ws siteapi.EntityID) *siteapi.SiteSendingRulesResource {
	t.Helper()
	got, err := c.SiteWorkspacesGetSendingRules(t.Context(), siteapi.SiteWorkspacesGetSendingRulesParams{WorkspaceID: ws})
	require.NoError(t, err)
	return got
}

// replaceSendingRules replaces Acme's sending rules.
func replaceSendingRules(t *testing.T, c *siteapi.Client, in siteapi.SiteReplaceSendingRulesInput) (*siteapi.SiteSendingRulesResource, error) {
	t.Helper()
	// test writes: the Sending rules replacement is the operation under test: every caller asserts what it stores, its refusal or that it records nothing
	return c.SiteWorkspacesReplaceSendingRules(t.Context(), &in,
		siteapi.SiteWorkspacesReplaceSendingRulesParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
}

func capOf(ch siteapi.FrequencyCapChannel, country string, maxMessages, period int32) siteapi.FrequencyCap {
	c := siteapi.FrequencyCap{Channel: ch, Country: siteapi.NewNilCountryCode(siteapi.CountryCode(country)),
		MaxMessages:   siteapi.NewNilFrequencyCapMaxMessages(siteapi.FrequencyCapMaxMessages(maxMessages)),
		PeriodMinutes: siteapi.NewNilFrequencyCapPeriodMinutes(siteapi.FrequencyCapPeriodMinutes(period))}
	c.Country.Null = country == ""
	return c
}

// closedDay is a day a window does not open on, as it reads: with the hours a new window opens
// between.
var closedDay = siteapi.SendingWindowDay{Opens: "08:00", Closes: "20:00"}

// weekOf is a week open on days from opens to closes (HH:MM), every other day closed.
func weekOf(opens, closes siteapi.LocalTime, days ...siteapi.Weekday) siteapi.SendingWindowWeek {
	day := func(d siteapi.Weekday) siteapi.SendingWindowDay {
		if !slices.Contains(days, d) {
			return closedDay
		}
		return siteapi.SendingWindowDay{Open: true, Opens: opens, Closes: closes}
	}
	return siteapi.SendingWindowWeek{
		Monday: day(siteapi.WeekdayMonday), Tuesday: day(siteapi.WeekdayTuesday),
		Wednesday: day(siteapi.WeekdayWednesday), Thursday: day(siteapi.WeekdayThursday),
		Friday: day(siteapi.WeekdayFriday), Saturday: day(siteapi.WeekdaySaturday), Sunday: day(siteapi.WeekdaySunday),
	}
}

var everyDay = []siteapi.Weekday{siteapi.WeekdayMonday, siteapi.WeekdayTuesday, siteapi.WeekdayWednesday,
	siteapi.WeekdayThursday, siteapi.WeekdayFriday, siteapi.WeekdaySaturday, siteapi.WeekdaySunday}

var workdays = everyDay[:5]

func windowOf(country string, days siteapi.SendingWindowWeek) siteapi.SiteSendingWindow {
	w := siteapi.SiteSendingWindow{Channel: siteapi.SendingWindowChannelSMS, Country: siteapi.NewNilCountryCode(siteapi.CountryCode(country)), Days: days}
	w.Country.Null = country == ""
	return w
}

// onWhatsApp is the window w on WhatsApp.
func onWhatsApp(w siteapi.SiteSendingWindow) siteapi.SiteSendingWindow {
	w.Channel = siteapi.SendingWindowChannelWhatsapp
	return w
}

// asInput is the sending rules as a replacement names them: what a client read and sends back.
func asInput(caps []siteapi.FrequencyCap, windows []siteapi.SiteSendingWindow) siteapi.SiteReplaceSendingRulesInput {
	in := siteapi.SiteReplaceSendingRulesInput{
		FrequencyCaps:  make([]siteapi.FrequencyCapInput, 0, len(caps)),
		SendingWindows: make([]siteapi.SendingWindowInput, 0, len(windows)),
	}
	for _, c := range caps {
		in.FrequencyCaps = append(in.FrequencyCaps, siteapi.FrequencyCapInput(c))
	}
	for i := range windows {
		w, d := &windows[i], &windows[i].Days
		days := siteapi.SendingWindowWeekInput{
			Monday: dayInput(d.Monday), Tuesday: dayInput(d.Tuesday), Wednesday: dayInput(d.Wednesday),
			Thursday: dayInput(d.Thursday), Friday: dayInput(d.Friday), Saturday: dayInput(d.Saturday),
			Sunday: dayInput(d.Sunday),
		}
		in.SendingWindows = append(in.SendingWindows, siteapi.SendingWindowInput{Channel: w.Channel, Country: w.Country, Days: days})
	}
	return in
}

// dayInput is a day of a window as read, as a replacement names it.
func dayInput(d siteapi.SendingWindowDay) siteapi.SendingWindowDayInput {
	return siteapi.SendingWindowDayInput(d)
}

// The defaults: three marketing texts per 24 hours to one number, and texts and
// WhatsApp messages from 8:00 to 20:00 every day (ADR 0134, ADR 0137); email and Telegram have neither.
var (
	smsDefaultCap    = capOf(siteapi.FrequencyCapChannelSMS, "", 3, 1440)
	smsDefaultWindow = windowOf("", weekOf("08:00", "20:00", everyDay...))
)

// acmeWindow is Acme's SMS window in the fixtures: open all day, so that no test that sends a text
// is held by the hour it runs at (fixtures/sending_windows.yml). Its WhatsApp window is the same. A close at 00:00 is the day's end.
var acmeWindow = windowOf("", weekOf("00:00", "00:00", everyDay...))

func TestAWorkspaceCreatedNowHasTheDefaultCapAndWindows(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	created, err := owner.SiteWorkspacesCreate(t.Context(), &siteapi.SiteCreateWorkspaceInput{Name: "Second Brand"})
	require.NoError(t, err)

	got := sendingRules(t, owner, created.ID)

	assert.Equal(t, []siteapi.FrequencyCap{smsDefaultCap}, got.FrequencyCaps)
	assert.Equal(t, []siteapi.SiteSendingWindow{smsDefaultWindow, onWhatsApp(smsDefaultWindow)}, got.SendingWindows)
}

// An Owner caps email too, makes SMS stricter in one country and removes the cap in another, and
// narrows one country's window; every member reads the result, and the change is one Audit entry.
func TestAnOwnerReplacesTheSendingRulesAndTheChangeIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	before := sendingRules(t, owner, testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
	caps := []siteapi.FrequencyCap{
		capOf(siteapi.FrequencyCapChannelEmail, "", 5, 10080),
		smsDefaultCap,
		capOf(siteapi.FrequencyCapChannelSMS, "US", 1, 1440),
		{Channel: siteapi.FrequencyCapChannelSMS, Country: siteapi.NewNilCountryCode("DE"),
			MaxMessages: siteapi.NilFrequencyCapMaxMessages{Null: true}, PeriodMinutes: siteapi.NilFrequencyCapPeriodMinutes{Null: true}},
	}
	windows := []siteapi.SiteSendingWindow{windowOf("US", weekOf("09:00", "18:00", workdays...)), smsDefaultWindow}

	replaced, err := replaceSendingRules(t, owner, asInput(caps, windows))
	require.NoError(t, err)

	wantCaps := []siteapi.FrequencyCap{caps[0], caps[1], caps[3], caps[2]}
	// WhatsApp, which the replacement leaves out, is open all day.
	wantWindows := []siteapi.SiteSendingWindow{smsDefaultWindow, windows[0], onWhatsApp(acmeWindow)}
	assert.Equal(t, wantCaps, replaced.FrequencyCaps)
	assert.Equal(t, wantWindows, replaced.SendingWindows)
	assert.Greater(t, replaced.Revision, before.Revision)
	read := sendingRules(t, env.SiteActor(t, fixtures.MemberMaryEmail), testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
	assert.Equal(t, wantCaps, read.FrequencyCaps)
	assert.Equal(t, wantWindows, read.SendingWindows)
	published := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := lo.Map(published, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	require.Equal(t, []auditaction.Action{auditaction.WorkspaceSendingRulesChange}, actions)
	entry := published[0]
	diff, err := json.Marshal(entry.Diff)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"frequency_caps": {
			"from": [{"channel": "sms", "country": null, "maxMessages": 3, "periodMinutes": 1440}],
			"to": [
				{"channel": "email", "country": null, "maxMessages": 5, "periodMinutes": 10080},
				{"channel": "sms", "country": null, "maxMessages": 3, "periodMinutes": 1440},
				{"channel": "sms", "country": "DE", "maxMessages": null, "periodMinutes": null},
				{"channel": "sms", "country": "US", "maxMessages": 1, "periodMinutes": 1440}
			]
		},
		"sending_windows": {
			"from": [{"channel": "sms", "country": null, "hours": [
				{"day": "monday", "startMinute": 0, "endMinute": 1440}, {"day": "tuesday", "startMinute": 0, "endMinute": 1440},
				{"day": "wednesday", "startMinute": 0, "endMinute": 1440}, {"day": "thursday", "startMinute": 0, "endMinute": 1440},
				{"day": "friday", "startMinute": 0, "endMinute": 1440}, {"day": "saturday", "startMinute": 0, "endMinute": 1440},
				{"day": "sunday", "startMinute": 0, "endMinute": 1440}]},
			{"channel": "whatsapp", "country": null, "hours": [
				{"day": "monday", "startMinute": 0, "endMinute": 1440}, {"day": "tuesday", "startMinute": 0, "endMinute": 1440},
				{"day": "wednesday", "startMinute": 0, "endMinute": 1440}, {"day": "thursday", "startMinute": 0, "endMinute": 1440},
				{"day": "friday", "startMinute": 0, "endMinute": 1440}, {"day": "saturday", "startMinute": 0, "endMinute": 1440},
				{"day": "sunday", "startMinute": 0, "endMinute": 1440}]}],
			"to": [
				{"channel": "sms", "country": null, "hours": [
					{"day": "monday", "startMinute": 480, "endMinute": 1200}, {"day": "tuesday", "startMinute": 480, "endMinute": 1200},
					{"day": "wednesday", "startMinute": 480, "endMinute": 1200}, {"day": "thursday", "startMinute": 480, "endMinute": 1200},
					{"day": "friday", "startMinute": 480, "endMinute": 1200}, {"day": "saturday", "startMinute": 480, "endMinute": 1200},
					{"day": "sunday", "startMinute": 480, "endMinute": 1200}]},
				{"channel": "sms", "country": "US", "hours": [
					{"day": "monday", "startMinute": 540, "endMinute": 1080}, {"day": "tuesday", "startMinute": 540, "endMinute": 1080},
					{"day": "wednesday", "startMinute": 540, "endMinute": 1080}, {"day": "thursday", "startMinute": 540, "endMinute": 1080},
					{"day": "friday", "startMinute": 540, "endMinute": 1080}]},
				{"channel": "whatsapp", "country": null, "hours": [
					{"day": "monday", "startMinute": 0, "endMinute": 1440}, {"day": "tuesday", "startMinute": 0, "endMinute": 1440},
					{"day": "wednesday", "startMinute": 0, "endMinute": 1440}, {"day": "thursday", "startMinute": 0, "endMinute": 1440},
					{"day": "friday", "startMinute": 0, "endMinute": 1440}, {"day": "saturday", "startMinute": 0, "endMinute": 1440},
					{"day": "sunday", "startMinute": 0, "endMinute": 1440}]}
			]
		}
	}`, string(diff))
	recorded := env.AuditEntries(t, fixtures.AcmeID, auditaction.WorkspaceSendingRulesChange)
	actors := lo.Map(recorded, func(e *events.AuditEntry, _ int) string { return e.Actor.Name })
	assert.Equal(t, []string{fixtures.OwnerJohnName}, actors)
}

// Removing every cap leaves the Workspace with none, and the window's change alone is what the
// Audit entry names when the caps stay.
func TestAnAuditEntryNamesOnlyTheListThatChanged(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := replaceSendingRules(t, owner, asInput([]siteapi.FrequencyCap{smsDefaultCap},
		[]siteapi.SiteSendingWindow{windowOf("", weekOf("08:00", "21:00", everyDay...))}))
	require.NoError(t, err)

	published := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := lo.Map(published, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	require.Equal(t, []auditaction.Action{auditaction.WorkspaceSendingRulesChange}, actions)
	assert.Contains(t, published[0].Diff, "sending_windows")
	assert.NotContains(t, published[0].Diff, "frequency_caps")
}

func TestAReplacementThatChangesNothingIsNotAudited(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	before := sendingRules(t, owner, testhelper.EID[siteapi.EntityID](fixtures.AcmeID))

	after, err := replaceSendingRules(t, owner, asInput(before.FrequencyCaps, before.SendingWindows))
	require.NoError(t, err)

	assert.Equal(t, before, after)
	audited := env.QueuedEvents(t, events.NameAuditEntry)
	assert.Empty(t, audited)
}

// A form read before another change saves over it: the revision it carries is not compared, and
// the last write wins (ADR 0205).
func TestAReplacementOnAnOldRevisionIsWritten(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	want := capOf(siteapi.FrequencyCapChannelSMS, "", 2, 1440)
	in := asInput([]siteapi.FrequencyCap{want}, []siteapi.SiteSendingWindow{smsDefaultWindow})
	// A revision other than the Workspace's: the one a form read before a change since.
	in.Revision = asRead(env.WorkspaceRevision(t.Context(), t, fixtures.AcmeID) - 1)

	_, err := owner.SiteWorkspacesReplaceSendingRules(t.Context(), &in,
		siteapi.SiteWorkspacesReplaceSendingRulesParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})

	require.NoError(t, err)
	stored := sendingRules(t, owner, testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
	assert.Equal(t, []siteapi.FrequencyCap{want}, stored.FrequencyCaps)
}

// A window that never opens in a week would hold its messages for ever (ADR 0134), a country's as
// much as the Channel's.
func TestAWindowThatNeverOpensIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	caps := []siteapi.FrequencyCap{smsDefaultCap}

	_, channelErr := replaceSendingRules(t, owner, asInput(caps, []siteapi.SiteSendingWindow{windowOf("", weekOf("08:00", "20:00"))}))
	_, countryErr := replaceSendingRules(t, owner, asInput(caps, []siteapi.SiteSendingWindow{smsDefaultWindow, windowOf("FR", weekOf("08:00", "20:00"))}))

	channel := testhelper.SiteRefusal(t, channelErr, http.StatusBadRequest)
	assert.Contains(t, map[string]string(channel.Fields)["sendingWindows[0].days"], "never opens")
	// No one input holds the week: the detail, which the frontend's toast shows, says it.
	assert.Contains(t, testhelper.SiteMessage(channel), "never opens")
	country := testhelper.SiteRefusal(t, countryErr, http.StatusBadRequest)
	assert.Contains(t, map[string]string(country.Fields)["sendingWindows[1].days"], "never opens")
	stored := sendingRules(t, owner, testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
	assert.Equal(t, []siteapi.SiteSendingWindow{acmeWindow, onWhatsApp(acmeWindow)}, stored.SendingWindows)
	audited := env.QueuedEvents(t, events.NameAuditEntry)
	assert.Empty(t, audited)
}

func TestACapPeriodOutsideOneMinuteToSevenDaysIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	windows := []siteapi.SiteSendingWindow{smsDefaultWindow}

	_, zero := replaceSendingRules(t, owner, asInput([]siteapi.FrequencyCap{capOf(siteapi.FrequencyCapChannelSMS, "", 3, 0)}, windows))
	_, overAWeek := replaceSendingRules(t, owner, asInput([]siteapi.FrequencyCap{capOf(siteapi.FrequencyCapChannelSMS, "", 3, 10081)}, windows))

	testhelper.SiteRefusal(t, zero, http.StatusBadRequest)
	testhelper.SiteRefusal(t, overAWeek, http.StatusBadRequest)
	stored := sendingRules(t, owner, testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
	assert.Equal(t, []siteapi.FrequencyCap{smsDefaultCap}, stored.FrequencyCaps)
	audited := env.QueuedEvents(t, events.NameAuditEntry)
	assert.Empty(t, audited)
}

// The rest of what a replacement may not hold: a country off a phone Channel, a maximum without a
// period, two caps for one Channel and country, a day that does not close after it opens.
func TestARuleTheChannelOrItsShapeCannotHoldIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	windows := []siteapi.SiteSendingWindow{smsDefaultWindow}
	noPeriod := capOf(siteapi.FrequencyCapChannelSMS, "", 3, 1440)
	noPeriod.PeriodMinutes.Null = true
	cases := []struct {
		name    string
		in      siteapi.SiteReplaceSendingRulesInput
		field   string
		message string
	}{
		{"a country on email", asInput([]siteapi.FrequencyCap{capOf(siteapi.FrequencyCapChannelEmail, "US", 3, 1440)}, windows),
			"frequencyCaps[0].country", "only on a phone channel"},
		{"a maximum without a period", asInput([]siteapi.FrequencyCap{noPeriod}, windows), "frequencyCaps[0].periodMinutes", "both a maximum and a period"},
		{"two caps for SMS", asInput([]siteapi.FrequencyCap{smsDefaultCap, capOf(siteapi.FrequencyCapChannelSMS, "", 2, 60)}, windows),
			"frequencyCaps[1].channel", "already have a rule"},
		{"two caps for one country", asInput([]siteapi.FrequencyCap{capOf(siteapi.FrequencyCapChannelSMS, "US", 3, 1440), capOf(siteapi.FrequencyCapChannelSMS, "US", 2, 60)}, windows),
			"frequencyCaps[1].country", "already have a rule"},
		{"two windows for SMS", asInput(nil, []siteapi.SiteSendingWindow{smsDefaultWindow, smsDefaultWindow}),
			"sendingWindows[1].channel", "already have a rule"},
		{"two windows for one country", asInput(nil, []siteapi.SiteSendingWindow{windowOf("US", weekOf("08:00", "20:00", everyDay...)), windowOf("US", weekOf("09:00", "20:00", everyDay...))}),
			"sendingWindows[1].country", "already have a rule"},
		{"a window that closes as it opens", asInput(nil, []siteapi.SiteSendingWindow{windowOf("", weekOf("10:00", "10:00", siteapi.WeekdayMonday))}),
			"sendingWindows[0].days.monday.closes", "closes after it opens"},
		{"a window that closes before it opens", asInput(nil, []siteapi.SiteSendingWindow{windowOf("", weekOf("20:00", "08:00", siteapi.WeekdaySunday))}),
			"sendingWindows[0].days.sunday.closes", "closes after it opens"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := replaceSendingRules(t, owner, c.in)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, map[string]string(refused.Fields)[c.field], c.message)
			assert.Contains(t, testhelper.SiteMessage(refused), c.message, "the detail a toast shows where no input holds the field")
		})
	}
	audited := env.QueuedEvents(t, events.NameAuditEntry)
	assert.Empty(t, audited)
}

func TestAMemberCannotChangeTheSendingRules(t *testing.T) {
	env := testhelper.Setup(t)
	in := asInput(nil, []siteapi.SiteSendingWindow{smsDefaultWindow})

	_, member := replaceSendingRules(t, env.SiteActor(t, fixtures.MemberMaryEmail), in)
	_, outsider := replaceSendingRules(t, env.SiteActor(t, fixtures.OutsiderOscarEmail), in)

	testhelper.SiteRefusal(t, member, http.StatusForbidden)
	testhelper.SiteRefusal(t, outsider, http.StatusNotFound)
	stored := sendingRules(t, env.SiteActor(t, fixtures.OwnerJohnEmail), testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
	assert.Equal(t, []siteapi.FrequencyCap{smsDefaultCap}, stored.FrequencyCaps)
	audited := env.QueuedEvents(t, events.NameAuditEntry)
	assert.Empty(t, audited)
}

// A window that closes at 00:00 stays open to the day's end, and a closed day's hours are not
// read: the form keeps what it showed there, whatever it is.
func TestAWindowOpenToMidnightKeepsAClosedDayAsItReads(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	window := windowOf("", weekOf("18:00", "00:00", workdays...))
	in := asInput([]siteapi.FrequencyCap{smsDefaultCap}, []siteapi.SiteSendingWindow{window})
	in.SendingWindows[0].Days.Sunday = siteapi.SendingWindowDayInput{Opens: "22:00", Closes: "06:00"}

	replaced, err := replaceSendingRules(t, owner, in)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.SiteSendingWindow{window, onWhatsApp(acmeWindow)}, replaced.SendingWindows)
}
