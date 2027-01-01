package site_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	frequencycaprow "github.com/getsphericon/sphericon/ent/frequencycap"
	"github.com/getsphericon/sphericon/ent/scoped"
	sendingwindowrow "github.com/getsphericon/sphericon/ent/sendingwindow"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingrules"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingwindow"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
	"github.com/getsphericon/sphericon/libs/calendar/window"
)

// smsDefaultCapStored is smsDefaultCap, Acme's one cap in the fixtures, as the module reads it.
var smsDefaultCapStored = frequencycap.Setting{Channel: channels.SMS, MaxMessages: new(3), PeriodMinutes: new(1440)}

// openDaily is a window open every day between two minutes of it, as the module reads it.
func openDaily(start, end int) []window.OpenHours {
	days := []localcalendar.Weekday{
		localcalendar.Monday, localcalendar.Tuesday, localcalendar.Wednesday, localcalendar.Thursday,
		localcalendar.Friday, localcalendar.Saturday, localcalendar.Sunday,
	}
	return lo.Map(days, func(day localcalendar.Weekday, _ int) window.OpenHours {
		return window.OpenHours{Day: day, StartMinute: start, EndMinute: end}
	})
}

// assertAcmeSendingRulesUntouched checks that Acme's sending rules are the fixtures' and that no change of them is audited.
func assertAcmeSendingRulesUntouched(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	stored, err := testhelper.Module[*sendingrules.Module](env).Rules(t.Context(), scoped.New(env.DB, fixtures.AcmeID))
	require.NoError(t, err)
	assert.Equal(t, []frequencycap.Setting{smsDefaultCapStored}, stored.FrequencyCaps)
	allDay := openDaily(0, 1440)
	assert.Equal(t, []sendingwindow.Setting{{Channel: channels.SMS, Hours: allDay}, {Channel: channels.WhatsApp, Hours: allDay}}, stored.SendingWindows)
	// The module answers the default cap where no row is stored, so the fixture's row is read itself.
	row, err := scoped.New(env.DB, fixtures.AcmeID).FrequencyCap().Get(t.Context(), fixtures.FrequencyCapAcmeSMSID)
	require.NoError(t, err)
	kept := frequencycap.Setting{Channel: row.Channel, Country: row.Country, MaxMessages: row.MaxMessages, PeriodMinutes: row.PeriodMinutes}
	assert.Equal(t, smsDefaultCapStored, kept)
	audited := env.QueuedEvents(t, events.NameAuditEntry)
	assert.Empty(t, audited)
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
func asInput(caps []siteapi.FrequencyCap, windows []siteapi.SiteSendingWindow) *siteapi.SiteReplaceSendingRulesInput {
	in := &siteapi.SiteReplaceSendingRulesInput{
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
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	form := &siteapi.SiteCreateWorkspaceInput{Name: "Second Brand"}

	created, err := john.SiteWorkspacesCreate(t.Context(), form)

	require.NoError(t, err)
	stored, err := testhelper.Module[*sendingrules.Module](env).Rules(t.Context(), scoped.New(env.DB, testhelper.Key(created.ID)))
	require.NoError(t, err)
	assert.Equal(t, []frequencycap.Setting{smsDefaultCapStored}, stored.FrequencyCaps)
	defaultHours := openDaily(480, 1200)
	assert.Equal(t, []sendingwindow.Setting{{Channel: channels.SMS, Hours: defaultHours}, {Channel: channels.WhatsApp, Hours: defaultHours}}, stored.SendingWindows)
}

// Every member reads the sending rules.
func TestAMemberReadsTheSendingRules(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteWorkspacesGetSendingRulesParams{WorkspaceID: eid(fixtures.AcmeID)}

	rules, err := mary.SiteWorkspacesGetSendingRules(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.FrequencyCap{smsDefaultCap}, rules.FrequencyCaps)
	assert.Equal(t, []siteapi.SiteSendingWindow{acmeWindow, onWhatsApp(acmeWindow)}, rules.SendingWindows)
}

// An Owner caps email too, makes SMS stricter in one country and removes the cap in another, and
// narrows one country's window. The change is one Audit entry.
func TestAnOwnerReplacesTheSendingRulesAndTheChangeIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWorkspacesReplaceSendingRulesParams{WorkspaceID: eid(fixtures.AcmeID)}
	emailCap := capOf(siteapi.FrequencyCapChannelEmail, "", 5, 10080)
	americanCap := capOf(siteapi.FrequencyCapChannelSMS, "US", 1, 1440)
	noGermanCap := siteapi.FrequencyCap{Channel: siteapi.FrequencyCapChannelSMS, Country: siteapi.NewNilCountryCode("DE"),
		MaxMessages: siteapi.NilFrequencyCapMaxMessages{Null: true}, PeriodMinutes: siteapi.NilFrequencyCapPeriodMinutes{Null: true}}
	americanWindow := windowOf("US", weekOf("09:00", "18:00", workdays...))
	form := asInput([]siteapi.FrequencyCap{emailCap, smsDefaultCap, americanCap, noGermanCap}, []siteapi.SiteSendingWindow{americanWindow, smsDefaultWindow})

	rules, err := john.SiteWorkspacesReplaceSendingRules(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.FrequencyCap{emailCap, smsDefaultCap, noGermanCap, americanCap}, rules.FrequencyCaps)
	// WhatsApp, which the replacement leaves out, is open all day.
	assert.Equal(t, []siteapi.SiteSendingWindow{smsDefaultWindow, americanWindow, onWhatsApp(acmeWindow)}, rules.SendingWindows)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	caps, err := acme.FrequencyCap().Query().Where(frequencycaprow.CountryNotNil()).Order(frequencycaprow.ByCountry()).All(t.Context())
	require.NoError(t, err)
	countryCaps := lo.Map(caps, func(c *ent.FrequencyCap, _ int) frequencycap.Setting {
		return frequencycap.Setting{Channel: c.Channel, Country: c.Country, MaxMessages: c.MaxMessages, PeriodMinutes: c.PeriodMinutes}
	})
	assert.Equal(t, []frequencycap.Setting{
		{Channel: channels.SMS, Country: new("DE")},
		{Channel: channels.SMS, Country: new("US"), MaxMessages: new(1), PeriodMinutes: new(1440)},
	}, countryCaps)
	american, err := acme.SendingWindow().Query().Where(sendingwindowrow.Country("US")).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, channels.SMS, american.Channel)
	opens := []*int{american.MondayOpens, american.TuesdayOpens, american.WednesdayOpens, american.ThursdayOpens, american.FridayOpens, american.SaturdayOpens, american.SundayOpens}
	assert.Equal(t, []*int{new(540), new(540), new(540), new(540), new(540), nil, nil}, opens)
	closes := []*int{american.MondayCloses, american.TuesdayCloses, american.WednesdayCloses, american.ThursdayCloses, american.FridayCloses, american.SaturdayCloses, american.SundayCloses}
	assert.Equal(t, []*int{new(1080), new(1080), new(1080), new(1080), new(1080), nil, nil}, closes)
	published := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	actions := lo.Map(published, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
	require.Equal(t, []auditaction.Action{auditaction.WorkspaceSendingRulesChange}, actions)
	diff, err := json.Marshal(published[0].Diff)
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

// A replacement that keeps the caps is audited as a change of the windows alone.
func TestAnAuditEntryNamesOnlyTheListThatChanged(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWorkspacesReplaceSendingRulesParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := asInput([]siteapi.FrequencyCap{smsDefaultCap}, []siteapi.SiteSendingWindow{windowOf("", weekOf("08:00", "21:00", everyDay...))})

	_, err := john.SiteWorkspacesReplaceSendingRules(t.Context(), form, params)

	require.NoError(t, err)
	published := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	changed := lo.Map(published, func(e *events.AuditEntry, _ int) []string { return lo.Keys(e.Diff) })
	assert.Equal(t, [][]string{{sendingrules.DiffSendingWindows}}, changed)
}

func TestAReplacementThatChangesNothingIsNotAudited(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWorkspacesReplaceSendingRulesParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := asInput([]siteapi.FrequencyCap{smsDefaultCap}, []siteapi.SiteSendingWindow{acmeWindow, onWhatsApp(acmeWindow)})

	rules, err := john.SiteWorkspacesReplaceSendingRules(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.FrequencyCap{smsDefaultCap}, rules.FrequencyCaps)
	assertAcmeSendingRulesUntouched(t, env)
}

// A form read before another change saves over it: the revision it carries is not compared, and
// the last write wins (ADR 0205).
func TestAReplacementOnAnOldRevisionIsWritten(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWorkspacesReplaceSendingRulesParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeSendingRulesForm(gofakeit.New(1))
	form.Revision = asRead(0)

	rules, err := john.SiteWorkspacesReplaceSendingRules(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.FrequencyCap{siteapi.FrequencyCap(form.FrequencyCaps[0])}, rules.FrequencyCaps)
	stored, err := testhelper.Module[*sendingrules.Module](env).Rules(t.Context(), scoped.New(env.DB, fixtures.AcmeID))
	require.NoError(t, err)
	sent := form.FrequencyCaps[0]
	assert.Equal(t, []frequencycap.Setting{{Channel: channels.SMS, MaxMessages: new(int(sent.MaxMessages.Value)), PeriodMinutes: new(int(sent.PeriodMinutes.Value))}}, stored.FrequencyCaps)
}

// What a replacement may not hold: a window that never opens in a week, a country's as much as the
// Channel's, for it would hold its messages for ever (ADR 0134); a country off a phone Channel; a
// maximum without a period; two rules for one Channel and country; a day that does not close after
// it opens.
func TestARuleTheChannelOrItsShapeCannotHoldIsRefused(t *testing.T) {
	windows := []siteapi.SiteSendingWindow{smsDefaultWindow}
	noPeriod := capOf(siteapi.FrequencyCapChannelSMS, "", 3, 1440)
	noPeriod.PeriodMinutes.Null = true
	for name, tc := range map[string]struct {
		form    *siteapi.SiteReplaceSendingRulesInput
		field   string
		message string
	}{
		"a window that never opens": {asInput(nil, []siteapi.SiteSendingWindow{windowOf("", weekOf("08:00", "20:00"))}),
			"sendingWindows[0].days", "never opens"},
		"a country's window that never opens": {asInput(nil, []siteapi.SiteSendingWindow{smsDefaultWindow, windowOf("FR", weekOf("08:00", "20:00"))}),
			"sendingWindows[1].days", "never opens"},
		"a country on email": {asInput([]siteapi.FrequencyCap{capOf(siteapi.FrequencyCapChannelEmail, "US", 3, 1440)}, windows),
			"frequencyCaps[0].country", "only on a phone channel"},
		"a maximum without a period": {asInput([]siteapi.FrequencyCap{noPeriod}, windows),
			"frequencyCaps[0].periodMinutes", "both a maximum and a period"},
		"two caps for SMS": {asInput([]siteapi.FrequencyCap{smsDefaultCap, capOf(siteapi.FrequencyCapChannelSMS, "", 2, 60)}, windows),
			"frequencyCaps[1].channel", "already have a rule"},
		"two caps for one country": {asInput([]siteapi.FrequencyCap{capOf(siteapi.FrequencyCapChannelSMS, "US", 3, 1440), capOf(siteapi.FrequencyCapChannelSMS, "US", 2, 60)}, windows),
			"frequencyCaps[1].country", "already have a rule"},
		"two windows for SMS": {asInput(nil, []siteapi.SiteSendingWindow{smsDefaultWindow, smsDefaultWindow}),
			"sendingWindows[1].channel", "already have a rule"},
		"two windows for one country": {asInput(nil, []siteapi.SiteSendingWindow{windowOf("US", weekOf("08:00", "20:00", everyDay...)), windowOf("US", weekOf("09:00", "20:00", everyDay...))}),
			"sendingWindows[1].country", "already have a rule"},
		"a window that closes as it opens": {asInput(nil, []siteapi.SiteSendingWindow{windowOf("", weekOf("10:00", "10:00", siteapi.WeekdayMonday))}),
			"sendingWindows[0].days.monday.closes", "closes after it opens"},
		"a window that closes before it opens": {asInput(nil, []siteapi.SiteSendingWindow{windowOf("", weekOf("20:00", "08:00", siteapi.WeekdaySunday))}),
			"sendingWindows[0].days.sunday.closes", "closes after it opens"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteWorkspacesReplaceSendingRulesParams{WorkspaceID: eid(fixtures.AcmeID)}

			_, err := john.SiteWorkspacesReplaceSendingRules(t.Context(), tc.form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, refused.Fields[tc.field], tc.message)
			assert.Contains(t, testhelper.SiteMessage(refused), tc.message, "the detail a toast shows where no input holds the field")
			assertAcmeSendingRulesUntouched(t, env)
		})
	}
}

func TestOnlyAnOwnerOrAdminOfTheWorkspaceChangesItsSendingRules(t *testing.T) {
	for name, tc := range map[string]struct {
		email  string
		status int
	}{
		"a member":             {fixtures.MemberMaryEmail, http.StatusForbidden},
		"a User outside of it": {fixtures.OutsiderOscarEmail, http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			actor := env.SiteActor(t, tc.email)
			params := siteapi.SiteWorkspacesReplaceSendingRulesParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeSendingRulesForm(gofakeit.New(1))

			_, err := actor.SiteWorkspacesReplaceSendingRules(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, tc.status)
			assertAcmeSendingRulesUntouched(t, env)
		})
	}
}

