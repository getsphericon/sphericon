package external_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// consentOf reads, through the API, the consent of a Contact.
func consentOf(t *testing.T, c *externalapi.Client, contactID int64) *externalapi.ContactConsent {
	t.Helper()
	read, err := c.ContactConsentsGet(t.Context(), externalapi.ContactConsentsGetParams{ContactID: entityIDString(contactID)})
	require.NoError(t, err)
	return read
}

// statesOf is each Channel's state in a consent read, keyed by the Channel.
func statesOf(read *externalapi.ContactConsent) map[externalapi.ChannelStateChannel]externalapi.ChannelState {
	return lo.SliceToMap(read.Channels, func(c externalapi.ChannelConsent) (externalapi.ChannelStateChannel, externalapi.ChannelState) {
		return c.Channel, c.State
	})
}

// channelOf is the entry of one Channel in a consent read.
func channelOf(t *testing.T, read *externalapi.ContactConsent, ch externalapi.ChannelStateChannel) externalapi.ChannelConsent {
	t.Helper()
	entry, ok := lo.Find(read.Channels, func(c externalapi.ChannelConsent) bool { return c.Channel == ch })
	require.True(t, ok, "an entry for %s", ch)
	return entry
}

// vantageReader reads the consent of Vantage's Contacts.
func vantageReader(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.VantageID, apitokens.ScopeContactsRead))
}

// Vantage holds one Contact per Channel state (fixtures/contacts.yml): the read gives each Channel
// the Contact has a Destination on, with its state, and leaves out a Channel it has none on.
func TestTheConsentReadGivesEachChannelItsState(t *testing.T) {
	email, sms, telegram, whatsapp := externalapi.ChannelStateChannelEmail, externalapi.ChannelStateChannelSMS, externalapi.ChannelStateChannelTelegram, externalapi.ChannelStateChannelWhatsapp
	type states = map[externalapi.ChannelStateChannel]externalapi.ChannelState
	for name, tc := range map[string]struct {
		contact int64
		states  states
	}{
		"reachable": {fixtures.VantageReachableID, states{email: externalapi.ChannelStateMayReceive, sms: externalapi.ChannelStateMayReceive, telegram: externalapi.ChannelStateMayReceive, whatsapp: externalapi.ChannelStateNeedsConfirmation}},
		"suppressed": {fixtures.VantageSuppressedID, states{
			email: externalapi.ChannelStateSuppressed, sms: externalapi.ChannelStateSuppressed, telegram: externalapi.ChannelStateSuppressed, whatsapp: externalapi.ChannelStateNeedsConfirmation,
		}},
		"opted out of everything": {fixtures.VantageOptedOutEverythingID, states{
			email: externalapi.ChannelStateOptedOut, sms: externalapi.ChannelStateOptedOut, telegram: externalapi.ChannelStateOptedOut, whatsapp: externalapi.ChannelStateNeedsConfirmation,
		}},
		"opted out of broadcasts":    {fixtures.VantageOptedOutBroadcastsID, states{email: externalapi.ChannelStateOptedOut, telegram: externalapi.ChannelStateOptedOut}},
		"opted out of an automation": {fixtures.VantageOptedOutAutomationID, states{email: externalapi.ChannelStateMayReceive, telegram: externalapi.ChannelStateMayReceive}},
		"unconfirmed":                {fixtures.VantageUnconfirmedID, states{email: externalapi.ChannelStateNotVerified, sms: externalapi.ChannelStateNeedsConfirmation, whatsapp: externalapi.ChannelStateNeedsConfirmation}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := vantageReader(t, env)

			read, err := c.ContactConsentsGet(t.Context(), externalapi.ContactConsentsGetParams{ContactID: entityIDString(tc.contact)})

			require.NoError(t, err)
			assert.Equal(t, tc.states, statesOf(read))
		})
	}
}

