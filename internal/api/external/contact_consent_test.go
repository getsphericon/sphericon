package external_test

import (
	"fmt"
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
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// consentOf reads, through the API, the consent of a Contact.
func consentOf(t *testing.T, c *externalapi.Client, contactID int64) *externalapi.ContactConsent {
	t.Helper()
	read, err := c.ContactConsentsGet(t.Context(), externalapi.ContactConsentsGetParams{ContactId: entityIDString(contactID)})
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

// Vantage holds one Contact per Channel state (fixtures/contacts.yml): the read gives each Channel
// the Contact has a Destination on, with its state, and leaves out a Channel it has none on.
func TestTheConsentReadGivesEachChannelItsState(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.VantageID, apitokens.ScopeContactsRead))

	states := map[string]map[externalapi.ChannelStateChannel]externalapi.ChannelState{
		"reachable":            statesOf(consentOf(t, c, fixtures.VantageReachableID)),
		"suppressed":           statesOf(consentOf(t, c, fixtures.VantageSuppressedID)),
		"opted out everything": statesOf(consentOf(t, c, fixtures.VantageOptedOutEverythingID)),
		"opted out broadcasts": statesOf(consentOf(t, c, fixtures.VantageOptedOutBroadcastsID)),
		"opted out automation": statesOf(consentOf(t, c, fixtures.VantageOptedOutAutomationID)),
		"unconfirmed":          statesOf(consentOf(t, c, fixtures.VantageUnconfirmedID)),
	}

	email, sms, telegram := externalapi.ChannelStateChannelEmail, externalapi.ChannelStateChannelSMS, externalapi.ChannelStateChannelTelegram
	assert.Equal(t, map[string]map[externalapi.ChannelStateChannel]externalapi.ChannelState{
		"reachable": {email: externalapi.ChannelStateMayReceive, sms: externalapi.ChannelStateMayReceive, telegram: externalapi.ChannelStateMayReceive},
		"suppressed": {
			email: externalapi.ChannelStateSuppressed, sms: externalapi.ChannelStateSuppressed, telegram: externalapi.ChannelStateSuppressed,
		},
		"opted out everything": {
			email: externalapi.ChannelStateOptedOut, sms: externalapi.ChannelStateOptedOut, telegram: externalapi.ChannelStateOptedOut,
		},
		"opted out broadcasts": {email: externalapi.ChannelStateOptedOut, telegram: externalapi.ChannelStateOptedOut},
		"opted out automation": {email: externalapi.ChannelStateMayReceive, telegram: externalapi.ChannelStateMayReceive},
		"unconfirmed":          {email: externalapi.ChannelStateNeedsConfirmation, sms: externalapi.ChannelStateNeedsConfirmation},
	}, states)
}

// An address that left one Automation by the link of its email reads `may_receive`, with the
// opt-out listed under the state: the Sending source, when, how, and the Automation of the message
// it answered. Its imported Confirmation carries its evidence, and its refusal of tracking stands.
func TestTheConsentReadListsAnOptOutOfOneAutomationWithItsMessage(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.VantageID, apitokens.ScopeContactsRead))

	read := consentOf(t, c, fixtures.VantageOptedOutAutomationID)

	email := channelOf(t, read, externalapi.ChannelStateChannelEmail)
	at := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	assert.Equal(t, externalapi.NewNilString(fixtures.VantageOptedOutAutomationEmail), email.Destination)
	assert.Equal(t, externalapi.ChannelStateMayReceive, email.State)
	assert.Equal(t, []externalapi.StandingOptOut{{
		SendingSource: externalapi.SendingSource{
			Kind:         externalapi.SendingSourceKindAutomation,
			AutomationId: externalapi.NewOptEntityId(entityIDString(fixtures.AutomationVantageWelcomeID)),
		},
		OptedOutAt: externalapi.Timestamp(at),
		Via:        externalapi.NewNilOptOutVia(externalapi.OptOutViaLink),
		Message: externalapi.NewNilOptOutMessage(externalapi.OptOutMessage{
			BroadcastId:  externalapi.NilEntityId{Null: true},
			AutomationId: externalapi.NewNilEntityId(entityIDString(fixtures.AutomationVantageWelcomeID)),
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
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.VantageID, apitokens.ScopeContactsRead))

	broadcasts := channelOf(t, consentOf(t, c, fixtures.VantageOptedOutBroadcastsID), externalapi.ChannelStateChannelEmail)
	everything := channelOf(t, consentOf(t, c, fixtures.VantageOptedOutEverythingID), externalapi.ChannelStateChannelEmail)

	assert.Equal(t, []externalapi.StandingOptOut{{
		SendingSource: externalapi.SendingSource{Kind: externalapi.SendingSourceKindBroadcasts},
		OptedOutAt:    externalapi.Timestamp(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)),
		Via:           externalapi.NewNilOptOutVia(externalapi.OptOutViaManual),
		Message:       externalapi.NilOptOutMessage{Null: true},
	}}, broadcasts.OptOuts)
	assert.Equal(t, []externalapi.StandingOptOut{{
		SendingSource: externalapi.SendingSource{Kind: externalapi.SendingSourceKindEverything},
		OptedOutAt:    externalapi.Timestamp(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)),
		Via:           externalapi.NilOptOutVia{Null: true},
		Message:       externalapi.NilOptOutMessage{Null: true},
	}}, everything.OptOuts)
}

