package site_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/trackingattempt"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Live events say why they rejected something in the Instance's language, while the API that was
// called goes on answering in English (ADR 0381).

// newLiveReasons are the reasons of the Live events the Workspace recorded after the last of the fixtures.
func newLiveReasons(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []string {
	t.Helper()
	reasons, err := env.Unscoped.TrackingAttempt.Query().
		Where(trackingattempt.WorkspaceID(workspaceID), trackingattempt.CreatedAtGT(env.FixturesNow())).
		Select(trackingattempt.FieldReason).Strings(t.Context())
	require.NoError(t, err)
	return reasons
}

func TestAnUnreadableLiveEventsReasonIsInTheInstancesLanguage(t *testing.T) {
	undecoded := i18n.TIn(i18n.Spanish, i18n.ErrorsLiveRequestUndecoded, nil)
	wrongValue := i18n.TIn(i18n.Spanish, i18n.ProblemInvalidType, nil)
	const undecodedDetail = "operation CollectEventsCreate: decode request: decode application/json: decode CollectEventsInput: "
	noID := i18n.Joined(": ", i18n.Msg(i18n.ErrorsEventRejected, nil), i18n.Msg(i18n.ErrorsEventMessageIdRequired, nil)).In(i18n.Spanish)
	for name, tc := range map[string]struct {
		path, header, key, body string
		workspaceID             int64
		reason, detail          string
	}{
		"a value of another type": {
			"/collect/events", "X-Collect-Key", fixtures.AcmeCollectKey, `{"events":[{"visitorId":"v-1","action":7}]}`,
			fixtures.AcmeID, "/events/0/action: " + wrongValue,
			undecodedDetail + `callback: decode field "events": callback: decode CollectEventInput: callback: decode field "action": unexpected byte 55 '7' at 39`,
		},
		"cut short": {
			"/collect/events", "X-Collect-Key", fixtures.AcmeCollectKey, `{"events":`,
			fixtures.AcmeID, undecoded, undecodedDetail + "unexpected EOF",
		},
		// JSON that fails at its root names no property to say it of.
		"of another type at its root": {
			"/collect/events", "X-Collect-Key", fixtures.AcmeCollectKey, `[]`,
			fixtures.AcmeID, undecoded, undecodedDetail + `"{" expected: unexpected byte 91 '[' at 0`,
		},
		"without a message id": {
			"/sources/segment", "Authorization", "Bearer omes_starksegment_stark-segment-secret-0000000000000000000", `{"type":"track","anonymousId":"v-3","event":"Seen"}`,
			fixtures.StarkID, noID, "the event was refused: messageId is required: supply a stable ID and reuse it on retries",
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithLocale(t, "es"))
			request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, tc.path, strings.NewReader(tc.body))
			request.Header.Set("Content-Type", "application/json")
			request.Header.Set(tc.header, tc.key)

			answer := env.Serve(request)

			assert.Equal(t, http.StatusBadRequest, answer.Code)
			var problem struct {
				Detail string `json:"detail"`
			}
			err := json.Unmarshal(answer.Body.Bytes(), &problem)
			require.NoError(t, err)
			assert.Equal(t, tc.detail, problem.Detail)
			reasons := newLiveReasons(t, env, tc.workspaceID)
			assert.Equal(t, []string{tc.reason}, reasons)
		})
	}
}

// An Event of a batch that claims an action of the system is rejected alone: the answer says so in English.
func TestARejectedLiveEventsReasonIsInTheInstancesLanguage(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithLocale(t, "es"))
	tracker := env.CollectAcme(t)
	form := &collectapi.CollectEventsInput{
		Events: []collectapi.CollectEventInput{{VisitorID: "v-4", Action: systemevent.EmailOpened, ClientEventID: "reserved-1"}},
	}

	// test writes: the intake is the operation under test: it rejects the Event
	answer, err := tracker.CollectEventsCreate(t.Context(), form)

	require.NoError(t, err)
	rejected := lo.Map(answer.Results, func(r collectapi.CollectEventResult, _ int) bool { return !r.Error.Null })
	require.Equal(t, []bool{true}, rejected)
	assert.Contains(t, answer.Results[0].Error.Value.Detail.Value, `action "email.opened" is reserved for the system`)
	reserved := i18n.Joined(": ", i18n.Msg(i18n.ErrorsEventRejected, nil),
		i18n.Msg(i18n.ErrorsEventActionReserved, map[string]any{"Action": systemevent.EmailOpened})).In(i18n.Spanish)
	reasons := newLiveReasons(t, env, fixtures.AcmeID)
	assert.Equal(t, []string{reserved}, reasons)
}
