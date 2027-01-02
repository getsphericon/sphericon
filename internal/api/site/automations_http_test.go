package site_test

import (
	"net/http"
	"testing"
	"uuid"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automation"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/httpspec"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// httpSecret is the signing secret the HTTP steps and http Actions of these tests are saved with.
var httpSecret = testhelper.SigningSecret("http")

// The HTTP call of the fixture Notify Slack Automation, as its secrets read when opened.
const (
	notifySlackURL    = "https://hooks.slack.com/services/T000/B000/XXXX"
	notifySlackHeader = "Bearer slack-demo-token"
	notifySlackSecret = "whsec_MfKQ9r8GKYqrTwjUPD8ILPZIo2LaLaSw"
)

// auditedAutomation is what the audit log recorded of the request, as JSON.
func auditedAutomation(t *testing.T, env *testhelper.TestEnv) string {
	t.Helper()
	return testhelper.Document(t, env.QueuedEvents(t, events.NameAuditEntry))
}

// sealedCall is the ciphertexts a stored HTTP step holds: its URL, its secret and its header values.
func sealedCall(call automationstep.HTTP) []string {
	values := lo.Map(call.Headers, func(h httpspec.Header, _ int) string { return h.Value })
	return append(values, call.URL, call.Secret)
}

// An HTTP step's URL, header values and signing secret are stored sealed and read blank (ADR 0206).
func TestSiteAutomationsCreateMasksAnHTTPStep(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	faker := gofakeit.New(1)
	call := fakeAutomationHTTPStep(faker)
	call.URL = siteapi.NewOptString(" https://hooks.slack.com/services/T0/SECRETPATH ")
	call.Headers = []siteapi.AutomationHTTPHeaderInput{{Name: " Authorization ", Value: siteapi.NewOptString("Bearer hunter2")}}
	call.Secret = siteapi.NewOptString(httpSecret)
	form := fakeNewAutomationForm(faker)
	form.Steps = testhelper.SitePathEdit(call)

	created, err := john.SiteAutomationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	step := created.Draft.Value.Steps.Steps[0].OneOf.HTTPStep
	assert.Equal(t, call.Body, step.Body)
	assert.Empty(t, step.URL)
	assert.Equal(t, []siteapi.AutomationHTTPHeader{{Name: "Authorization", Value: ""}}, step.Headers)
	assert.Empty(t, step.Secret)
	assert.True(t, step.HasSecret)
	steps := testhelper.LatestSteps(t.Context(), t, env.Unscoped, testhelper.Key(created.ID))
	opened, err := httpcall.Open(env.Cipher, storedHTTP(t, steps, 0).Call)
	require.NoError(t, err)
	assert.Equal(t, "https://hooks.slack.com/services/T0/SECRETPATH", opened.URL)
	assert.Equal(t, "Bearer hunter2", opened.Headers["Authorization"])
	assert.Equal(t, httpSecret, opened.Secret)
}

// Neither a secret of an HTTP step nor its ciphertext reaches the audit log.
func TestSiteAutomationsCreateKeepsAnHTTPStepsSecretsOutOfTheAuditLog(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	faker := gofakeit.New(1)
	call := fakeAutomationHTTPStep(faker)
	call.URL = siteapi.NewOptString("https://hooks.slack.com/services/T0/SECRETPATH")
	call.Headers = []siteapi.AutomationHTTPHeaderInput{{Name: "Authorization", Value: siteapi.NewOptString("Bearer hunter2")}}
	call.Secret = siteapi.NewOptString(httpSecret)
	form := fakeNewAutomationForm(faker)
	form.Steps = testhelper.SitePathEdit(call)

	created, err := john.SiteAutomationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	audited := auditedAutomation(t, env)
	assert.Contains(t, audited, "automation.create")
	steps := testhelper.LatestSteps(t.Context(), t, env.Unscoped, testhelper.Key(created.ID))
	for _, secret := range append(sealedCall(storedHTTP(t, steps, 0)), "SECRETPATH", "hunter2", httpSecret) {
		assert.NotContains(t, audited, secret)
	}
}

// An HTTP step sent back as it was read, its secrets blank and its body edited, keeps them (ADR 0206),
// and the edit's audit entry holds none.
func TestSiteAutomationsUpdateKeepsTheSecretsOfAnHTTPStep(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationNotifySlackID)}
	form := fakeAutomationForm(gofakeit.New(1))
	edited := siteapi.HTTPStepInput{
		ID:      siteapi.NewOptStepID(siteapi.StepID(uuid.MustParse("01900000-0000-0000-0000-000000000001"))),
		Name:    "notify",
		Body:    `{"text":"edited"}`,
		URL:     siteapi.NewOptString(""),
		Headers: []siteapi.AutomationHTTPHeaderInput{{Name: "Authorization", Value: siteapi.NewOptString("")}},
		Secret:  siteapi.NewOptString(""),
	}
	form.Steps = testhelper.SitePathEdit(edited)

	updated, err := john.SiteAutomationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	step := updated.Draft.Value.Steps.Steps[0].OneOf.HTTPStep
	assert.Equal(t, edited.Body, step.Body)
	assert.True(t, step.HasSecret)
	steps := testhelper.LatestSteps(t.Context(), t, env.Unscoped, fixtures.AutomationNotifySlackID)
	call := storedHTTP(t, steps, 0)
	opened, err := httpcall.Open(env.Cipher, call.Call)
	require.NoError(t, err)
	assert.Equal(t, notifySlackURL, opened.URL)
	assert.Equal(t, notifySlackHeader, opened.Headers["Authorization"])
	assert.Equal(t, notifySlackSecret, opened.Secret)
	audited := auditedAutomation(t, env)
	assert.Contains(t, audited, "automation.update")
	for _, secret := range append(sealedCall(call), notifySlackURL, notifySlackHeader, notifySlackSecret) {
		assert.NotContains(t, audited, secret)
	}
}

