package mcpserver_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An agent records a refusal of tracking over MCP, and cannot widen it again: a grant over the
// refusal is a conflict, as on /api (ADR 0121).
func TestMCPRecordsARefusalOfTrackingAndRefusesAGrantOverIt(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.ScopedBearer(t, apitokens.ScopeContactsWrite, apitokens.ScopeContactsRead))
	observation := func(state string) map[string]any {
		return map[string]any{"channel": "email", "destination": fixtures.ContactAliceEmail, "state": state}
	}

	denied := call(t, s, "engagement_tracking_create", observation("denied"))
	granted := call(t, s, "engagement_tracking_create", observation("granted"))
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

	res := call(t, s, "engagement_tracking_create", map[string]any{
		"channel": "email", "destination": fixtures.ContactAliceEmail, "state": "denied",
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
	onSMS := func(state string) map[string]any {
		return map[string]any{"channel": "sms", "destination": fixtures.ContactTexterPhone, "state": state}
	}
	onTelegram := func(state string) map[string]any {
		return map[string]any{"channel": "telegram", "destination": fixtures.BindingLiamDestination, "state": state}
	}

	smsDenied := call(t, s, "engagement_tracking_create", onSMS("denied"))
	chatDenied := call(t, s, "engagement_tracking_create", onTelegram("denied"))
	smsGranted := call(t, s, "engagement_tracking_create", onSMS("granted"))
	chatGranted := call(t, s, "engagement_tracking_create", onTelegram("granted"))
	read := call(t, s, "contact_consents_get", map[string]any{"contactId": testhelper.ID(fixtures.ContactTexterID)})

	require.False(t, smsDenied.IsError, smsDenied.Text)
	require.False(t, chatDenied.IsError, chatDenied.Text)
	assert.Contains(t, smsGranted.Text, "HTTP 409 Conflict")
	assert.Contains(t, chatGranted.Text, "HTTP 409 Conflict")
	assert.Contains(t, read.Text, `"destination":"`+fixtures.ContactTexterPhone+`","effective":"dont_track","provenance":"imported","state":"denied"`)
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
