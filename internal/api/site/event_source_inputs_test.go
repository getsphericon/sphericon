package site_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func postEventSourceInput(t *testing.T, env *testhelper.TestEnv, key, message string, wantStatus int) {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/sources/segment", strings.NewReader(message))
	req.Header.Set("Authorization", "Bearer "+key)
	rec := env.Serve(req)
	require.Equal(t, wantStatus, rec.Code, rec.Body.String())
}

// fixtureInputMessage is the recorded message of the platform with some of its fields replaced.
func fixtureInputMessage(t *testing.T, platform, name string, replacements map[string]any) string {
	t.Helper()
	raw, err := integrationstest.ForwardedFixture(platform, name)
	require.NoError(t, err)
	var message map[string]any
	require.NoError(t, json.Unmarshal(raw, &message))
	maps.Copy(message, replacements)
	data, err := json.Marshal(message)
	require.NoError(t, err)
	return string(data)
}

// deliverToInput posts body to the path with the Key and answers what came back.
func deliverToInput(t *testing.T, env *testhelper.TestEnv, path, key, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)
	return env.Serve(req)
}

// newInputAttempts are the attempts of EventInputs recorded by the test, the first first.
func newInputAttempts(t *testing.T, env *testhelper.TestEnv) []*ent.TrackingAttempt {
	t.Helper()
	return env.Unscoped.TrackingAttempt.Query().
		Where(trackingattempt.WorkspaceID(fixtures.EventInputsID), trackingattempt.IDGT(fixtures.AttemptEventInputsBrowserID)).
		Order(ent.Asc(trackingattempt.FieldID)).AllX(t.Context())
}

func attemptOutcomeNames(attempts []*ent.TrackingAttempt) []string {
	return lo.Map(attempts, func(attempt *ent.TrackingAttempt, _ int) string { return attempt.Outcome })
}

// inputAttemptsText is all the attempts store, to look for what they must not.
func inputAttemptsText(attempts []*ent.TrackingAttempt) string {
	return strings.Join(lo.Map(attempts, func(attempt *ent.TrackingAttempt, _ int) string { return attempt.String() }), "\n")
}

const inputTrack = `{"type":"track","anonymousId":"browser-2","event":"Viewed pricing","messageId":"pricing-2"}`

// Both Keys of a rotation open the input until the overlap ends. A disabled input refuses the Keys that would
// open it, and one that expired opens nothing whatever the input's state.
func TestEventSourceDeliveryIsAdmittedByTheKeyAndTheStateOfItsInput(t *testing.T) {
	for name, tc := range map[string]struct {
		path, prefix string
		status       int
		outcomes     []string
	}{
		"the only Key":                        {"/sources/segment", "inwebsitekey", http.StatusOK, []string{"accepted"}},
		"a predecessor in its overlap":        {"/sources/segment", "inrotatingp1", http.StatusOK, []string{"accepted"}},
		"its successor":                       {"/sources/segment", "inrotatingp2", http.StatusOK, []string{"accepted"}},
		"a predecessor after its overlap":     {"/sources/segment", "inrotatedkp1", http.StatusUnauthorized, []string{}},
		"a disabled input":                    {"/sources/segment", "inpausedkey2", http.StatusForbidden, []string{}},
		"a disabled input, by a predecessor":  {"/sources/segment", "inpausedkey1", http.StatusForbidden, []string{}},
		"a disabled input, by an expired Key": {"/sources/segment", "inpausedrot1", http.StatusUnauthorized, []string{}},
		"another platform":                    {"/sources/rudderstack", "inwebsitekey", http.StatusUnauthorized, []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.SetupAtFixturesNow(t)

			answer := deliverToInput(t, env, tc.path, eventInputKey(tc.prefix), inputTrack)

			assert.Equal(t, tc.status, answer.Code)
			outcomes := attemptOutcomeNames(newInputAttempts(t, env))
			assert.Equal(t, tc.outcomes, outcomes)
		})
	}
}