// An address that left one Automation by the link of its email reads `may_receive`, with the
// opt-out listed under the state: the Sending source, when, how, and the Automation of the message
// it answered. Its imported Confirmation carries its evidence, and its refusal of tracking stands.
func TestTheConsentReadListsAnOptOutOfOneAutomationWithItsMessage(t *testing.T) {
	env := testhelper.Setup(t)
	c := vantageReader(t, env)

	read := consentOf(t, c, fixtures.VantageOptedOutAutomationID)

	email := channelOf(t, read, externalapi.ChannelStateChannelEmail)
	at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	assert.Equal(t, externalapi.NewNilString(fixtures.VantageOptedOutAutomationEmail), email.Destination)
	assert.Equal(t, externalapi.ChannelStateMayReceive, email.State)
	assert.Equal(t, []externalapi.StandingOptOut{{
		SendingSource: externalapi.SendingSource{
			Kind:         externalapi.SendingSourceKindAutomation,
			AutomationID: externalapi.NewOptEntityID(entityIDString(fixtures.AutomationVantageWelcomeID)),
		},
		OptedOutAt: externalapi.Timestamp(at),
		Via:        externalapi.NewNilOptOutVia(externalapi.OptOutViaLink),
		Message: externalapi.NewNilOptOutMessage(externalapi.OptOutMessage{
			BroadcastID:  externalapi.NilEntityID{Null: true},
			AutomationID: externalapi.NewNilEntityID(entityIDString(fixtures.AutomationVantageWelcomeID)),
		}),
	}}, email.OptOuts)
	assert.Equal(t, externalapi.NewNilDestinationConfirmation(externalapi.DestinationConfirmation{
		Provenance:  externalapi.ConfirmationProvenanceImported,
		Wording:     externalapi.NewNilString("Send me the Welcome series"),
		Source:      externalapi.NewNilString("vantage.test/signup"),
		Brand:       externalapi.NewNilString("Vantage"),
		ConfirmedAt: externalapi.Timestamp(at),
	}), email.Confirmation)
	assert.True(t, email.Suppression.Null)
	tracking := lo.Map(email.EngagementTracking, func(e externalapi.EngagementTrackingConsent, _ int) [3]string {
		return [3]string{e.Destination, string(e.State), string(e.Provenance.Value)}
	})
	assert.Equal(t, [][3]string{{fixtures.VantageOptedOutAutomationEmail, "denied", "imported"}}, tracking)
}

// An opt-out recorded by hand names no message, and keeps how it was made; an opt-out recorded
// before the way was kept reads without one.
func TestTheConsentReadNamesNoMessageForAnOptOutByHand(t *testing.T) {
	for name, tc := range map[string]struct {
		contact int64
		source  externalapi.SendingSourceKind
		via     externalapi.NilOptOutVia
	}{
		"of broadcasts":             {fixtures.VantageOptedOutBroadcastsID, externalapi.SendingSourceKindBroadcasts, externalapi.NewNilOptOutVia(externalapi.OptOutViaManual)},
		"of everything, way unkept": {fixtures.VantageOptedOutEverythingID, externalapi.SendingSourceKindEverything, externalapi.NilOptOutVia{Null: true}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := vantageReader(t, env)

			read, err := c.ContactConsentsGet(t.Context(), externalapi.ContactConsentsGetParams{ContactID: entityIDString(tc.contact)})

			require.NoError(t, err)
			optOuts := channelOf(t, read, externalapi.ChannelStateChannelEmail).OptOuts
			assert.Equal(t, []externalapi.StandingOptOut{{
				SendingSource: externalapi.SendingSource{Kind: tc.source},
				OptedOutAt:    externalapi.Timestamp(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)),
				Via:           tc.via,
				Message:       externalapi.NilOptOutMessage{Null: true},
			}}, optOuts)
		})
	}
}

// An opt-out of an Automation recorded through the API names the Automation as its Sending source,
// and no message: the person used no link.
func TestTheConsentReadNamesNoMessageForAnAutomationOptOutRecordedByTheAPI(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsRead)

	read, err := c.ContactConsentsGet(t.Context(), externalapi.ContactConsentsGetParams{ContactID: entityIDString(fixtures.ContactOptlineAutomationLeftID)})

	require.NoError(t, err)
	email := channelOf(t, read, externalapi.ChannelStateChannelEmail)
	optOuts := lo.Map(email.OptOuts, func(o externalapi.StandingOptOut, _ int) [3]any {
		return [3]any{o.SendingSource.AutomationID.Value, o.Via.Value, o.Message.Null}
	})
	assert.Equal(t, [][3]any{{entityIDString(fixtures.AutomationOptlineWelcomeID), externalapi.OptOutViaAPI, true}}, optOuts)
	assert.Equal(t, externalapi.ChannelStateMayReceive, email.State)
}

