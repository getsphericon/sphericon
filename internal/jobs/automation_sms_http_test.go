package jobs_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"uuid"

	"github.com/samber/lo"
	standardwebhooks "github.com/standard-webhooks/standard-webhooks/libraries/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func connectAutomationTranslator(t *testing.T, env *testhelper.TestEnv, endpoint string, makeDefault, receivesReplies bool) *siteapi.SiteIntegrationResource {
	t.Helper()
	cfg := siteapi.SiteCreateSmsHttpConfigInput{
		Kind: siteapi.SiteCreateSmsHttpConfigInputKindSmsHttp, Endpoint: endpoint,
		AccountId: "test-account", Secret: siteapi.NewSecret("test-secret"), From: "Sphericon",
	}
	inbound := siteapi.SiteCreateGenericInboundInput{
		Adapter:         siteapi.SiteCreateGenericInboundInputAdapterGeneric,
		Secret:          siteapi.NewSecret(testhelper.SigningSecret("automation-sms-http")),
		Reports:         []siteapi.GenericReport{siteapi.GenericReportDelivery},
		ReceivesReplies: siteapi.NewOptBool(receivesReplies),
	}
	// test writes: the SMS over HTTP Integration is the route the Automation will use.
	row, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Config: siteapi.SiteCreateIntegrationConfigInput{
			OneOf: siteapi.NewSiteCreateSmsHttpConfigInputSiteCreateIntegrationConfigInputSum(cfg),
		},
		Inbound: siteapi.NewOptNilSiteCreateInboundInput(siteapi.SiteCreateInboundInput{
			OneOf: siteapi.NewSiteCreateGenericInboundInputSiteCreateInboundInputSum(inbound),
		}),
		IsDefault: siteapi.NewOptBool(makeDefault),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	return row
}

func TestPublishNamesEverySMSStepMissingItsUnsubscribeTag(t *testing.T) {
	env := testhelper.Setup(t)
	route := connectAutomationTranslator(t, env, "https://sms.example.com/send", true, false)
	actor := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite, apitokens.ScopeAutomationsPublish)
	// test writes: the author can save unfinished text, including a literal lookalike tag, and get a refusal for every affected Step when publishing.
	draft, err := actor.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
		PublicName: externalapi.NewOptName("Account text messages"),
		Name:       "Cart reminder", Trigger: testhelper.ExternalTrigger("translator_cart_reminder"),
		Steps: testhelper.ExternalPathEdit(
			externalapi.SmsStepInput{Text: "Your cart is waiting"},
			externalapi.SmsStepInput{Text: "{% raw %}{{ unsubscribe_url }}{% endraw %}"},
			externalapi.SmsStepInput{Text: "Stop: {{ unsubscribe_url }}"},
			externalapi.SmsStepInput{Text: " ", IntegrationId: externalapi.NewOptNilEntityId(externalapi.EntityId(route.ID))},
		),
	}, externalapi.AutomationsCreateParams{})
	require.NoError(t, err)

	// test writes: Publish refuses the draft and identifies each SMS step missing its unsubscribe tag.
	_, err = actor.AutomationsPublish(t.Context(), externalapi.AutomationsPublishParams{ID: draft.Response.ID, IfMatch: draft.ETag})
	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	fields := testhelper.FieldDetails(refused.Errors)
	assert.ElementsMatch(t, []string{"/steps/steps/0/text", "/steps/steps/1/text", "/steps/steps/3/text"}, lo.Keys(fields))
	for _, i := range []int{0, 1, 3} {
		step := draft.Response.Draft.Value.Steps.Steps[i].OneOf.SmsStep
		assert.Contains(t, refused.Detail.Value, uuid.UUID(step.ID).String())
	}
	for _, pointer := range []string{"/steps/steps/0/text", "/steps/steps/1/text", "/steps/steps/3/text"} {
		require.NotEmpty(t, fields[pointer])
		assert.Contains(t, fields[pointer][0], "{{ unsubscribe_url }}")
	}
}

const translatorAutomationTrigger = "translator_automation_entry"

func publishTranslatorAutomation(t *testing.T, actor *externalapi.Client, step externalapi.SmsStepInput) externalapi.EntityId {
	t.Helper()
	// test writes: the author creates and publishes the SMS Step the worker will execute.
	draft, err := actor.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
		PublicName: externalapi.NewOptName("Account text messages"),
		Name:       "Cart reminder", Trigger: testhelper.ExternalTrigger(translatorAutomationTrigger),
		Steps: testhelper.ExternalPathEdit(step),
	}, externalapi.AutomationsCreateParams{})
	require.NoError(t, err)
	// test writes: Publish activates the SMS step that the worker sends.
	_, err = actor.AutomationsPublish(t.Context(), externalapi.AutomationsPublishParams{ID: draft.Response.ID, IfMatch: draft.ETag})
	require.NoError(t, err)
	return draft.Response.ID
}

