package external_test

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/libs/whatsapp"
)

// The WhatsApp send step (ADR 0081).

// automationClient is a client that writes, publishes and reads Automations.
func automationClient(t *testing.T, env whatsAppEnv) *externalapi.Client {
	t.Helper()
	return env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite, apitokens.ScopeAutomationsPublish)
}

// templateReads are the Messaging accounts whose templates Meta was asked for, in order.
func (e whatsAppEnv) templateReads() []string {
	return lo.FilterMap(e.Meta.Requests(), func(r testhelper.MetaRequest, _ int) (string, bool) {
		account, found := strings.CutSuffix(r.Path, "/message_templates")
		return account[strings.LastIndex(account, "/")+1:], found
	})
}

// whatsAppStep is a step sending the content through the Channel's default number.
func whatsAppStep(content externalapi.WhatsAppContent) externalapi.WhatsAppStepInput {
	return externalapi.WhatsAppStepInput{Content: externalapi.NewOptNilWhatsAppContent(content)}
}

func emailStep(t *testing.T, subject string) externalapi.EmailStepInput {
	t.Helper()
	return externalapi.EmailStepInput{Subject: subject, Doc: testhelper.ExternalBlocks(t, testhelper.ParagraphBlocks(subject))}
}

// createAutomation drafts an Automation starting on trigger.
func createAutomation(ctx context.Context, t *testing.T, c *externalapi.Client, trigger externalapi.AutomationTriggerInput, steps ...any) *externalapi.AutomationResource {
	t.Helper()
	// test writes: the create is the write under test.
	made, err := c.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{
		Name: "Spring sale", PublicName: externalapi.NewOptName("Offers"), Trigger: trigger,
		Steps: testhelper.ExternalPathEdit(steps...),
	}, externalapi.AutomationsCreateParams{})
	require.NoError(t, err)
	return &made.Response
}

func publishAutomation(ctx context.Context, c *externalapi.Client, a *externalapi.AutomationResource) error {
	// test writes: the publish is the write under test.
	_, err := c.AutomationsPublish(ctx, externalapi.AutomationsPublishParams{AutomationID: a.ID, IfMatch: testhelper.ETag(int64(a.Revision))})
	return err
}

// startOnCart records the Event that enrolls the Contact of the recipient's number, and works the
// jobs it queues, the steps included.
func startOnCart(t *testing.T, env whatsAppEnv) {
	t.Helper()
	startOnCartOf(t, env, fixtures.ContactTexterEmail)
}

// startOnCartOf does it for the Contact of the address. A step that sends marketing email needs one whose
// address is verified and who has a number: ContactPaymentFailed.
func startOnCartOf(t *testing.T, env whatsAppEnv, email externalapi.EmailAddress) {
	t.Helper()
	// test writes: the Event enrolls the Contact, and each caller asserts what the steps did.
	err := testhelper.RecordEvents(t.Context(), env.ExternalScoped(t, apitokens.ScopeEventsWrite), &externalapi.RecordEventsInput{
		Events: []externalapi.EventInput{{Action: "cart_abandoned", Email: externalapi.NewOptNilEmailAddress(email)}},
	})
	require.NoError(t, err)
	runTriggered(t, env)
}

// runTriggered evaluates the triggers of the Events recorded and runs the steps of the Enrollments
// they make to the end.
func runTriggered(t *testing.T, env whatsAppEnv) {
	t.Helper()
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	env.RunQueuedSteps(t, unfencedSteps(env.TestEnv))
}

// messagesOf are the Automation's messages in the order they were made: Channel, state and, of a
// skipped one, its reason.
func messagesOf(t *testing.T, env whatsAppEnv, id externalapi.EntityID) []string {
	t.Helper()
	rows := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationID(testhelper.Key(id))).
		Order(ent.Asc(outboundmessage.FieldID)).AllX(t.Context())
	return lo.Map(rows, func(m *ent.OutboundMessage, _ int) string {
		return fmt.Sprintf("%s %s %s", m.Channel, m.DeliveryState, lo.FromPtr(m.SkippedReason))
	})
}