// Any authenticated message is a use of its Key, and only one that is taken is a delivery of the input: an
// Identify and a Backfill are, a refused and an ignored call are not.
func TestEventSourceMessageRecordsTheUseOfItsKeyAndTheDeliveryOfItsInput(t *testing.T) {
	const twoHoursAgo = -2 * time.Hour
	for name, tc := range map[string]struct {
		message   string
		status    int
		delivered time.Duration
	}{
		"a track":     {inputTrack, http.StatusOK, 0},
		"an identify": {`{"type":"identify","userId":"desk-1","messageId":"m-1","traits":{"plan":"pro"}}`, http.StatusOK, 0},
		"a Backfill": {`{"type":"track","event":"Course Started","userId":"desk-1","messageId":"m-1","timestamp":"2025-06-01T10:00:00Z"}`,
			http.StatusOK, 0},
		"a refused call":  {`{"type":"track","userId":"desk-1","messageId":"m-1"}`, http.StatusBadRequest, twoHoursAgo},
		"an ignored call": {`{"type":"group","userId":"desk-1","groupId":"g-1","messageId":"m-1"}`, http.StatusOK, twoHoursAgo},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.SetupAtFixturesNow(t)

			answer := deliverToInput(t, env, "/sources/segment", eventInputKey("inwebsitekey"), tc.message)

			require.Equal(t, tc.status, answer.Code)
			key := env.Unscoped.EventSourceKey.GetX(t.Context(), fixtures.EventInputsKeyWebsiteID)
			assert.WithinDuration(t, env.FixturesNow(), *key.LastUsedAt, time.Second)
			input := env.Unscoped.EventSourceInput.GetX(t.Context(), fixtures.EventInputsWebsiteID)
			assert.WithinDuration(t, env.FixturesNow().Add(tc.delivered), *input.LastDeliveredAt, time.Second)
		})
	}
}

// During a rotation the use of a predecessor is its own, so the Member sees whether anything still sends it.
func TestEventSourceMessageRecordsTheUseOfAPredecessorApart(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)

	answer := deliverToInput(t, env, "/sources/segment", eventInputKey("inrotatingp1"), inputTrack)

	require.Equal(t, http.StatusOK, answer.Code)
	previous := env.Unscoped.EventSourceKey.GetX(t.Context(), fixtures.EventInputsKeyRotatingPreviousID)
	assert.NotNil(t, previous.LastUsedAt)
	current := env.Unscoped.EventSourceKey.GetX(t.Context(), fixtures.EventInputsKeyRotatingID)
	assert.Nil(t, current.LastUsedAt)
}

// A message id is of its input: Website delivered pricing-1 already, so a retry through it changes nothing and
// the same id through another input is another Event. The Visitor is of the platform, the same for both.
func TestEventSourceInputsKeepTheirOwnRetriesAndShareTheVisitor(t *testing.T) {
	const track = `{"type":"track","anonymousId":"browser-1","event":"Pricing Viewed","messageId":"pricing-1"}`
	for name, tc := range map[string]struct {
		prefix   string
		outcomes []string
		inputs   []int64
	}{
		"a retry":       {"inwebsitekey", []string{"duplicate"}, []int64{fixtures.EventInputsWebsiteID}},
		"another input": {"inbackendkp2", []string{"accepted"}, []int64{fixtures.EventInputsWebsiteID, fixtures.EventInputsBackendID}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			answer := deliverToInput(t, env, "/sources/segment", eventInputKey(tc.prefix), track)

			require.Equal(t, http.StatusOK, answer.Code)
			outcomes := attemptOutcomeNames(newInputAttempts(t, env))
			assert.Equal(t, tc.outcomes, outcomes)
			viewed := env.Unscoped.Event.Query().
				Where(event.EventSourceID(fixtures.EventSourceEventInputsSegmentID), event.VisitorID("browser-1")).
				Order(ent.Asc(event.FieldID)).AllX(t.Context())
			inputs := lo.Map(viewed, func(e *ent.Event, _ int) int64 { return *e.EventSourceInputID })
			assert.Equal(t, tc.inputs, inputs)
		})
	}
}
