package site_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// channelConsent is one Channel's entry in a consent read, the zero one when the read has none.
func channelConsent(consent *siteapi.ContactConsent, ch siteapi.ChannelStateChannel) siteapi.ChannelConsent {
	entry, _ := lo.Find(consent.Channels, func(e siteapi.ChannelConsent) bool { return e.Channel == ch })
	return entry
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

// The Contact's page reads each Channel's state from the consent read: Vantage holds one Contact per
// state (fixtures/contacts.yml), and a Channel the Contact has no Destination on is left out.
func TestSiteContactConsentsGetHoldsEachChannelState(t *testing.T) {
	env := testhelper.Setup(t)
	vera := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)
	const email, sms = siteapi.ChannelStateChannelEmail, siteapi.ChannelStateChannelSMS
	const telegram, whatsapp = siteapi.ChannelStateChannelTelegram, siteapi.ChannelStateChannelWhatsapp
	const mayReceive, needsConfirmation = siteapi.ChannelStateMayReceive, siteapi.ChannelStateNeedsConfirmation
	const optedOut, suppressed = siteapi.ChannelStateOptedOut, siteapi.ChannelStateSuppressed
	for name, tc := range map[string]struct {
		contactID int64
		want      map[siteapi.ChannelStateChannel]siteapi.ChannelState
	}{
		"reachable": {fixtures.VantageReachableID, map[siteapi.ChannelStateChannel]siteapi.ChannelState{
			email: mayReceive, sms: mayReceive, telegram: mayReceive, whatsapp: needsConfirmation,
		}},
		"suppressed": {fixtures.VantageSuppressedID, map[siteapi.ChannelStateChannel]siteapi.ChannelState{
			email: suppressed, sms: suppressed, telegram: suppressed, whatsapp: needsConfirmation,
		}},
		"opted out of everything": {fixtures.VantageOptedOutEverythingID, map[siteapi.ChannelStateChannel]siteapi.ChannelState{
			email: optedOut, sms: optedOut, telegram: optedOut, whatsapp: needsConfirmation,
		}},
		"opted out of Broadcasts": {fixtures.VantageOptedOutBroadcastsID, map[siteapi.ChannelStateChannel]siteapi.ChannelState{
			email: optedOut, telegram: optedOut,
		}},
		"opted out of an Automation": {fixtures.VantageOptedOutAutomationID, map[siteapi.ChannelStateChannel]siteapi.ChannelState{
			email: mayReceive, telegram: mayReceive,
		}},
		"unconfirmed": {fixtures.VantageUnconfirmedID, map[siteapi.ChannelStateChannel]siteapi.ChannelState{
			email: siteapi.ChannelStateNotVerified, sms: needsConfirmation, whatsapp: needsConfirmation,
		}},
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteContactConsentsGetParams{WorkspaceID: eid(fixtures.VantageID), ContactID: eid(tc.contactID)}

			consent, err := vera.SiteContactConsentsGet(t.Context(), params)

			require.NoError(t, err)
			states := lo.SliceToMap(consent.Channels, func(e siteapi.ChannelConsent) (siteapi.ChannelStateChannel, siteapi.ChannelState) {
				return e.Channel, e.State
			})
			assert.Equal(t, tc.want, states)
		})
	}
}

// A suppressed address reads its Suppression's cause and time.
func TestSiteContactConsentsGetHoldsTheSuppression(t *testing.T) {
	env := testhelper.Setup(t)
	vera := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)
	params := siteapi.SiteContactConsentsGetParams{WorkspaceID: eid(fixtures.VantageID), ContactID: eid(fixtures.VantageSuppressedID)}

	consent, err := vera.SiteContactConsentsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilDestinationSuppression(siteapi.DestinationSuppression{
		Reason: siteapi.SuppressionReasonManual, SuppressedAt: siteapi.Timestamp(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)),
	}), channelConsent(consent, siteapi.ChannelStateChannelEmail).Suppression)
}

// An address that left one Automation by its email's link lists the opt-out with the Automation of the
// message, which the read names, so the page shows it without reading it. That opt-out leaves the
// Channel open.
func TestSiteContactConsentsGetHoldsAnOptOutOfAnAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	vera := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)
	params := siteapi.SiteContactConsentsGetParams{WorkspaceID: eid(fixtures.VantageID), ContactID: eid(fixtures.VantageOptedOutAutomationID)}

	consent, err := vera.SiteContactConsentsGet(t.Context(), params)

	require.NoError(t, err)
	email := channelConsent(consent, siteapi.ChannelStateChannelEmail)
	assert.Equal(t, []siteapi.StandingOptOut{{
		SendingSource: siteapi.SendingSource{
			Kind: siteapi.SendingSourceKindAutomation, AutomationID: siteapi.NewOptEntityID(eid(fixtures.AutomationVantageWelcomeID)),
		},
		OptedOutAt: siteapi.Timestamp(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)),
		Via:        siteapi.NewNilOptOutVia(siteapi.OptOutViaLink),
		Message: siteapi.NewNilOptOutMessage(siteapi.OptOutMessage{
			BroadcastID: siteapi.NilEntityID{Null: true}, AutomationID: siteapi.NewNilEntityID(eid(fixtures.AutomationVantageWelcomeID)),
		}),
	}}, email.OptOuts)
	assert.True(t, email.OptedOutBy.Null, "an Automation's opt-out leaves the Channel open")
	assert.Equal(t, []siteapi.ConsentAutomation{{ID: eid(fixtures.AutomationVantageWelcomeID), Name: fixtures.AutomationVantageWelcomeName}}, consent.Automations)
	assert.Empty(t, consent.Broadcasts)
}

// An address that left Broadcasts by hand lists the opt-out with no message, and the read says that it is
// the one that stops the Channel's Broadcasts.
func TestSiteContactConsentsGetHoldsAnOptOutOfBroadcasts(t *testing.T) {
	env := testhelper.Setup(t)
	vera := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)
	params := siteapi.SiteContactConsentsGetParams{WorkspaceID: eid(fixtures.VantageID), ContactID: eid(fixtures.VantageOptedOutBroadcastsID)}

	consent, err := vera.SiteContactConsentsGet(t.Context(), params)

	require.NoError(t, err)
	optOut := siteapi.StandingOptOut{
		SendingSource: siteapi.SendingSource{Kind: siteapi.SendingSourceKindBroadcasts},
		OptedOutAt:    siteapi.Timestamp(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)),
		Via:           siteapi.NewNilOptOutVia(siteapi.OptOutViaManual),
		Message:       siteapi.NilOptOutMessage{Null: true},
	}
	email := channelConsent(consent, siteapi.ChannelStateChannelEmail)
	assert.Equal(t, []siteapi.StandingOptOut{optOut}, email.OptOuts)
	assert.Equal(t, siteapi.NewNilStandingOptOut(optOut), email.OptedOutBy)
}