func TestAMixedSequenceSendsTheWhatsAppTemplateAndTheEmail(t *testing.T) {
	for mode, opts := range executionModes() {
		t.Run(mode, func(t *testing.T) {
			env := whatsAppConfirmedBy(t, fixtures.ContactPaymentFailedPhone, opts...)
			env.Meta.SetTemplates("2000000001", marketingTemplate("spring_sale"))
			c := automationClient(t, env)
			ctx := t.Context()
			a := createAutomation(ctx, t, c, testhelper.ExternalTrigger("cart_abandoned"), whatsAppStep(springSaleContent()), emailStep(t, "Still there?"))
			read := a.Draft.Value.Steps.Steps[0].OneOf.WhatsAppStep
			assert.Equal(t, "spring_sale", read.Content.Value.TemplateName)
			assert.True(t, read.IntegrationID.Null, "the Channel's default")
			err := publishAutomation(ctx, c, a)
			require.NoError(t, err)

			startOnCartOf(t, env, fixtures.ContactPaymentFailedEmail)

			messages := messagesOf(t, env, a.ID)
			assert.Equal(t, []string{"whatsapp sent ", "email sent "}, messages)
			recipients := env.marketingRecipients(t)
			assert.Equal(t, []string{fixtures.ContactPaymentFailedPhone}, recipients)
			report, err := c.AutomationsReport(ctx, externalapi.AutomationsReportParams{AutomationID: a.ID})
			require.NoError(t, err)
			reported := lo.Map(report.Channels, func(f externalapi.AutomationChannelFigures, _ int) externalapi.AutomationChannelFiguresSumType {
				return f.OneOf.Type
			})
			assert.Contains(t, reported, externalapi.AutomationWhatsAppFiguresAutomationChannelFiguresSum)
		})
	}
}

func TestAWhatsAppStepSkipsAContactWithNoConfirmedNumberAndGoesOn(t *testing.T) {
	env := connectWhatsApp(t)
	env.Meta.SetTemplates("2000000001", marketingTemplate("spring_sale"))
	c := automationClient(t, env)
	ctx := t.Context()
	a := createAutomation(ctx, t, c, testhelper.ExternalTrigger("cart_abandoned"), whatsAppStep(springSaleContent()), emailStep(t, "Still there?"))
	err := publishAutomation(ctx, c, a)
	require.NoError(t, err)

	startOnCartOf(t, env, fixtures.ContactPaymentFailedEmail)

	messages := messagesOf(t, env, a.ID)
	assert.Equal(t, []string{"whatsapp skipped no_confirmation", "email sent "}, messages)
	recipients := env.marketingRecipients(t)
	assert.Empty(t, recipients)
}

// A Publish reads a number's templates once, however many of its steps send through it.
func TestPublishReadsANumbersTemplatesOnce(t *testing.T) {
	env := confirmedWhatsApp(t)
	env.Meta.SetTemplates("2000000001", marketingTemplate("spring_sale"))
	c := automationClient(t, env)
	ctx := t.Context()
	a := createAutomation(ctx, t, c, testhelper.ExternalTrigger("cart_abandoned"), whatsAppStep(springSaleContent()), whatsAppStep(springSaleContent()))
	before := len(env.templateReads())

	err := publishAutomation(ctx, c, a)

	require.NoError(t, err)
	read := env.templateReads()[before:]
	assert.Equal(t, []string{"2000000001"}, read)
}

func TestPublishRefusesAWhatsAppStepWhoseTemplateCannotBeSent(t *testing.T) {
	env := confirmedWhatsApp(t)
	paused := marketingTemplate("paused_sale")
	paused.Status = whatsapp.StatusPaused
	env.Meta.SetTemplates("2000000001", marketingTemplate("spring_sale"), paused)
	c := automationClient(t, env)
	unapproved := springSaleContent()
	unapproved.TemplateName = "paused_sale"
	unmapped := springSaleContent()
	unmapped.Body = nil

	for name, refused := range map[string]struct {
		step externalapi.WhatsAppStepInput
		says string
	}{
		"not approved": {whatsAppStep(unapproved), "has not approved"},
		"unmapped":     {whatsAppStep(unmapped), "do not match the template"},
		"not chosen":   {externalapi.WhatsAppStepInput{}, "pick the template"},
	} {
		t.Run(name, func(t *testing.T) {
			ctx := t.Context()
			a := createAutomation(ctx, t, c, testhelper.ExternalTrigger("cart_abandoned"), refused.step)

			err := publishAutomation(ctx, c, a)

			problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, fmt.Sprintf("%+v", problem), refused.says)
			got, err := c.AutomationsGet(ctx, externalapi.AutomationsGetParams{AutomationID: a.ID})
			require.NoError(t, err)
			assert.Equal(t, externalapi.AutomationActivityStateInactive, got.Response.ActivityState)
		})
	}
}