// An opt-out of an Automation recorded through the API names the Automation as its Sending source,
// and no message: the person used no link.
func TestTheConsentReadNamesNoMessageForAnAutomationOptOutRecordedByHand(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearerFor(t, fixtures.VantageID, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)
	c := env.ExternalWithToken(t, bearer)
	_, err := c.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{
		Destination:   fixtures.VantageReachableEmail,
		SendingSource: testhelper.SendingSourceIn(sendingsource.Automation(fixtures.AutomationVantageWelcomeID)),
	}, externalapi.UnsubscribesCreateParams{})
	require.NoError(t, err)

	email := channelOf(t, consentOf(t, c, fixtures.VantageReachableID), externalapi.ChannelStateChannelEmail)

	optOuts := lo.Map(email.OptOuts, func(o externalapi.StandingOptOut, _ int) [3]any {
		return [3]any{o.SendingSource.AutomationId.Value, o.Via.Value, o.Message.Null}
	})
	assert.Equal(t, [][3]any{{entityIDString(fixtures.AutomationVantageWelcomeID), externalapi.OptOutViaManual, true}}, optOuts)
	assert.Equal(t, externalapi.ChannelStateMayReceive, email.State)
}

// The read needs contacts:read, and answers 404 for a Contact of another Workspace.
func TestTheConsentReadNeedsContactsReadAndAContactOfTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	writer := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.VantageID, apitokens.ScopeContactsWrite))
	reader := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.VantageID, apitokens.ScopeContactsRead))

	_, withoutScope := writer.ContactConsentsGet(t.Context(), externalapi.ContactConsentsGetParams{ContactId: entityIDString(fixtures.VantageReachableID)})
	_, elsewhere := reader.ContactConsentsGet(t.Context(), externalapi.ContactConsentsGetParams{ContactId: entityIDString(fixtures.ContactAliceID)})

	testhelper.ExternalRefusal(t, withoutScope, 403)
	testhelper.ExternalRefusal(t, elsewhere, 404)
}

// An API client (and so an agent over MCP) reads a Contact's SMS consent as the Contact's page
// does: the Confirmation with its provenance and evidence, then the opt-out that ends it (ADR 0077).
// Krusty has a phone of each: no consent yet, a Confirmation, and an opt-out recorded by hand.
func TestAnAPIClientReadsAContactsSMSConfirmationAndOptOut(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.KrustyID, apitokens.ScopeContactsRead))

	none := channelOf(t, consentOf(t, c, fixtures.ContactKrustyTexterID), externalapi.ChannelStateChannelSMS)
	consent := channelOf(t, consentOf(t, c, fixtures.ContactKrustyConfirmedID), externalapi.ChannelStateChannelSMS)
	optedOut := channelOf(t, consentOf(t, c, fixtures.ContactKrustyOptedOutID), externalapi.ChannelStateChannelSMS)

	assert.Equal(t, externalapi.NewNilString(fixtures.ContactKrustyTexterPhone), none.Destination)
	assert.Equal(t, externalapi.ChannelStateNeedsConfirmation, none.State)
	assert.True(t, none.Confirmation.Null, "no consent yet")
	assert.Empty(t, none.OptOuts, "no opt-out yet")

	require.False(t, consent.Confirmation.Null)
	evidence := consent.Confirmation.Value
	assert.Equal(t, externalapi.ConfirmationProvenanceImported, evidence.Provenance)
	assert.Equal(t, "Yes, text me offers from Krusty. Reply STOP to opt out.", evidence.Wording.Value)
	assert.Equal(t, "checkout form", evidence.Source.Value)
	assert.Equal(t, "Krusty", evidence.Brand.Value)
	confirmedAt := time.Time(evidence.ConfirmedAt)
	assert.False(t, confirmedAt.IsZero(), "when the number consented")

	vias := lo.Map(optedOut.OptOuts, func(o externalapi.StandingOptOut, _ int) [2]any { return [2]any{o.SendingSource.Kind, o.Via.Value} })
	assert.Equal(t, [][2]any{{externalapi.SendingSourceKindEverything, externalapi.OptOutViaManual}}, vias)
	assert.Equal(t, externalapi.ChannelStateOptedOut, optedOut.State)
	assert.True(t, optedOut.Confirmation.Null, "the opt-out ended the consent")
}

// The consent read replaces the SMS consent read and the Engagement tracking read of a Contact:
// neither answers any more.
func TestTheReadsTheConsentReadReplacesAreGone(t *testing.T) {
	env := testhelper.Setup(t)
	token := env.ScopedBearer(t, apitokens.ScopeContactsRead)
	status := func(read string) int {
		return send(t, env, token, http.MethodGet, fmt.Sprintf("/api/contacts/%d/%s", fixtures.ContactAliceID, read), "", nil).Code
	}

	assert.Equal(t, map[string]int{"sms-consent": http.StatusNotFound, "engagement-tracking": http.StatusNotFound, "consent": http.StatusOK},
		map[string]int{"sms-consent": status("sms-consent"), "engagement-tracking": status("engagement-tracking"), "consent": status("consent")})
}

// A Contact with no email, no phone and no chat holds no Destination: its consent read answers an
// empty list, not a server error (the contract fuzzer creates such a Contact).
func TestTheConsentReadOfAContactWithoutADestinationIsEmpty(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite, apitokens.ScopeContactsRead)
	created, err := c.ContactsCreate(t.Context(), &externalapi.CreateContactInput{
		FirstName: externalapi.NewOptNilString("Nameonly"),
	}, externalapi.ContactsCreateParams{})
	require.NoError(t, err)

	read := consentOf(t, c, testhelper.Key(created.Response.ID))

	assert.Empty(t, read.Channels)
}