// The dry run of an HTTP step renders its body for a Contact and calls nobody.
func TestSiteHTTPStepPreviewRendersForAContact(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsCreateHTTPStepPreviewParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.DryRunHTTPStepInput{Body: `{"name":"{{ first_name }}"}`, ContactID: eid(fixtures.ContactAliceID)}

	preview, err := john.SiteAutomationsCreateHTTPStepPreview(t.Context(), form, params)

	require.NoError(t, err)
	assert.JSONEq(t, `{"name":"Alice"}`, preview.Body.Value)
	assert.False(t, preview.ErrorKind.Set)
}

// A body that is no JSON once rendered is what the dry run answers, not a refusal.
func TestSiteHTTPStepPreviewNamesAnInvalidBody(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsCreateHTTPStepPreviewParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.DryRunHTTPStepInput{Body: `{"n": {{ nope }}}`, ContactID: eid(fixtures.ContactAliceID)}

	preview, err := john.SiteAutomationsCreateHTTPStepPreview(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.AutomationHTTPErrorKindInvalidBody, preview.ErrorKind.Value)
	assert.False(t, preview.Body.Set)
}

// deliveryTrigger is a Trigger on a delivery event of the Channels.
func deliveryTrigger(action string, channels ...siteapi.ChannelStateChannel) siteapi.AutomationTriggerInput {
	trigger := testhelper.SiteTrigger(action)
	trigger.OneOf.EventTriggerInput.Selection.OneOf.AutomationStartSystemSelectionInput.Channels = channels
	return trigger
}

// Only SMS tells of a delivery an Automation may start on.
func TestSiteAutomationsCreateWithADeliveryTriggerOfSMS(t *testing.T) {
	for _, action := range []string{systemevent.MessageDelivered, systemevent.MessageUndelivered} {
		t.Run(action, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewAutomationForm(gofakeit.New(1))
			form.Trigger = deliveryTrigger(action, siteapi.ChannelStateChannelSMS)

			created, err := john.SiteAutomationsCreate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, []siteapi.ChannelStateChannel{siteapi.ChannelStateChannelSMS},
				created.Draft.Value.Trigger.OneOf.EventTrigger.Selection.OneOf.AutomationStartSystemSelection.Channels)
		})
	}
}