func TestAWhatsAppReplyStartsAnAutomation(t *testing.T) {
	env := confirmedWhatsApp(t)
	c := automationClient(t, env)
	ctx := t.Context()
	a := createAutomation(ctx, t, c, testhelper.ExternalTrigger(systemevent.WhatsappReceived), externalapi.ApplyTagStepInput{Tag: "replied"})
	err := publishAutomation(ctx, c, a)
	require.NoError(t, err)

	code := env.deliver(t, textWebhook("wamid.reply", "Tell me more", inMinutes(1)))
	runTriggered(t, env)

	assert.Equal(t, http.StatusOK, code)
	run := env.Unscoped.AutomationRun.Query().Where(automationrun.AutomationID(testhelper.Key(a.ID))).OnlyX(ctx)
	assert.Equal(t, fixtures.ContactTexterID, int(run.ContactID))
	assert.Equal(t, runstate.ProgressStateCompleted, run.ProgressState)
}

// The events of WhatsApp are accepted as a Trigger with the Channel selected, as an exit and as a
// goal.
func TestAnAutomationTakesWhatsAppEventsAsTriggerExitAndGoal(t *testing.T) {
	env := confirmedWhatsApp(t)
	c := automationClient(t, env)
	ctx := t.Context()
	selection, err := convert.Document[externalapi.AutomationStartSelectionInput](eventmatcher.Matcher{
		Action: systemevent.MessageDelivered, Channels: []channels.Channel{channels.WhatsApp},
	}.Selection())
	require.NoError(t, err)
	trigger := externalapi.AutomationTriggerInput{OneOf: externalapi.NewEventTriggerInputAutomationTriggerInputSum(
		externalapi.EventTriggerInput{Kind: externalapi.EventTriggerInputKindEvent, Selection: selection})}

	// test writes: the create is the write under test.
	made, err := c.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{
		Name: "Delivered", Trigger: trigger,
		ExitEvents: []externalapi.AutomationExitMatcherInput{testhelper.ExternalExitMatcher(systemevent.WhatsappUnsubscribed)},
		GoalEvent:  externalapi.NewOptNilEventMatcherInput(testhelper.ExternalMatcher(systemevent.WhatsappConfirmed)),
		Steps:      testhelper.ExternalPathEdit(externalapi.ApplyTagStepInput{Tag: "reached"}),
	}, externalapi.AutomationsCreateParams{})
	require.NoError(t, err)

	err = publishAutomation(ctx, c, &made.Response)

	require.NoError(t, err)
}

// A step's {{ unsubscribe_url }} works as a Broadcast's, and the opt-out it records names the
// Automation.
func TestAWhatsAppStepsUnsubscribeLinkStopsItsAutomation(t *testing.T) {
	env := confirmedWhatsApp(t)
	env.Meta.SetTemplates("2000000001", marketingTemplate("spring_sale"))
	c := automationClient(t, env)
	ctx := t.Context()
	content := springSaleContent()
	content.Body[0].Value = "{{ unsubscribe_url }}"
	a := createAutomation(ctx, t, c, testhelper.ExternalTrigger("cart_abandoned"), whatsAppStep(content))
	err := publishAutomation(ctx, c, a)
	require.NoError(t, err)
	startOnCart(t, env)
	body := env.sentBody(t)
	found := regexp.MustCompile(`e/u/([A-Za-z0-9._~-]+)`).FindStringSubmatch(body)
	require.NotEmpty(t, found, body)

	// test writes: leaving on the Preference page is the operation under test.
	_, err = env.SiteAnonymous(t).SitePublicPreferencesCreateOptOut(ctx, &siteapi.SitePreferenceOptOutInput{},
		siteapi.SitePublicPreferencesCreateOptOutParams{Token: found[1]})

	require.NoError(t, err)
	env.QueuedOne(t, systemevent.WhatsappUnsubscribed, map[string]any{
		"phone": whatsAppRecipient, "via": "link", "scope": fmt.Sprintf("automation:%d", testhelper.Key(a.ID)), "automationId": testhelper.Key(a.ID),
	})
}
