package site_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// httpSecret is the signing secret the HTTP steps and http Actions of these tests are saved with.
var httpSecret = testhelper.SigningSecret("http")

// An HTTP step's URL, header values and signing secret read blank, the step sent back as read
// keeps them (ADR 0206), and none of them reaches the audit log.
func TestSiteHTTPStepIsMaskedOnReadKeptOnEditAndAbsentFromTheAuditLog(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	body := `{"text":"{{ first_name }}"}`

	created, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Notify Slack", Trigger: testhelper.SiteTrigger("signup"),
		Steps: testhelper.SitePathEdit(siteapi.HTTPStepInput{
			Name:    "notify",
			Body:    body,
			URL:     siteapi.NewOptString(" https://hooks.slack.com/services/T0/SECRETPATH "),
			Headers: []siteapi.AutomationHTTPHeaderInput{{Name: " Authorization ", Value: siteapi.NewOptString("Bearer hunter2")}},
			Secret:  siteapi.NewOptString(httpSecret),
		}),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	res := created

	read := res.Draft.Value.Steps.Steps[0]
	require.Equal(t, siteapi.HTTPStepAutomationStepSum, read.OneOf.Type)
	step := read.OneOf.HTTPStep
	sealedAtCreate := sealedValues(t, env, testhelper.Key(res.ID))
	assert.NotEmpty(t, step.ID)
	assert.True(t, step.HasSecret)
	raw, err := json.Marshal(read)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), "SECRETPATH", "the url is never read back")
	assert.NotContains(t, string(raw), "hunter2", "a header value is never read back")
	assert.Equal(t, []siteapi.AutomationHTTPHeader{{Name: "Authorization", Value: ""}}, step.Headers)
	assert.Empty(t, step.URL)
	assert.Empty(t, step.Secret)

	// The step sent back as it was read, its body edited and its secrets blank, keeps them.
	updated, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Steps: testhelper.SitePathEdit(siteapi.HTTPStepInput{
			Name: step.Name, ID: siteapi.NewOptStepID(step.ID), Body: `{"text":"edited"}`,
			URL: siteapi.NewOptString(step.URL), Secret: siteapi.NewOptString(step.Secret),
			Headers: lo.Map(step.Headers, func(h siteapi.AutomationHTTPHeader, _ int) siteapi.AutomationHTTPHeaderInput {
				return siteapi.AutomationHTTPHeaderInput{Name: h.Name, Value: siteapi.NewOptString(h.Value)}
			}),
		})},
		siteapi.SiteAutomationsUpdateParams{WorkspaceID: workspaceID, AutomationID: res.ID})
	require.NoError(t, err)
	assert.True(t, updated.Draft.Value.Steps.Steps[0].OneOf.HTTPStep.HasSecret)

	steps := testhelper.LatestSteps(ctx, t, env.Unscoped, testhelper.Key(res.ID))
	call := storedHTTP(t, steps, 0)
	opened, err := httpcall.Open(env.Cipher, call.Call)
	require.NoError(t, err)
	assert.Equal(t, "https://hooks.slack.com/services/T0/SECRETPATH", opened.URL)
	assert.Equal(t, "Bearer hunter2", opened.Headers["Authorization"])
	assert.Equal(t, httpSecret, opened.Secret)

	entries := env.QueuedEvents(t, events.NameAuditEntry)
	require.NotEmpty(t, entries)
	for _, e := range entries {
		raw, err := json.Marshal(e)
		require.NoError(t, err)
		secrets := append([]string{"SECRETPATH", "hunter2", httpSecret}, sealedAtCreate...)
		secrets = append(secrets, call.URL, call.Secret, call.Headers[0].Value)
		for _, secret := range secrets {
			assert.NotContains(t, string(raw), secret)
		}
	}
}

// sealedValues returns the ciphertext of the first step's URL, secret and header values.
func sealedValues(t *testing.T, env *testhelper.TestEnv, id int64) []string {
	t.Helper()
	call := storedHTTP(t, testhelper.LatestSteps(t.Context(), t, env.Unscoped, id), 0)
	out := make([]string, 0, 2+len(call.Headers))
	out = append(out, call.URL, call.Secret)
	for _, h := range call.Headers {
		out = append(out, h.Value)
	}
	for _, v := range out {
		require.NotEmpty(t, v)
	}
	return out
}

