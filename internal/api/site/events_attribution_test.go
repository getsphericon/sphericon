package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// ledgerEventIDs lists Ledger's Events the filter selects, by id: its Broadcast's and its
// Automation's Events and an opt-out by hand that names neither are its whole log.
func ledgerEventIDs(t *testing.T, env *testhelper.TestEnv, params siteapi.SiteEventsListParams) []siteapi.EntityID {
	t.Helper()
	params.WorkspaceID = testhelper.EID[siteapi.EntityID](fixtures.LedgerID)
	page, err := env.SiteActor(t, fixtures.LedgerOwnerLenaEmail).SiteEventsList(t.Context(), params)
	require.NoError(t, err)
	return lo.Map(page.Items, func(e siteapi.SiteEventResource, _ int) siteapi.EntityID { return e.ID })
}

// The Events list filters by the Broadcast an Event names, alone and with an action: from a
// Broadcast's unsubscribe count to the people who unsubscribed (ADR 0213).
func TestTheEventsListFiltersByBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	byBroadcast := siteapi.SiteEventsListParams{BroadcastID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.BroadcastLedgerID))}
	unsubscribed := byBroadcast
	unsubscribed.Action = siteapi.NewOptString("email.unsubscribed")

	all := ledgerEventIDs(t, env, byBroadcast)
	unsubscribes := ledgerEventIDs(t, env, unsubscribed)

	assert.ElementsMatch(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.EventLedgerBroadcastOpenedID), testhelper.EID[siteapi.EntityID](fixtures.EventLedgerBroadcastUnsubscribedID)}, all)
	assert.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.EventLedgerBroadcastUnsubscribedID)}, unsubscribes)
}

// The Events list filters by the Automation an Event names, alone and with an action.
func TestTheEventsListFiltersByAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	byAutomation := siteapi.SiteEventsListParams{AutomationID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.AutomationLedgerID))}
	telegram := byAutomation
	telegram.Action = siteapi.NewOptString("telegram.unsubscribed")

	all := ledgerEventIDs(t, env, byAutomation)
	unsubscribes := ledgerEventIDs(t, env, telegram)

	assert.ElementsMatch(t, []siteapi.EntityID{
		testhelper.EID[siteapi.EntityID](fixtures.EventLedgerAutomationClickedID), testhelper.EID[siteapi.EntityID](fixtures.EventLedgerAutomationEmailUnsubscribedID),
		testhelper.EID[siteapi.EntityID](fixtures.EventLedgerAutomationSmsUnsubscribedID), testhelper.EID[siteapi.EntityID](fixtures.EventLedgerAutomationTelegramUnsubscribedID),
		testhelper.EID[siteapi.EntityID](fixtures.EventLedgerAutomationTelegramUnsubscribedAgainID),
	}, all)
	assert.ElementsMatch(t, []siteapi.EntityID{
		testhelper.EID[siteapi.EntityID](fixtures.EventLedgerAutomationTelegramUnsubscribedID), testhelper.EID[siteapi.EntityID](fixtures.EventLedgerAutomationTelegramUnsubscribedAgainID),
	}, unsubscribes)
}

// ledgerReport reads the report after the jobs that stamp message opt-outs have run.
func ledgerReport(t *testing.T, env *testhelper.TestEnv) *siteapi.AutomationReport {
	t.Helper()
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	report, err := env.SiteActor(t, fixtures.LedgerOwnerLenaEmail).SiteAutomationReportsGet(t.Context(), siteapi.SiteAutomationReportsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.LedgerID), AutomationID: idStr(fixtures.AutomationLedgerID),
	})
	require.NoError(t, err)
	return report
}

type unsubscribedCounts struct{ Email, SMS, Telegram int32 }

func ledgerUnsubscribed(t *testing.T, env *testhelper.TestEnv) unsubscribedCounts {
	t.Helper()
	report := ledgerReport(t, env)
	return unsubscribedCounts{
		Email:    channelReportFigures(t, report, siteapi.AutomationEmailFiguresAutomationChannelFiguresSum).AutomationEmailFigures.Unsubscribed,
		Telegram: channelReportFigures(t, report, siteapi.AutomationTelegramFiguresAutomationChannelFiguresSum).AutomationTelegramFigures.Unsubscribed,
		SMS:      channelReportFigures(t, report, siteapi.AutomationSMSFiguresAutomationChannelFiguresSum).AutomationSMSFigures.Unsubscribed,
	}
}

