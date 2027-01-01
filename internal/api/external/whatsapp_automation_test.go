package external_test

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationversion"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/libs/whatsapp"
)

// The WhatsApp send step (ADR 0081).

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

// chatAutomationID is a fixture Automation's id as the API writes it.
func chatAutomationID(id int64) externalapi.EntityID { return testhelper.EID[externalapi.EntityID](id) }

// startOn records the Event that enrolls the Contact of the address, and works the jobs it queues,
// the steps included.
func startOn(t *testing.T, env whatsAppEnv, action string, email externalapi.EmailAddress) {
	t.Helper()
	// test writes: the Event enrolls the Contact, and each caller asserts what the steps did.
	err := testhelper.RecordEvents(t.Context(), env.c, &externalapi.RecordEventsInput{
		Events: []externalapi.EventInput{{Action: action, Email: externalapi.NewOptNilEmailAddress(email)}},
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

func TestAWhatsAppStepIsDraftedWithTheChannelsDefaultNumber(t *testing.T) {
	env := chatline(t)

	// test writes: the create is the write under test.
	made, err := env.c.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
		Name: "Spring sale", PublicName: externalapi.NewOptName("Offers"), Trigger: testhelper.ExternalTrigger("cart_abandoned"),
		Steps: testhelper.ExternalPathEdit(whatsAppStep(springSaleContent()), emailStep(t, "Still there?")),
	}, externalapi.AutomationsCreateParams{})

	require.NoError(t, err)
	step := made.Response.Draft.Value.Steps.Steps[0].OneOf.WhatsAppStep
	assert.Equal(t, "spring_sale", step.Content.Value.TemplateName)
	assert.True(t, step.IntegrationID.Null, "the Channel's default")
}

func TestAMixedSequenceSendsTheWhatsAppTemplateAndTheEmail(t *testing.T) {
	for mode, opts := range executionModes() {
		t.Run(mode, func(t *testing.T) {
			env := chatline(t, opts...)
			env.Meta.SetTemplates("2000000001", marketingTemplate("spring_sale"))

			startOn(t, env, "cart_mixed", fixtures.ContactChatlineDanaEmail)

			messages := messagesOf(t, env, chatAutomationID(fixtures.AutomationChatlineMixedID))
			recipients := env.marketingRecipients(t)
			assert.Equal(t, []string{"whatsapp sent ", "email sent "}, messages)
			assert.Equal(t, []string{fixtures.ContactChatlineDanaPhone}, recipients)
		})
	}
}

func TestAWhatsAppStepSkipsAContactWithNoConfirmedNumberAndGoesOn(t *testing.T) {
	env := chatline(t)
	env.Meta.SetTemplates("2000000001", marketingTemplate("spring_sale"))

	startOn(t, env, "cart_mixed", fixtures.ContactChatlineUnconfirmedEmail)

	messages := messagesOf(t, env, chatAutomationID(fixtures.AutomationChatlineMixedID))
	recipients := env.marketingRecipients(t)
	assert.Equal(t, []string{"whatsapp skipped no_confirmation", "email sent "}, messages)
	assert.Empty(t, recipients)
}

// A Publish reads a number's templates once, however many of its steps send through it.
func TestPublishReadsANumbersTemplatesOnce(t *testing.T) {
	env := chatline(t)
	env.Meta.SetTemplates("2000000001", marketingTemplate("spring_sale"))

	// test writes: the publish is the write under test.
	_, err := env.c.AutomationsPublish(t.Context(), externalapi.AutomationsPublishParams{
		AutomationID: chatAutomationID(fixtures.AutomationChatlineTwoStepsDraftID), IfMatch: testhelper.ETag(1),
	})

	require.NoError(t, err)
	read := env.templateReads()
	assert.Equal(t, []string{"2000000001"}, read)
}

func TestPublishRefusesAWhatsAppStepWhoseTemplateCannotBeSent(t *testing.T) {
	for name, tc := range map[string]struct {
		automation int64
		says       string
	}{
		"not approved": {fixtures.AutomationChatlinePausedDraftID, "has not approved"},
		"unmapped":     {fixtures.AutomationChatlineUnmappedDraftID, "do not match the template"},
		"not chosen":   {fixtures.AutomationChatlineUnchosenDraftID, "pick the template"},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t)
			paused := marketingTemplate("paused_sale")
			paused.Status = whatsapp.StatusPaused
			env.Meta.SetTemplates("2000000001", marketingTemplate("spring_sale"), paused)

			// test writes: the publish is the write under test: it is refused.
			_, err := env.c.AutomationsPublish(t.Context(), externalapi.AutomationsPublishParams{
				AutomationID: chatAutomationID(tc.automation), IfMatch: testhelper.ETag(1),
			})

			problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, fmt.Sprintf("%+v", problem), tc.says)
			kept := env.Unscoped.Automation.GetX(t.Context(), tc.automation)
			states := lo.Map(env.Unscoped.AutomationVersion.Query().Where(automationversion.AutomationID(tc.automation)).AllX(t.Context()),
				func(v *ent.AutomationVersion, _ int) string { return fmt.Sprint(v.PublicationState) })
			assert.Equal(t, "inactive 1", fmt.Sprintf("%s %d", kept.ActivityState, kept.Revision))
			assert.Equal(t, []string{"draft"}, states)
		})
	}
}

func TestAWhatsAppReplyStartsAnAutomation(t *testing.T) {
	env := chatline(t)

	code := env.post(t, textWebhook("wamid.reply", "Tell me more", inMinutes(1)))
	runTriggered(t, env)

	assert.Equal(t, http.StatusOK, code)
	run := env.Unscoped.AutomationRun.Query().Where(automationrun.AutomationID(fixtures.AutomationChatlineRepliedID)).OnlyX(t.Context())
	assert.Equal(t, fixtures.ContactChatlineTessID, int(run.ContactID))
	assert.Equal(t, runstate.ProgressStateCompleted, run.ProgressState)
}