func enrollTranslatorAutomation(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	shop := env.ExternalScoped(t, apitokens.ScopeEventsWrite)
	// test writes: a recorded Event enrolls the confirmed Contact on the published version.
	require.NoError(t, testhelper.RecordEvents(t.Context(), shop, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{{
		SubjectId: "translator-subscriber",
		Phone:     externalapi.NewOptNilString(fixtures.ContactTexterConfirmedPhone),
		Action:    translatorAutomationTrigger,
	}}}))
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
}

func TestAutomationObservesSendAndDeliveryOutcomesThroughSMSOverHTTP(t *testing.T) {
	for _, tc := range []struct {
		name            string
		useDefault      bool
		receivesReplies bool
		refused         bool
	}{
		{name: "explicit"},
		{name: "default", useDefault: true},
		{name: "can receive replies", receivesReplies: true},
		{name: "provider refuses one message", refused: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			type textRequest struct {
				Destination string `json:"destination"`
				Text        string `json:"text"`
				ReportURL   string `json:"reportUrl"`
			}
			requests := make(chan textRequest, 1)
			answer := lo.Ternary(tc.refused,
				`{"status":"refused","reason":"destination","code":"INVALID_NUMBER","explanation":"invalid number"}`,
				`{"status":"accepted","providerMessageId":"translator-cart-123"}`,
			)
			translator := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				var received textRequest
				if err := json.NewDecoder(req.Body).Decode(&received); err != nil {
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				select {
				case requests <- received:
					_, err := io.WriteString(w, answer)
					assert.NoError(t, err)
				default:
					w.WriteHeader(http.StatusTooManyRequests)
				}
			}))
			t.Cleanup(translator.Close)

			// The worker fences the Enrollment while the send uses another database connection.
			env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithSMSHTTPClient(translator.Client()))
			env.AcmeTwilio(t)
			route := connectAutomationTranslator(t, env, translator.URL, tc.useDefault, tc.receivesReplies)
			actor := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite, apitokens.ScopeAutomationsPublish)
			step := externalapi.SmsStepInput{
				Text:          lo.Ternary(tc.receivesReplies, "Hi {{ first_name }}, reply STOP to unsubscribe", "Hi {{ first_name }}, stop: {{ unsubscribe_url }}"),
				IntegrationId: lo.Ternary(tc.useDefault, externalapi.OptNilEntityId{}, externalapi.NewOptNilEntityId(externalapi.EntityId(route.ID))),
			}
			id := publishTranslatorAutomation(t, actor, step)
			enrollTranslatorAutomation(t, env)
			env.PerformEnqueuedJobs(t, automations.RunStepArgs{})

			require.NotEmpty(t, requests)
			received := <-requests
			assert.Empty(t, requests)
			assert.Equal(t, fixtures.ContactTexterConfirmedPhone, received.Destination)
			assert.Equal(t, route.HookUrl, received.ReportURL)
			// test writes: delivery and unsubscribe callbacks verify the accepted SMS.
			assertAutomationTranslatorOutcome(t, env, actor, id, received.Destination, received.ReportURL, received.Text, tc.refused, tc.receivesReplies)
		})
	}
}

func assertAutomationTranslatorOutcome(t *testing.T, env *testhelper.TestEnv, actor *externalapi.Client, id externalapi.EntityId, destination, reportURL, rendered string, refused, receivesReplies bool) {
	t.Helper()
	if refused {
		figures, err := actor.AutomationsReport(t.Context(), externalapi.AutomationsReportParams{ID: id})
		require.NoError(t, err)
		assert.EqualValues(t, 1, figures.Results.Current.Completed, "a refusal of one message lets the Enrollment advance")
		sent := env.QueuedMatching(t, systemevent.SmsSent, map[string]any{"automationId": testhelper.Key(id)})
		assert.Empty(t, sent)
		return
	}
	env.QueuedOne(t, systemevent.SmsSent, map[string]any{"automationId": testhelper.Key(id), "destination": destination})

	// test writes: the translator posts a signed final notice for the provider id it returned.
	report := postAutomationTranslatorDelivery(t, env, reportURL)
	require.Equal(t, http.StatusOK, report.Code, report.Body.String())
	env.QueuedOne(t, systemevent.SmsDelivered, map[string]any{"automationId": testhelper.Key(id), "destination": destination})
	figures, err := actor.AutomationsReport(t.Context(), externalapi.AutomationsReportParams{ID: id})
	require.NoError(t, err)
	require.NotEmpty(t, figures.Steps)
	assert.EqualValues(t, 1, figures.Steps[0].Sent)
	stepFigures := figures.Steps[0].Figures.OneOf
	require.True(t, stepFigures.IsAutomationSmsFigures())
	assert.EqualValues(t, 1, stepFigures.AutomationSmsFigures.Delivered)

	if receivesReplies {
		assert.Equal(t, "Hi Tessa, reply STOP to unsubscribe", rendered)
		return
	}
	text, link, found := strings.Cut(rendered, ", stop: ")
	require.True(t, found)
	assert.Equal(t, "Hi Tessa", text)
	unsubscribe, err := url.Parse(link)
	require.NoError(t, err)
	require.Contains(t, unsubscribe.Path, "/e/u/")
	// test writes: following the rendered unsubscribe link stops SMS for this number.
	_, err = env.SiteAnonymous(t).SitePublicPreferencesOptOut(t.Context(), &siteapi.SitePreferenceOptOutInput{}, siteapi.SitePublicPreferencesOptOutParams{Token: path.Base(unsubscribe.Path)})
	require.NoError(t, err)
	env.QueuedOne(t, systemevent.SmsUnsubscribed, map[string]any{"contactId": fixtures.ContactTexterConfirmedID})
}