func channelReportFigures(t *testing.T, report *siteapi.AutomationReport, channel siteapi.AutomationChannelFiguresSumType) siteapi.AutomationChannelFiguresSum {
	t.Helper()
	got, ok := lo.Find(report.Channels, func(f siteapi.AutomationChannelFigures) bool {
		return f.OneOf.Type == channel
	})
	require.True(t, ok, "missing %s report figures", channel)
	return got.OneOf
}

// ledgerEmailUnsubscribes lists the Ledger Automation's email.unsubscribed Events: the rows the
// report's link to the Activity page leads to.
func ledgerEmailUnsubscribes(t *testing.T, env *testhelper.TestEnv) []siteapi.EntityID {
	t.Helper()
	return ledgerEventIDs(t, env, siteapi.SiteEventsListParams{
		AutomationID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.AutomationLedgerID)), Action: siteapi.NewOptString("email.unsubscribed"),
	})
}

// The Automation report counts the opt-outs by a link in its messages on each Channel, as a
// Broadcast's does: the fixtures hold five messages, four of them answered by an opt-out. The
// Events they hold, an opt-out by hand among them, are not what it counts.
func TestTheAutomationReportCountsItsUnsubscribesByChannel(t *testing.T) {
	env := testhelper.Setup(t)

	got := ledgerUnsubscribed(t, env)

	assert.Equal(t, unsubscribedCounts{Email: 1, SMS: 1, Telegram: 2}, got)
}

// A person who follows the unsubscribe link of an Automation's email is counted toward that
// Automation on the email Channel.
func TestAnUnsubscribeByTheLinkOfAnAutomationMessageRaisesItsCount(t *testing.T) {
	env := testhelper.Setup(t)
	url, err := env.Tracker.UnsubscribeURL(linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Automation(fixtures.AutomationLedgerID), Destination: fixtures.ContactLedgerDiEmail,
		WorkspaceID: fixtures.LedgerID, ContactID: fixtures.ContactLedgerDiID, OutboundMessageID: fixtures.OutboundMessageLedgerAutomationEmailDiID,
	})
	require.NoError(t, err)

	_, err = env.SiteAnonymous(t).SitePublicPreferencesCreateOptOut(t.Context(), &siteapi.SitePreferenceOptOutInput{}, siteapi.SitePublicPreferencesCreateOptOutParams{Token: tokenAfter(t, url, "/e/u/")})
	require.NoError(t, err)
	got := ledgerUnsubscribed(t, env)

	assert.Equal(t, unsubscribedCounts{Email: 2, SMS: 1, Telegram: 2}, got)
}

// A member's opt-out of the Automation by hand names no message, so it counts nothing.
func TestAnOptOutOfAnAutomationByHandDoesNotRaiseItsCount(t *testing.T) {
	env := testhelper.Setup(t)

	err := env.SiteActor(t, fixtures.LedgerOwnerLenaEmail).SiteContactOptOutsCreate(t.Context(),
		optOutOf(siteapi.ChannelStateChannelEmail, sendingsource.Automation(fixtures.AutomationLedgerID)), optOutParams(fixtures.LedgerID, fixtures.ContactLedgerDiID))
	require.NoError(t, err)
	got := ledgerUnsubscribed(t, env)

	assert.Equal(t, unsubscribedCounts{Email: 1, SMS: 1, Telegram: 2}, got)
}

// An Erasure anonymises the Events and leaves the delivery record: the figure still counts the
// opt-out, and the Activity page the report links to lists fewer rows than the count.
func TestTheAutomationReportKeepsItsUnsubscribesAfterAnErasure(t *testing.T) {
	env := testhelper.Setup(t)
	listedBefore := ledgerEmailUnsubscribes(t, env)
	countBefore := ledgerUnsubscribed(t, env)

	err := env.SiteActor(t, fixtures.LedgerOwnerLenaEmail).SiteContactsDelete(t.Context(), siteapi.SiteContactsDeleteParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.LedgerID), ContactID: idStr(fixtures.ContactLedgerBoID),
	})
	require.NoError(t, err)
	countAfter := ledgerUnsubscribed(t, env)
	listedAfter := ledgerEmailUnsubscribes(t, env)

	assert.Equal(t, []siteapi.EntityID{testhelper.EID[siteapi.EntityID](fixtures.EventLedgerAutomationEmailUnsubscribedID)}, listedBefore)
	assert.Equal(t, countBefore, countAfter, "the count survives the Erasure")
	assert.Equal(t, int32(1), countAfter.Email)
	assert.Empty(t, listedAfter, "the Events are anonymised, so the list holds fewer rows than the count")
}