// A window that closes at 00:00 stays open to the day's end, and a closed day's hours are not
// read: the form keeps what it showed there, whatever it is.
func TestAWindowOpenToMidnightKeepsAClosedDayAsItReads(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteWorkspacesReplaceSendingRulesParams{WorkspaceID: eid(fixtures.AcmeID)}
	nightly := windowOf("", weekOf("18:00", "00:00", workdays...))
	form := asInput([]siteapi.FrequencyCap{smsDefaultCap}, []siteapi.SiteSendingWindow{nightly})
	form.SendingWindows[0].Days.Sunday = siteapi.SendingWindowDayInput{Opens: "22:00", Closes: "06:00"}

	rules, err := john.SiteWorkspacesReplaceSendingRules(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.SiteSendingWindow{nightly, onWhatsApp(acmeWindow)}, rules.SendingWindows)
	stored, err := testhelper.Module[*sendingrules.Module](env).Rules(t.Context(), scoped.New(env.DB, fixtures.AcmeID))
	require.NoError(t, err)
	evenings := openDaily(18*60, 24*60)[:len(workdays)]
	assert.Equal(t, []sendingwindow.Setting{{Channel: channels.SMS, Hours: evenings}, {Channel: channels.WhatsApp, Hours: openDaily(0, 24*60)}}, stored.SendingWindows)
}