// The events of WhatsApp are accepted as a Trigger with the Channel selected, as an exit and as a
// goal.
func TestAnAutomationTakesWhatsAppEventsAsTriggerExitAndGoal(t *testing.T) {
	env := chatline(t)
	selection, err := convert.Document[externalapi.AutomationStartSelectionInput](eventmatcher.Matcher{
		Action: systemevent.MessageDelivered, Channels: []channels.Channel{channels.WhatsApp},
	}.Selection())
	require.NoError(t, err)
	trigger := externalapi.AutomationTriggerInput{OneOf: externalapi.NewEventTriggerInputAutomationTriggerInputSum(
		externalapi.EventTriggerInput{Kind: externalapi.EventTriggerInputKindEvent, Selection: selection})}

	// test writes: the create is the write under test.
	made, err := env.c.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
		Name: "Delivered", Trigger: trigger,
		ExitEvents: []externalapi.AutomationExitMatcherInput{testhelper.ExternalExitMatcher(systemevent.WhatsappUnsubscribed)},
		GoalEvent:  externalapi.NewOptNilEventMatcherInput(testhelper.ExternalMatcher(systemevent.WhatsappConfirmed)),
		Steps:      testhelper.ExternalPathEdit(externalapi.ApplyTagStepInput{Tag: "reached"}),
	}, externalapi.AutomationsCreateParams{})

	require.NoError(t, err)
	taken := env.versionTakes(t, made.Response.ID)
	assert.Equal(t, []string{"message.delivered [whatsapp] exits [whatsapp.unsubscribed] goal whatsapp.confirmed"}, taken)
}

func TestADraftTakingWhatsAppEventsPublishes(t *testing.T) {
	env := chatline(t)

	// test writes: the publish is the write under test.
	_, err := env.c.AutomationsPublish(t.Context(), externalapi.AutomationsPublishParams{
		AutomationID: chatAutomationID(fixtures.AutomationChatlineDeliveredDraftID), IfMatch: testhelper.ETag(1),
	})

	require.NoError(t, err)
	taken := env.versionTakes(t, chatAutomationID(fixtures.AutomationChatlineDeliveredDraftID))
	assert.Equal(t, []string{"message.delivered [whatsapp] exits [whatsapp.unsubscribed] goal whatsapp.confirmed"}, taken)
}

// versionTakes are the trigger, exit and goal of each stored version of the Automation.
func (e whatsAppEnv) versionTakes(t *testing.T, id externalapi.EntityID) []string {
	t.Helper()
	automationID, err := strconv.ParseInt(string(id), 10, 64)
	require.NoError(t, err)
	rows := e.Unscoped.AutomationVersion.Query().Where(automationversion.AutomationID(automationID)).AllX(t.Context())
	return lo.Map(rows, func(v *ent.AutomationVersion, _ int) string {
		exits := lo.Map(v.Exits, func(m eventmatcher.Matcher, _ int) string { return m.Action })
		return fmt.Sprintf("%s %v exits %v goal %s", v.TriggerAction, v.TriggerChannels, exits, lo.FromPtr(v.Goal).Action)
	})
}

// A step's {{ unsubscribe_url }} is the link of the person and its Automation.
func TestAWhatsAppStepSendsItsAutomationsUnsubscribeLink(t *testing.T) {
	env := chatline(t)
	env.Meta.SetTemplates("2000000001", marketingTemplate("spring_sale"))

	startOn(t, env, "cart_link", fixtures.ContactChatlineDanaEmail)

	body := env.sentBody(t)
	found := regexp.MustCompile(`e/u/([A-Za-z0-9._~-]+)`).FindStringSubmatch(body)
	require.NotEmpty(t, found, body)
	target, err := env.Tracker.DecodeUnsub(found[1])
	require.NoError(t, err)
	assert.Equal(t, fmt.Sprintf("%d %s automation:%d contact %d", fixtures.ChatlineID, fixtures.ContactChatlineDanaPhone, fixtures.AutomationChatlineLinkID, fixtures.ContactChatlineDanaID),
		fmt.Sprintf("%d %s %s contact %d", target.WorkspaceID, target.Destination, target.Source, target.ContactID))
}

// Leaving by that link opts out of the Automation alone, and the opt-out names it.
func TestAWhatsAppStepsUnsubscribeLinkStopsItsAutomation(t *testing.T) {
	env := chatline(t)
	link, err := env.Tracker.UnsubscribeURL(linktarget.Unsubscribe{
		WorkspaceID: fixtures.ChatlineID, Channel: channels.WhatsApp, Destination: fixtures.ContactChatlineTessPhone,
		Source: sendingsource.Automation(fixtures.AutomationChatlineLinkID), ContactID: fixtures.ContactChatlineTessID,
		OutboundMessageID: fixtures.OutboundMessageChatlineAutomationID,
	})
	require.NoError(t, err)
	_, token, ok := strings.Cut(link, "/e/u/")
	require.True(t, ok)

	// test writes: leaving on the Preference page is the operation under test.
	_, err = env.SiteAnonymous(t).SitePublicPreferencesCreateOptOut(t.Context(), &siteapi.SitePreferenceOptOutInput{},
		siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})

	require.NoError(t, err)
	env.QueuedOne(t, systemevent.WhatsappUnsubscribed, map[string]any{
		"phone": fixtures.ContactChatlineTessPhone, "via": "link",
		"scope": fmt.Sprintf("automation:%d", fixtures.AutomationChatlineLinkID), "automationId": fixtures.AutomationChatlineLinkID,
	})
}