func TestSiteHTTPStepDryRunRendersForAContactWithoutCalling(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteAutomationsCreateHTTPStepPreviewParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}
	contact := testhelper.EID[siteapi.EntityID](fixtures.ContactAliceID)

	ok, err := c.SiteAutomationsCreateHTTPStepPreview(ctx, &siteapi.DryRunHTTPStepInput{Body: `{"name":"{{ first_name }}"}`, ContactID: contact}, params)
	require.NoError(t, err)
	rendered := ok
	assert.JSONEq(t, `{"name":"Alice"}`, rendered.Body.Or(""))

	bad, err := c.SiteAutomationsCreateHTTPStepPreview(ctx, &siteapi.DryRunHTTPStepInput{Body: `{"n": {{ nope }}}`, ContactID: contact}, params)
	require.NoError(t, err)
	failed := bad
	assert.Equal(t, siteapi.AutomationHTTPErrorKindInvalidBody, failed.ErrorKind.Or(""))
	assert.False(t, failed.Body.Set)
}

func TestSiteHTTPStepRefusedAtSaveIsABadRequest(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	_, err := c.SiteAutomationsCreate(t.Context(), &siteapi.CreateAutomationInput{
		Name: "Bad", Trigger: testhelper.SiteTrigger("signup"),
		Steps: testhelper.SitePathEdit(siteapi.HTTPStepInput{
			Name: "notify",
			URL:  siteapi.NewOptString("https://hooks.example.com/x"),
			Body: `{"a": {{ nope }}}`,
		}),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

func TestSiteAutomationDeliveryTriggerRequiresSMS(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}
	for _, action := range []string{systemevent.MessageDelivered, systemevent.MessageUndelivered} {
		t.Run(action, func(t *testing.T) {
			filter := testhelper.ConditionInput[siteapi.EventFilterInput](t,
				`{"kind":"group","combinator":"and","entries":[{"kind":"property","key":"channel","test":{"kind":"text","operator":"eq","value":"sms"}}]}`)
			for _, channels := range [][]siteapi.ChannelStateChannel{nil, {siteapi.ChannelStateChannelEmail}, {siteapi.ChannelStateChannelEmail, siteapi.ChannelStateChannelSMS}} {
				trigger := testhelper.SiteTrigger(action, filter)
				trigger.OneOf.EventTriggerInput.Selection.OneOf.AutomationStartSystemSelectionInput.Channels = channels
				_, err := c.SiteAutomationsCreate(t.Context(), &siteapi.CreateAutomationInput{Name: siteapi.Name(action), Trigger: trigger}, params)
				testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			}

			trigger := testhelper.SiteTrigger(action)
			trigger.OneOf.EventTriggerInput.Selection.OneOf.AutomationStartSystemSelectionInput.Channels = []siteapi.ChannelStateChannel{siteapi.ChannelStateChannelSMS}
			_, err := c.SiteAutomationsCreate(t.Context(), &siteapi.CreateAutomationInput{Name: siteapi.Name(action), Trigger: trigger}, params)
			require.NoError(t, err)
		})
	}
}

func TestSiteAutomationRefusesInfrastructureEventsAsTrigger(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}

	for _, trigger := range []string{systemevent.EmailDelayed, systemevent.EmailDropped, systemevent.EmailBounced, systemevent.EmailComplained, systemevent.MessageSent, systemevent.TelegramUnbound} {
		_, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{Name: siteapi.Name("From " + trigger), Trigger: testhelper.SiteTrigger(trigger)}, params)
		testhelper.SiteRefusal(t, err, http.StatusBadRequest, trigger)
	}

	for _, trigger := range []string{systemevent.EmailOpened, systemevent.MessageClicked, systemevent.EmailUnsubscribed} {
		_, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{Name: siteapi.Name("From " + trigger), Trigger: testhelper.SiteTrigger(trigger)}, params)
		require.NoError(t, err, trigger)
	}

	_, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{Trigger: siteapi.NewOptAutomationTriggerInput(testhelper.SiteTrigger(systemevent.EmailBounced))},
		siteapi.SiteAutomationsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: idStr(fixtures.AutomationWinBackID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}
