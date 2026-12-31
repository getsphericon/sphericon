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

// The Events list filters by the Broadcast and by the Automation an Event names, alone and with an action:
// from a Broadcast's unsubscribe count to the people who unsubscribed (ADR 0213).
func TestSiteEventsListFiltersByTheSender(t *testing.T) {
	env := testhelper.Setup(t)
	lena := env.SiteActor(t, fixtures.LedgerOwnerLenaEmail)
	broadcast := siteapi.NewOptEntityID(eid(fixtures.BroadcastLedgerID))
	automation := siteapi.NewOptEntityID(eid(fixtures.AutomationLedgerID))
	for name, tc := range map[string]struct {
		params siteapi.SiteEventsListParams
		want   []siteapi.EntityID
	}{
		"a Broadcast": {siteapi.SiteEventsListParams{BroadcastID: broadcast}, []siteapi.EntityID{
			eid(fixtures.EventLedgerBroadcastOpenedID), eid(fixtures.EventLedgerBroadcastUnsubscribedID),
		}},
		"a Broadcast's unsubscribes": {siteapi.SiteEventsListParams{BroadcastID: broadcast, Action: siteapi.NewOptString("email.unsubscribed")},
			[]siteapi.EntityID{eid(fixtures.EventLedgerBroadcastUnsubscribedID)}},
		"an Automation": {siteapi.SiteEventsListParams{AutomationID: automation}, []siteapi.EntityID{
			eid(fixtures.EventLedgerAutomationClickedID), eid(fixtures.EventLedgerAutomationEmailUnsubscribedID),
			eid(fixtures.EventLedgerAutomationSmsUnsubscribedID), eid(fixtures.EventLedgerAutomationTelegramUnsubscribedID),
			eid(fixtures.EventLedgerAutomationTelegramUnsubscribedAgainID),
		}},
		"an Automation's unsubscribes on a Channel": {siteapi.SiteEventsListParams{AutomationID: automation, Action: siteapi.NewOptString("telegram.unsubscribed")},
			[]siteapi.EntityID{eid(fixtures.EventLedgerAutomationTelegramUnsubscribedID), eid(fixtures.EventLedgerAutomationTelegramUnsubscribedAgainID)}},
	} {
		t.Run(name, func(t *testing.T) {
			params := tc.params
			params.WorkspaceID = eid(fixtures.LedgerID)

			log, err := lena.SiteEventsList(t.Context(), params)

			require.NoError(t, err)
			assert.ElementsMatch(t, tc.want, eventIDs(log.Items))
		})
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

// The Automation report counts the opt-outs by a link in its messages on each Channel, as a
// Broadcast's does: the fixtures hold five messages, four of them answered by an opt-out. The
// Events they hold, an opt-out by hand among them, are not what it counts. The SMS and Telegram messages
// name no Contact, as after an Erasure, and are counted all the same.
func TestSiteAutomationReportCountsItsUnsubscribesByChannel(t *testing.T) {
	env := testhelper.Setup(t)
	lena := env.SiteActor(t, fixtures.LedgerOwnerLenaEmail)
	params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.LedgerID), AutomationID: eid(fixtures.AutomationLedgerID)}

	report, err := lena.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	email := channelReportFigures(t, report, siteapi.AutomationEmailFiguresAutomationChannelFiguresSum).AutomationEmailFigures
	sms := channelReportFigures(t, report, siteapi.AutomationSMSFiguresAutomationChannelFiguresSum).AutomationSMSFigures
	telegram := channelReportFigures(t, report, siteapi.AutomationTelegramFiguresAutomationChannelFiguresSum).AutomationTelegramFigures
	assert.Equal(t, int32(1), email.Unsubscribed)
	assert.Equal(t, int32(1), sms.Unsubscribed)
	assert.Equal(t, int32(2), telegram.Unsubscribed)
}

// A person who follows the unsubscribe link of an Automation's email is counted toward that
// Automation: the message the link was in is stamped.
func TestSiteUnsubscribeByTheLinkOfAnAutomationMessageStampsIt(t *testing.T) {
	env := testhelper.Setup(t)
	link, err := env.Tracker.UnsubscribeURL(linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Automation(fixtures.AutomationLedgerID), Destination: fixtures.ContactLedgerDiEmail,
		WorkspaceID: fixtures.LedgerID, ContactID: fixtures.ContactLedgerDiID, OutboundMessageID: fixtures.OutboundMessageLedgerAutomationEmailDiID,
	})
	require.NoError(t, err)
	params := siteapi.SitePublicPreferencesCreateOptOutParams{Token: tokenAfter(t, link, "/e/u/")}

	_, err = env.SiteAnonymous(t).SitePublicPreferencesCreateOptOut(t.Context(), &siteapi.SitePreferenceOptOutInput{}, params)

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	message := env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageLedgerAutomationEmailDiID)
	assert.NotNil(t, message.UnsubscribedAt)
}

// A Member's opt-out of the Automation by hand names no message, so it is counted toward none.
func TestSiteContactOptOutOfAnAutomationByHandStampsNoMessage(t *testing.T) {
	env := testhelper.Setup(t)
	lena := env.SiteActor(t, fixtures.LedgerOwnerLenaEmail)
	params := optOutParams(fixtures.LedgerID, fixtures.ContactLedgerDiID)
	form := optOutOf(siteapi.ChannelStateChannelEmail, sendingsource.Automation(fixtures.AutomationLedgerID))

	err := lena.SiteContactOptOutsCreate(t.Context(), form, params)

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})
	message := env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageLedgerAutomationEmailDiID)
	assert.Nil(t, message.UnsubscribedAt)
}

// An Erasure anonymises the Events and leaves the delivery record: the message keeps the opt-out the
// Automation's figure counts, and the Event no longer names the Automation, so the Activity page the report
// links to lists fewer rows than the count.
func TestSiteContactsDeleteKeepsTheUnsubscribeOfTheAutomationMessage(t *testing.T) {
	env := testhelper.Setup(t)
	lena := env.SiteActor(t, fixtures.LedgerOwnerLenaEmail)
	params := siteapi.SiteContactsDeleteParams{WorkspaceID: eid(fixtures.LedgerID), ContactID: eid(fixtures.ContactLedgerBoID)}

	err := lena.SiteContactsDelete(t.Context(), params)

	require.NoError(t, err)
	message := env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageLedgerAutomationEmailBoID)
	assert.NotNil(t, message.UnsubscribedAt)
	assert.Equal(t, new(int64(fixtures.AutomationLedgerID)), message.AutomationID)
	event := env.Unscoped.Event.GetX(t.Context(), fixtures.EventLedgerAutomationEmailUnsubscribedID)
	assert.True(t, event.Anonymized)
	assert.Nil(t, event.AutomationID)
}
