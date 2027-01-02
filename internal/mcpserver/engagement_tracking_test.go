package mcpserver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An agent records a refusal of tracking over MCP, and cannot widen it again: a grant over the
// refusal is a conflict, as on /api (ADR 0121).
func TestMCPRecordsARefusalOfTrackingAndRefusesAGrantOverIt(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeContactsWrite, apitokens.ScopeContactsRead))
	observation := map[string]any{"channel": "email", "destination": fixtures.ContactAliceEmail}

	denied := call(t, s, "engagement_tracking_refusals_create", observation)
	granted := call(t, s, "engagement_tracking_grants_create", observation)
	read := call(t, s, "contact_consents_get", map[string]any{"contactId": testhelper.ID(fixtures.ContactAliceID)})

	require.False(t, denied.IsError, denied.Text)
	assert.True(t, granted.IsError)
	assert.Contains(t, granted.Text, "HTTP 409 Conflict")
	assert.Contains(t, granted.Text, "only the person can lift a refusal")
	require.False(t, read.IsError, read.Text)
	assert.Contains(t, read.Text, `"state":"denied"`)
}

// An Agent connection without contacts:write cannot record a consent.
func TestMCPRecordingTrackingConsentNeedsContactsWrite(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeContactsRead))

	res := call(t, s, "engagement_tracking_refusals_create", map[string]any{
		"channel": "email", "destination": fixtures.ContactAliceEmail,
	})
	read := call(t, s, "contact_consents_get", map[string]any{"contactId": testhelper.ID(fixtures.ContactAliceID)})

	assert.True(t, res.IsError)
	assert.Contains(t, res.Text, "contacts:write")
	assert.Contains(t, read.Text, `"state":"default"`)
}

// An agent records a refusal of a phone and of a Telegram chat over MCP, and a grant over either
// is a conflict.
func TestMCPRecordsARefusalOfTrackingOfAPhoneAndAChat(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeContactsWrite, apitokens.ScopeContactsRead))
	onSMS := map[string]any{"channel": "sms", "destination": fixtures.ContactTexterPhone}
	onTelegram := map[string]any{"channel": "telegram", "destination": fixtures.BindingLiamDestination}

	smsDenied := call(t, s, "engagement_tracking_refusals_create", onSMS)
	chatDenied := call(t, s, "engagement_tracking_refusals_create", onTelegram)
	smsGranted := call(t, s, "engagement_tracking_grants_create", onSMS)
	chatGranted := call(t, s, "engagement_tracking_grants_create", onTelegram)
	read := call(t, s, "contact_consents_get", map[string]any{"contactId": testhelper.ID(fixtures.ContactTexterID)})

	require.False(t, smsDenied.IsError, smsDenied.Text)
	require.False(t, chatDenied.IsError, chatDenied.Text)
	assert.Contains(t, smsGranted.Text, "HTTP 409 Conflict")
	assert.Contains(t, chatGranted.Text, "HTTP 409 Conflict")
	var consent externalapi.ContactConsent
	require.NoError(t, consent.UnmarshalJSON([]byte(read.Text)), read.Text)
	type address struct {
		channel     externalapi.EngagementTrackingChannel
		destination string
	}
	tracking := make(map[address]externalapi.EngagementTrackingConsent)
	for _, channel := range consent.Channels {
		for _, recorded := range channel.EngagementTracking {
			tracking[address{recorded.Channel, recorded.Destination}] = recorded
		}
	}
	phone := tracking[address{externalapi.EngagementTrackingChannelSMS, fixtures.ContactTexterPhone}]
	assert.Equal(t, externalapi.EngagementTrackingDecisionDontTrack, phone.Effective)
	assert.Equal(t, externalapi.EngagementTrackingProvenanceImported, phone.Provenance.Value)
	assert.Equal(t, externalapi.EngagementTrackingReadingDenied, phone.State)
}

// An agent looks up the state of an address over MCP, with the address in the arguments: a
// Suppression it recorded for an address no Contact holds reads back, and a read-only token is enough.
func TestMCPLooksUpTheStateOfAnAddressNoContactHolds(t *testing.T) {
	env := testhelper.Setup(t)
	writer := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeSuppressionsWrite))
	reader := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeContactsRead))
	suppressed := call(t, writer, "suppressions_create", map[string]any{"destination": "stranger@example.com"})
	require.False(t, suppressed.IsError, suppressed.Text)

	res := call(t, reader, "destination_lookups_create", map[string]any{"destination": "Stranger@example.com"})

	require.False(t, res.IsError, res.Text)
	assert.Contains(t, res.Text, `"destination":"stranger@example.com"`)
	assert.Contains(t, res.Text, `"reason":"manual"`)
}
