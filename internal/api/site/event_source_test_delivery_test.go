package site_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/trackingattempts"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A test delivery is parsed and reported in Live events, and nothing else comes of it: no Contact, no Event
// that would take the message id from the live one, and no use of the Key or delivery of the input, so a quiet
// input stays quiet.
func TestEventSourceTestDeliveryReportsParsingAndRecordsNothingElse(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	key := eventInputKey("inbackendkp2")
	rejected := testhelper.Document(t, map[string]any{"type": "unknown", "messageId": key})
	batch := testhelper.Document(t, map[string]any{"batch": []json.RawMessage{
		json.RawMessage(`{"type":"track","event":"Sample signup","anonymousId":"sample-visitor","messageId":"sample-track","arbitrary":"opaque-private-data"}`),
		json.RawMessage(`{"type":"identify","userId":"sample-person","anonymousId":"sample-visitor","messageId":"sample-identify","traits":{"email":"sample@example.com"}}`),
		json.RawMessage(`{"type":"group","userId":"sample-user","groupId":"sample-group","messageId":"sample-group"}`),
		json.RawMessage(rejected),
	}})

	answer := deliverToInput(t, env, "/sources/segment/test", key, batch)

	require.Equal(t, http.StatusOK, answer.Code)
	assert.NotContains(t, answer.Body.String(), key)
	attempts := newInputAttempts(t, env)
	outcomes := attemptOutcomeNames(attempts)
	assert.Equal(t, []string{
		trackingattempts.OutcomeTestParsed, trackingattempts.OutcomeTestParsed, trackingattempts.OutcomeTestIgnored, trackingattempts.OutcomeTestRejected,
	}, outcomes)
	stored := inputAttemptsText(attempts)
	assert.NotContains(t, stored, key)
	assert.NotContains(t, stored, "opaque-private-data")
	people := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.EventInputsID)).IDsX(t.Context())
	assert.Empty(t, people)
	recorded := env.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.EventInputsID)).IDsX(t.Context())
	assert.Equal(t, []int64{fixtures.EventEventInputsPricingID}, recorded)
	current := env.Unscoped.EventSourceKey.GetX(t.Context(), fixtures.EventInputsKeyBackendID)
	assert.Nil(t, current.LastUsedAt)
	input := env.Unscoped.EventSourceInput.GetX(t.Context(), fixtures.EventInputsBackendID)
	assert.WithinDuration(t, env.FixturesNow().Add(-72*time.Hour), *input.LastDeliveredAt, time.Second)
}

// The test endpoints admit whoever the live one does.
func TestEventSourceTestEndpointsAnswerTheAccessOfTheKey(t *testing.T) {
	for name, tc := range map[string]struct {
		path, prefix, body string
		status             int
	}{
		"access":                        {"/sources/segment/test-auth", "inwebsitekey", "", http.StatusOK},
		"access of an unknown Key":      {"/sources/segment/test-auth", "nosuchkey000", "", http.StatusUnauthorized},
		"access on another platform":    {"/sources/rudderstack/test-auth", "inwebsitekey", "", http.StatusUnauthorized},
		"access of a disabled input":    {"/sources/segment/test-auth", "inpausedkey2", "", http.StatusForbidden},
		"a message to a disabled input": {"/sources/segment/test", "inpausedkey2", inputTrack, http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			answer := deliverToInput(t, env, tc.path, eventInputKey(tc.prefix), tc.body)

			assert.Equal(t, tc.status, answer.Code)
			attempts := newInputAttempts(t, env)
			assert.Empty(t, attempts)
		})
	}
}
