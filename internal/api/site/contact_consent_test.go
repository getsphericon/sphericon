package site_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// vantageConsentParams names a Contact of Vantage for the consent read.
func vantageConsentParams(contactID int64) siteapi.SiteContactConsentsGetParams {
	return siteapi.SiteContactConsentsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.VantageID), ContactId: testhelper.EID[siteapi.EntityId](contactID)}
}

// siteChannelOf is one Channel's entry in a Contact's consent read, as the Contact's page reads it.
func siteChannelOf(t *testing.T, c *siteapi.Client, params siteapi.SiteContactConsentsGetParams, ch siteapi.ChannelStateChannel) siteapi.ChannelConsent {
	t.Helper()
	read, err := c.SiteContactConsentsGet(t.Context(), params)
	require.NoError(t, err)
	entry, ok := lo.Find(read.Channels, func(e siteapi.ChannelConsent) bool { return e.Channel == ch })
	require.True(t, ok, "an entry for %s", ch)
	return entry
}

// siteStatesOf is each Channel's state in a Vantage Contact's consent read, keyed by the Channel.
func siteStatesOf(t *testing.T, c *siteapi.Client, contactID int64) map[siteapi.ChannelStateChannel]siteapi.ChannelState {
	t.Helper()
	read, err := c.SiteContactConsentsGet(t.Context(), vantageConsentParams(contactID))
	require.NoError(t, err)
	return lo.SliceToMap(read.Channels, func(e siteapi.ChannelConsent) (siteapi.ChannelStateChannel, siteapi.ChannelState) {
		return e.Channel, e.State
	})
}

// The Contact's page reads each Channel's state from the consent read: Vantage holds one Contact per
// state (fixtures/contacts.yml), and a Channel the Contact has no Destination on is left out.
func TestThePageReadsEachChannelStateFromTheConsentRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)

	states := map[string]map[siteapi.ChannelStateChannel]siteapi.ChannelState{
		"reachable":            siteStatesOf(t, c, fixtures.VantageReachableID),
		"suppressed":           siteStatesOf(t, c, fixtures.VantageSuppressedID),
		"opted out everything": siteStatesOf(t, c, fixtures.VantageOptedOutEverythingID),
		"opted out broadcasts": siteStatesOf(t, c, fixtures.VantageOptedOutBroadcastsID),
		"opted out automation": siteStatesOf(t, c, fixtures.VantageOptedOutAutomationID),
		"unconfirmed":          siteStatesOf(t, c, fixtures.VantageUnconfirmedID),
	}

	email, sms, telegram := siteapi.ChannelStateChannelEmail, siteapi.ChannelStateChannelSMS, siteapi.ChannelStateChannelTelegram
	assert.Equal(t, map[string]map[siteapi.ChannelStateChannel]siteapi.ChannelState{
		"reachable":            {email: siteapi.ChannelStateMayReceive, sms: siteapi.ChannelStateMayReceive, telegram: siteapi.ChannelStateMayReceive},
		"suppressed":           {email: siteapi.ChannelStateSuppressed, sms: siteapi.ChannelStateSuppressed, telegram: siteapi.ChannelStateSuppressed},
		"opted out everything": {email: siteapi.ChannelStateOptedOut, sms: siteapi.ChannelStateOptedOut, telegram: siteapi.ChannelStateOptedOut},
		"opted out broadcasts": {email: siteapi.ChannelStateOptedOut, telegram: siteapi.ChannelStateOptedOut},
		"opted out automation": {email: siteapi.ChannelStateMayReceive, telegram: siteapi.ChannelStateMayReceive},
		"unconfirmed":          {email: siteapi.ChannelStateNeedsConfirmation, sms: siteapi.ChannelStateNeedsConfirmation},
	}, states)
}