// A filter on the Channel does not stand for choosing SMS alone.
func TestSiteAutomationsCreateRefusesADeliveryTriggerOfOtherChannels(t *testing.T) {
	filter := testhelper.ConditionInput[siteapi.EventFilterInput](t,
		`{"kind":"group","combinator":"and","entries":[{"kind":"property","key":"channel","test":{"kind":"text","operator":"eq","value":"sms"}}]}`)
	for _, action := range []string{systemevent.MessageDelivered, systemevent.MessageUndelivered} {
		for name, trigger := range map[string]siteapi.AutomationTriggerInput{
			"no Channel chosen": deliveryTrigger(action),
			"email":             deliveryTrigger(action, siteapi.ChannelStateChannelEmail),
			"email beside SMS":  deliveryTrigger(action, siteapi.ChannelStateChannelEmail, siteapi.ChannelStateChannelSMS),
		} {
			t.Run(action+" "+name, func(t *testing.T) {
				env := testhelper.Setup(t)
				john := env.SiteActor(t, fixtures.OwnerJohnEmail)
				params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
				trigger.OneOf.EventTriggerInput.Filter = siteapi.NewOptEventFilterInput(filter)
				form := fakeNewAutomationForm(gofakeit.New(1))
				form.Trigger = trigger

				_, err := john.SiteAutomationsCreate(t.Context(), form, params)

				testhelper.SiteRefusal(t, err, http.StatusBadRequest)
				stored := env.Unscoped.Automation.Query().Where(automation.Name(string(form.Name))).IDsX(t.Context())
				assert.Empty(t, stored)
			})
		}
	}
}

// An Automation starts on what a person did, never on what the infrastructure reports of a send, nor
// on an Erasure, which is history only.
func TestSiteAutomationsCreateRefusesAnInfrastructureEventAsTrigger(t *testing.T) {
	erasure := testhelper.SiteTrigger("unused")
	erasure.OneOf.EventTriggerInput.Selection.OneOf.CustomerEventSelectionInput.Action = systemevent.ContactErased
	for name, trigger := range map[string]siteapi.AutomationTriggerInput{
		"a delayed email":     testhelper.SiteTrigger(systemevent.EmailDelayed),
		"a dropped email":     testhelper.SiteTrigger(systemevent.EmailDropped),
		"a bounce":            testhelper.SiteTrigger(systemevent.EmailBounced),
		"a complaint":         testhelper.SiteTrigger(systemevent.EmailComplained),
		"a sent message":      testhelper.SiteTrigger(systemevent.MessageSent),
		"a lost Telegram bot": testhelper.SiteTrigger(systemevent.TelegramUnbound),
		"an Erasure":          erasure,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewAutomationForm(gofakeit.New(1))
			form.Name = "Refused"
			form.Trigger = trigger

			_, err := john.SiteAutomationsCreate(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			stored := env.Unscoped.Automation.Query().Where(automation.Name("Refused")).IDsX(t.Context())
			assert.Empty(t, stored)
		})
	}
}

func TestSiteAutomationsCreateWithAnEngagementTrigger(t *testing.T) {
	for _, action := range []string{systemevent.EmailOpened, systemevent.MessageClicked, systemevent.EmailUnsubscribed} {
		t.Run(action, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewAutomationForm(gofakeit.New(1))
			form.Trigger = testhelper.SiteTrigger(action)

			created, err := john.SiteAutomationsCreate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, action, string(created.Draft.Value.Trigger.OneOf.EventTrigger.Selection.OneOf.AutomationStartSystemSelection.Action))
		})
	}
}

func TestSiteAutomationsUpdateRefusesAnInfrastructureEventAsTrigger(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationWinBackID)}
	form := fakeAutomationForm(gofakeit.New(1))
	form.Trigger = siteapi.NewOptAutomationTriggerInput(testhelper.SiteTrigger(systemevent.EmailBounced))

	_, err := john.SiteAutomationsUpdate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	kept := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationWinBackID)
	assert.Equal(t, fixtures.AutomationWinBackName, kept.Name)
	assert.Equal(t, "Learning reminders", lo.FromPtr(kept.PublicName))
	draft := env.Unscoped.AutomationVersion.GetX(t.Context(), fixtures.AutomationWinBackVersionID)
	assert.Equal(t, "subscription_cancelled", draft.TriggerAction)
	assert.Equal(t, automationstep.ID(winBackPathID), draft.Steps.ID)
}