// The read needs contacts:read, and answers 404 for a Contact of another Workspace.
func TestTheConsentReadNeedsContactsRead(t *testing.T) {
	env := testhelper.Setup(t)
	writer := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.VantageID, apitokens.ScopeContactsWrite))

	_, err := writer.ContactConsentsGet(t.Context(), externalapi.ContactConsentsGetParams{ContactID: entityIDString(fixtures.VantageReachableID)})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

func TestTheConsentReadOfAContactOfAnotherWorkspaceIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	c := vantageReader(t, env)

	_, err := c.ContactConsentsGet(t.Context(), externalapi.ContactConsentsGetParams{ContactID: entityIDString(fixtures.ContactAliceID)})

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

// An API client (and so an agent over MCP) reads a Contact's SMS consent as the Contact's page
// does: the Confirmation with its provenance and evidence, then the opt-out that ends it (ADR 0077).
// Krusty has a phone of each: no consent yet, a Confirmation, and an opt-out recorded by hand.
func TestAnAPIClientReadsASMSNumberWithNoConsent(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.KrustyID, apitokens.ScopeContactsRead))

	read, err := c.ContactConsentsGet(t.Context(), externalapi.ContactConsentsGetParams{ContactID: entityIDString(fixtures.ContactKrustyTexterID)})

	require.NoError(t, err)
	sms := channelOf(t, read, externalapi.ChannelStateChannelSMS)
	assert.Equal(t, externalapi.NewNilString(fixtures.ContactKrustyTexterPhone), sms.Destination)
	assert.Equal(t, externalapi.ChannelStateNeedsConfirmation, sms.State)
	assert.True(t, sms.Confirmation.Null, "no consent yet")
	assert.Empty(t, sms.OptOuts, "no opt-out yet")
}

func TestAnAPIClientReadsAContactsSMSConfirmation(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.KrustyID, apitokens.ScopeContactsRead))

	read, err := c.ContactConsentsGet(t.Context(), externalapi.ContactConsentsGetParams{ContactID: entityIDString(fixtures.ContactKrustyConfirmedID)})

	require.NoError(t, err)
	evidence := channelOf(t, read, externalapi.ChannelStateChannelSMS).Confirmation.Value
	stored, err := env.Unscoped.Confirmation.Get(t.Context(), fixtures.ConfirmationKrustyConfirmedID)
	require.NoError(t, err)
	assert.Equal(t, externalapi.ConfirmationProvenanceImported, evidence.Provenance)
	assert.Equal(t, "Yes, text me offers from Krusty. Reply STOP to opt out.", evidence.Wording.Value)
	assert.Equal(t, "checkout form", evidence.Source.Value)
	assert.Equal(t, "Krusty", evidence.Brand.Value)
	assert.Equal(t, stored.CreatedAt.UTC(), time.Time(evidence.ConfirmedAt).UTC(), "when the number consented")
}

func TestAnAPIClientReadsAContactsSMSOptOut(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.KrustyID, apitokens.ScopeContactsRead))

	read, err := c.ContactConsentsGet(t.Context(), externalapi.ContactConsentsGetParams{ContactID: entityIDString(fixtures.ContactKrustyOptedOutID)})

	require.NoError(t, err)
	sms := channelOf(t, read, externalapi.ChannelStateChannelSMS)
	vias := lo.Map(sms.OptOuts, func(o externalapi.StandingOptOut, _ int) [2]any { return [2]any{o.SendingSource.Kind, o.Via.Value} })
	assert.Equal(t, [][2]any{{externalapi.SendingSourceKindEverything, externalapi.OptOutViaManual}}, vias)
	assert.Equal(t, externalapi.ChannelStateOptedOut, sms.State)
	assert.True(t, sms.Confirmation.Null, "the opt-out ended the consent")
}

// A Contact with no email, no phone and no chat holds no Destination: its consent read answers an
// empty list, not a server error (the contract fuzzer creates such a Contact).
func TestTheConsentReadOfAContactWithoutADestinationIsEmpty(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsRead)

	read, err := c.ContactConsentsGet(t.Context(), externalapi.ContactConsentsGetParams{ContactID: entityIDString(fixtures.ContactOptlineNameOnlyID)})

	require.NoError(t, err)
	assert.Empty(t, read.Channels)
}
