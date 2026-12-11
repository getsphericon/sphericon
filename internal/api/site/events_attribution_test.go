package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// ledgerEventIDs lists Ledger's Events the filter selects, by id: its Broadcast's and its
// Automation's Events and an opt-out by hand that names neither are its whole log.
func ledgerEventIDs(t *testing.T, env *testhelper.TestEnv, params siteapi.SiteEventsListParams) []siteapi.EntityId {
	t.Helper()
	params.WorkspaceId = testhelper.EID[siteapi.EntityId](fixtures.LedgerID)
	page, err := env.SiteActor(t, fixtures.LedgerOwnerLenaEmail).SiteEventsList(t.Context(), params)
	require.NoError(t, err)
	return lo.Map(page.Items, func(e siteapi.SiteEventResource, _ int) siteapi.EntityId { return e.ID })
}

// The Events list filters by the Broadcast an Event names, alone and with an action: from a
// Broadcast's unsubscribe count to the people who unsubscribed (ADR 0213).
func TestTheEventsListFiltersByBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	byBroadcast := siteapi.SiteEventsListParams{BroadcastId: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.BroadcastLedgerID))}
	unsubscribed := byBroadcast
	unsubscribed.Action = siteapi.NewOptString("email.unsubscribed")

	all := ledgerEventIDs(t, env, byBroadcast)
	unsubscribes := ledgerEventIDs(t, env, unsubscribed)

	assert.ElementsMatch(t, []siteapi.EntityId{testhelper.EID[siteapi.EntityId](fixtures.EventLedgerBroadcastOpenedID), testhelper.EID[siteapi.EntityId](fixtures.EventLedgerBroadcastUnsubscribedID)}, all)
	assert.Equal(t, []siteapi.EntityId{testhelper.EID[siteapi.EntityId](fixtures.EventLedgerBroadcastUnsubscribedID)}, unsubscribes)
}

// The Events list filters by the Automation an Event names, alone and with an action.
func TestTheEventsListFiltersByAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	byAutomation := siteapi.SiteEventsListParams{AutomationId: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.AutomationLedgerID))}
	telegram := byAutomation
	telegram.Action = siteapi.NewOptString("telegram.unsubscribed")

	all := ledgerEventIDs(t, env, byAutomation)
	unsubscribes := ledgerEventIDs(t, env, telegram)

	assert.ElementsMatch(t, []siteapi.EntityId{
		testhelper.EID[siteapi.EntityId](fixtures.EventLedgerAutomationClickedID), testhelper.EID[siteapi.EntityId](fixtures.EventLedgerAutomationEmailUnsubscribedID),
		testhelper.EID[siteapi.EntityId](fixtures.EventLedgerAutomationSmsUnsubscribedID), testhelper.EID[siteapi.EntityId](fixtures.EventLedgerAutomationTelegramUnsubscribedID),
		testhelper.EID[siteapi.EntityId](fixtures.EventLedgerAutomationTelegramUnsubscribedAgainID),
	}, all)
	assert.ElementsMatch(t, []siteapi.EntityId{
		testhelper.EID[siteapi.EntityId](fixtures.EventLedgerAutomationTelegramUnsubscribedID), testhelper.EID[siteapi.EntityId](fixtures.EventLedgerAutomationTelegramUnsubscribedAgainID),
	}, unsubscribes)
}

// The Automation report counts the unsubscribes recorded through the Automation on each Channel,
// the figures its links to the Events list stand for.
func TestTheAutomationReportCountsItsUnsubscribesByChannel(t *testing.T) {
	env := testhelper.Setup(t)

	report, err := env.SiteActor(t, fixtures.LedgerOwnerLenaEmail).SiteAutomationReportsGet(t.Context(), siteapi.SiteAutomationReportsGetParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.LedgerID), AutomationId: idStr(fixtures.AutomationLedgerID),
	})
	require.NoError(t, err)

	assert.Equal(t, siteapi.AutomationUnsubscribed{Email: 1, SMS: 1, Telegram: 2}, report.Unsubscribed)
}