// A suppressed address reads its Suppression's cause and time; an address that left one Automation
// by its email's link lists the opt-out with the Automation of the message, and one that left
// Broadcasts by hand lists it with no message.
func TestThePageReadsASuppressionAndEachOptOutWithItsMessage(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)
	at := siteapi.Timestamp(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))

	suppressed := siteChannelOf(t, c, vantageConsentParams(fixtures.VantageSuppressedID), siteapi.ChannelStateChannelEmail)
	automation := siteChannelOf(t, c, vantageConsentParams(fixtures.VantageOptedOutAutomationID), siteapi.ChannelStateChannelEmail)
	broadcasts := siteChannelOf(t, c, vantageConsentParams(fixtures.VantageOptedOutBroadcastsID), siteapi.ChannelStateChannelEmail)

	assert.Equal(t, siteapi.NewNilDestinationSuppression(siteapi.DestinationSuppression{
		Reason: siteapi.SuppressionReasonManual, SuppressedAt: at,
	}), suppressed.Suppression)
	assert.Equal(t, []siteapi.StandingOptOut{{
		SendingSource: siteapi.SendingSource{
			Kind: siteapi.SendingSourceKindAutomation, AutomationId: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.AutomationVantageWelcomeID)),
		},
		OptedOutAt: at,
		Via:        siteapi.NewNilOptOutVia(siteapi.OptOutViaLink),
		Message: siteapi.NewNilOptOutMessage(siteapi.OptOutMessage{
			BroadcastId: siteapi.NilEntityId{Null: true}, AutomationId: siteapi.NewNilEntityId(testhelper.EID[siteapi.EntityId](fixtures.AutomationVantageWelcomeID)),
		}),
	}}, automation.OptOuts)
	assert.Equal(t, []siteapi.StandingOptOut{{
		SendingSource: siteapi.SendingSource{Kind: siteapi.SendingSourceKindBroadcasts},
		OptedOutAt:    at,
		Via:           siteapi.NewNilOptOutVia(siteapi.OptOutViaManual),
		Message:       siteapi.NilOptOutMessage{Null: true},
	}}, broadcasts.OptOuts)
}

// The consent read names the Automation an opt-out names, so the page shows it without reading it,
// and says which standing opt-out stops the Channel's Broadcasts: none while one of an Automation
// alone stands.
func TestTheConsentReadNamesItsAutomationsAndTheOptOutThatStopsTheChannel(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)

	automation, err := c.SiteContactConsentsGet(t.Context(), vantageConsentParams(fixtures.VantageOptedOutAutomationID))
	require.NoError(t, err)
	broadcasts := siteChannelOf(t, c, vantageConsentParams(fixtures.VantageOptedOutBroadcastsID), siteapi.ChannelStateChannelEmail)
	automationEmail, ok := lo.Find(automation.Channels, func(e siteapi.ChannelConsent) bool { return e.Channel == siteapi.ChannelStateChannelEmail })
	require.True(t, ok)

	assert.Equal(t, []siteapi.ConsentAutomation{{ID: testhelper.EID[siteapi.EntityId](fixtures.AutomationVantageWelcomeID), Name: fixtures.AutomationVantageWelcomeName}}, automation.Automations)
	assert.Empty(t, automation.Broadcasts)
	assert.True(t, automationEmail.OptedOutBy.Null, "an Automation's opt-out leaves the Channel open")
	assert.Equal(t, siteapi.NewNilStandingOptOut(broadcasts.OptOuts[0]), broadcasts.OptedOutBy)
}

// The consent read replaces the page's SMS consent read and Engagement tracking read: neither
// answers any more. The Engagement tracking path still takes the POST that records a consent, so a
// GET of it is refused as a method the path does not take.
func TestThePageReadsTheConsentReadReplacesAreGone(t *testing.T) {
	env := testhelper.Setup(t)
	token := env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	status := func(read string) int {
		path := fmt.Sprintf("/site/workspaces/%d/contacts/%d/%s", fixtures.AcmeID, fixtures.ContactAliceID, read)
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
		req.AddCookie(testhelper.RequestCookie("JWT", token))
		return env.Serve(req).Code
	}

	assert.Equal(t, map[string]int{"sms-consent": http.StatusNotFound, "engagement-tracking": http.StatusMethodNotAllowed, "consent": http.StatusOK},
		map[string]int{"sms-consent": status("sms-consent"), "engagement-tracking": status("engagement-tracking"), "consent": status("consent")})
}