func postAutomationTranslatorDelivery(t *testing.T, env *testhelper.TestEnv, hook string) *httptest.ResponseRecorder {
	t.Helper()
	const body = `{"id":"translator-delivery","channel":"sms","kind":"delivery","message_id":"translator-cart-123"}`
	const eventID = "translator-delivery"
	at := time.Now()
	wh, err := standardwebhooks.NewWebhook(testhelper.SigningSecret("automation-sms-http"))
	require.NoError(t, err)
	signature, err := wh.Sign(eventID, at, []byte(body))
	require.NoError(t, err)
	hookURL, err := url.Parse(hook)
	require.NoError(t, err)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, hookURL.Path, strings.NewReader(body))
	req.Header.Set("Webhook-Id", eventID)
	req.Header.Set("Webhook-Timestamp", strconv.FormatInt(at.Unix(), 10))
	req.Header.Set("Webhook-Signature", signature)
	return env.Serve(req)
}

func TestAutomationRechecksUnsubscribePolicyBeforeHandover(t *testing.T) {
	for _, tc := range []struct {
		name            string
		receivesReplies bool
	}{
		{name: "the default changes"},
		{name: "the selected route loses replies", receivesReplies: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			translator := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				calls.Add(1)
				_, err := io.WriteString(w, `{"status":"accepted","providerMessageId":"translator-cart-123"}`)
				assert.NoError(t, err)
			}))
			t.Cleanup(translator.Close)

			// The worker fences the Enrollment while the send uses another database connection.
			env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithSMSHTTPClient(translator.Client()))
			actor := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite, apitokens.ScopeAutomationsPublish)
			// test writes: this publishes and enrolls the SMS step before changing its route.
			id := enrollBeforeTranslatorRouteChanges(t, env, actor, translator.URL, tc.receivesReplies)
			// The worker records the Enrollment failure and returns the refusal to River.
			env.TryPerformEnqueuedJobs(t, automations.RunStepArgs{})

			require.Zero(t, calls.Load())
			assert.Empty(t, env.Twilio.Messages())
			figures, err := actor.AutomationsReport(t.Context(), externalapi.AutomationsReportParams{ID: id})
			require.NoError(t, err)
			assert.EqualValues(t, 1, figures.Results.Current.Failed)
			sent := env.QueuedMatching(t, systemevent.SmsSent, map[string]any{"automationId": testhelper.Key(id)})
			assert.Empty(t, sent)
		})
	}
}

func enrollBeforeTranslatorRouteChanges(t *testing.T, env *testhelper.TestEnv, actor *externalapi.Client, endpoint string, receivesReplies bool) externalapi.EntityId {
	t.Helper()
	step := externalapi.SmsStepInput{Text: "Your cart is waiting"}
	var route *siteapi.SiteIntegrationResource
	if receivesReplies {
		route = connectAutomationTranslator(t, env, endpoint, false, true)
		step.IntegrationId = externalapi.NewOptNilEntityId(externalapi.EntityId(route.ID))
	} else {
		twilio := env.AcmeTwilio(t)
		// test writes: make Twilio the default at Publish before the one-way Integration replaces it.
		_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{
			IsDefault: siteapi.NewOptBool(true),
		}, siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: twilio.Integration.ID})
		require.NoError(t, err)
	}
	id := publishTranslatorAutomation(t, actor, step)
	enrollTranslatorAutomation(t, env)

	if route == nil {
		connectAutomationTranslator(t, env, endpoint, true, false)
	} else {
		// test writes: replies stop reaching the Integration after the author publishes the linkless Step.
		_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{
			Inbound: siteapi.OptNilSiteInboundInput{Set: true, Null: true},
		}, siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: route.ID})
		require.NoError(t, err)
	}
	return id
}
