package external_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/libs/whatsapp"
)

// The Hold of a source whose WhatsApp template Meta does not let be sent (ADR 0079).

// The Meta code of a paused template.
const metaTemplatePaused = 132015

// heldForTemplate is a Broadcast whose template Meta refused at its first message.
type heldForTemplate struct {
	whatsAppEnv

	c     *externalapi.Client
	id    externalapi.EntityID
	clock *testhelper.Clock
}

func holdWhatsAppBroadcast(t *testing.T) heldForTemplate {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	env, c := whatsAppBroadcasts(t, testhelper.WithClock(clock.Now))
	id := draftWhatsApp(t.Context(), t, env, c, springSaleContent())
	env.Meta.Refuse(firstWhatsAppNumber, metaTemplatePaused)
	// test writes: the delivery whose refusal holds the Broadcast.
	err := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env.TestEnv), testhelper.Key(id))
	require.ErrorIs(t, err, testhelper.ErrBroadcastWaits)
	env.Meta.Accept(firstWhatsAppNumber)
	return heldForTemplate{whatsAppEnv: env, c: c, id: id, clock: clock}
}

// anHourLater lets the retry fall due and works the Broadcast's jobs.
func (b heldForTemplate) anHourLater(t *testing.T) error {
	t.Helper()
	b.clock.Advance(time.Hour + time.Minute)
	return b.TryDeliverQueuedBroadcasts(t)
}

// shown is the Broadcast as the frontend reads it.
func (b heldForTemplate) shown(t *testing.T) *siteapi.SiteWhatsAppBroadcastResource {
	t.Helper()
	got, err := b.SiteActor(t, fixtures.OwnerJohnEmail).SiteWhatsAppBroadcastsGet(t.Context(), siteapi.SiteWhatsAppBroadcastsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: siteapi.EntityID(b.id),
	})
	require.NoError(t, err)
	return got
}

// holdShown is why a row is held and what it waits for, as one value: "" for none.
func holdShown(reason siteapi.NilHoldReason, standing siteapi.NilTemplateHoldStanding) string {
	why, _ := reason.Get()
	waits, _ := standing.Get()
	if why == "" && waits == "" {
		return ""
	}
	return string(why) + " " + string(waits)
}

// attentionHolds are the holds Needs attention lists on items of the kind.
func attentionHolds(ctx context.Context, t *testing.T, env whatsAppEnv, kind siteapi.AttentionKind) []string {
	t.Helper()
	res, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteAttentionGet(ctx,
		siteapi.SiteAttentionGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	return lo.FilterMap(res.Items, func(i siteapi.SiteAttentionItem, _ int) (string, bool) {
		return holdShown(i.HoldReason, i.TemplateHold), i.Kind == kind
	})
}

// runSteps works the oldest n step jobs one at a time: a held step queues itself again, so the queue
// of steps never runs out.
func runSteps(t *testing.T, env whatsAppEnv, n int) {
	t.Helper()
	steps := unfencedSteps(env.TestEnv)
	for range n {
		// test writes: each caller asserts what the steps did.
		ran := env.RunNextStep(t, steps)
		require.True(t, ran)
	}
}

func pausedTemplate() whatsapp.Template {
	paused := marketingTemplate("spring_sale")
	paused.Status = whatsapp.StatusPaused
	return paused
}

func TestAPausedTemplateHoldsABroadcastUntilMetaApprovesItAgain(t *testing.T) {
	b := holdWhatsAppBroadcast(t)
	ctx := t.Context()

	held := b.shown(t)
	assert.Equal(t, "template_unavailable waiting", holdShown(held.HoldReason, held.TemplateHold))
	listed := attentionHolds(ctx, t, b.whatsAppEnv, siteapi.AttentionKindBroadcastHeld)
	assert.Equal(t, []string{"template_unavailable waiting"}, listed)
	report, err := b.c.WhatsappBroadcastsReport(ctx, externalapi.WhatsappBroadcastsReportParams{BroadcastID: b.id})
	require.NoError(t, err)
	assert.Equal(t, int32(1), report.PendingCount)

	// Still paused an hour later: the template is read, and no message is retried.
	b.Meta.SetTemplates("2000000001", pausedTemplate())
	reads := len(b.templateReads())

	err = b.anHourLater(t)

	require.ErrorIs(t, err, testhelper.ErrBroadcastWaits)
	assert.Equal(t, []string{"2000000001"}, b.templateReads()[reads:])
	recipients := b.marketingRecipients(t)
	assert.Equal(t, []string{whatsAppRecipient}, recipients, "the refused attempt alone")

	// Meta unreachable: a wait, not a stop.
	b.Meta.Break("2000000001")

	err = b.anHourLater(t)

	require.ErrorIs(t, err, testhelper.ErrBroadcastWaits)
	held = b.shown(t)
	assert.Equal(t, "template_unavailable waiting", holdShown(held.HoldReason, held.TemplateHold))

	b.Meta.Accept("2000000001")
	b.Meta.SetTemplates("2000000001", marketingTemplate("spring_sale"))

	err = b.anHourLater(t)

	require.NoError(t, err)
	recipients = b.marketingRecipients(t)
	assert.Equal(t, []string{whatsAppRecipient, whatsAppRecipient}, recipients)
	resumed := b.shown(t)
	assert.Empty(t, holdShown(resumed.HoldReason, resumed.TemplateHold))
}

// Before the retry is due the held source neither calls Meta nor reads its template.
func TestAHeldTemplateIsNotAskedAboutBeforeItsRetryIsDue(t *testing.T) {
	b := holdWhatsAppBroadcast(t)
	reads := len(b.templateReads())
	b.clock.Advance(30 * time.Minute)

	err := b.TryDeliverQueuedBroadcasts(t)

	require.ErrorIs(t, err, testhelper.ErrBroadcastWaits)
	assert.Empty(t, b.templateReads()[reads:])
	recipients := b.marketingRecipients(t)
	assert.Equal(t, []string{whatsAppRecipient}, recipients)
}

func TestAWithdrawnTemplateStopsTheRetriesUntilAnotherIsPicked(t *testing.T) {
	rejected, disabled, utility := marketingTemplate("spring_sale"), marketingTemplate("spring_sale"), marketingTemplate("spring_sale")
	rejected.Status = whatsapp.StatusRejected
	disabled.Status = whatsapp.StatusDisabled
	utility.Category = whatsapp.CategoryUtility

	for name, left := range map[string][]whatsapp.Template{
		"rejected":          {rejected},
		"disabled":          {disabled},
		"not for marketing": {utility},
		"deleted":           {},
	} {
		t.Run(name, func(t *testing.T) {
			b := holdWhatsAppBroadcast(t)
			ctx := t.Context()
			autumn := marketingTemplate("autumn_sale")
			b.Meta.SetTemplates("2000000001", append(left, autumn)...)

			err := b.anHourLater(t)

			require.ErrorIs(t, err, testhelper.ErrBroadcastWaits)
			stopped := b.shown(t)
			assert.Equal(t, "template_unavailable replace_template", holdShown(stopped.HoldReason, stopped.TemplateHold))
			listed := attentionHolds(ctx, t, b.whatsAppEnv, siteapi.AttentionKindBroadcastHeld)
			assert.Equal(t, []string{"template_unavailable replace_template"}, listed)

			// Approved again or not, nothing is asked of Meta any more.
			reads := len(b.templateReads())
			err = b.anHourLater(t)
			require.ErrorIs(t, err, testhelper.ErrBroadcastWaits)
			assert.Empty(t, b.templateReads()[reads:])
			recipients := b.marketingRecipients(t)
			assert.Equal(t, []string{whatsAppRecipient}, recipients)

			// test writes: picking another template is the operation under test.
			replaced, err := b.SiteActor(t, fixtures.OwnerJohnEmail).SiteWhatsAppBroadcastsReplaceTemplate(ctx, &siteapi.SiteReplaceWhatsAppTemplateInput{
				Revision: stopped.Revision, Content: siteapi.WhatsAppContent{
					TemplateName: "autumn_sale", TemplateLanguage: "en_US",
					Body:    []siteapi.WhatsAppVariable{{Placeholder: "1", Value: "friend"}},
					Buttons: []siteapi.WhatsAppButtonValue{},
				},
			}, siteapi.SiteWhatsAppBroadcastsReplaceTemplateParams{
				WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: siteapi.EntityID(b.id),
			})

			require.NoError(t, err)
			assert.Empty(t, holdShown(replaced.HoldReason, replaced.TemplateHold))
			b.DeliverQueuedBroadcasts(t)
			sends := b.marketingSends()
			assert.Contains(t, sends[len(sends)-1].body, `"name":"autumn_sale"`)
			report, err := b.c.WhatsappBroadcastsReport(ctx, externalapi.WhatsappBroadcastsReportParams{BroadcastID: b.id})
			require.NoError(t, err)
			assert.Equal(t, int32(1), report.SentCount)
		})
	}
}

func TestOnlyABroadcastHeldForItsTemplateTakesAnother(t *testing.T) {
	env, c := whatsAppBroadcasts(t)
	ctx := t.Context()
	id := draftWhatsApp(ctx, t, env, c, springSaleContent())

	// test writes: the refused replacement is the operation under test.
	_, err := testhelper.Module[*broadcasts.Module](env.TestEnv).ReplaceTemplate(ctx, env.DB.Scoped(fixtures.AcmeID), testhelper.Key(id), broadcasts.ReplaceTemplateInput{
		Revision: env.BroadcastRevision(ctx, t, testhelper.Key(id)), Content: plainTemplate(),
	})

	require.ErrorIs(t, err, broadcasts.ErrNotHeldForTemplate)
}

// A Hold of the sender ranks above the template's: the author is told of it first.
func TestAHoldOfTheSenderRanksAboveTheTemplateHold(t *testing.T) {
	b := holdWhatsAppBroadcast(t)
	current, err := b.whatsAppEnv.c.IntegrationsGet(t.Context(), externalapi.IntegrationsGetParams{IntegrationID: b.first})
	require.NoError(t, err)
	// test writes: disabling the number holds everything it sends; the number is connected by this
	// test against the fake Graph API, so no fixture holds it disabled.
	_, err = b.whatsAppEnv.c.IntegrationsUpdate(t.Context(), &externalapi.UpdateIntegrationInput{Enabled: externalapi.NewOptBool(false)},
		externalapi.IntegrationsUpdateParams{IntegrationID: b.first, IfMatch: current.ETag})
	require.NoError(t, err)

	err = b.anHourLater(t)

	require.ErrorIs(t, err, testhelper.ErrBroadcastWaits)
	held := b.shown(t)
	assert.Equal(t, "no_integration ", holdShown(held.HoldReason, held.TemplateHold))
}

// A step is held alone: the Enrollment waiting on it stays, another goes through the step before it,
// and publishing another template for the step lets both through.
func TestAWithdrawnTemplateHoldsItsAutomationStepAlone(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := confirmedWhatsApp(t, testhelper.WithClock(clock.Now))
	ctx := t.Context()
	env.liftMessagingLimit(t)
	env.Meta.SetTemplates("2000000001", marketingTemplate("spring_sale"))
	consents := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	// test writes: the second Contact is reached by its number; a fixture Confirmation would put it
	// in the audience of every WhatsApp Broadcast of the tests.
	_, err := consents.ConfirmationsCreate(ctx, whatsAppConsent(fixtures.ContactTexterConfirmedPhone), externalapi.ConfirmationsCreateParams{})
	require.NoError(t, err)
	onSecond := whatsAppStep(springSaleContent())
	onSecond.IntegrationID = externalapi.NewOptNilEntityID(env.second)
	c := automationClient(t, env)
	a := createAutomation(ctx, t, c, testhelper.ExternalTrigger("cart_abandoned"), whatsAppStep(springSaleContent()), onSecond)
	first := a.Draft.Value.Steps.Steps[0].OneOf.WhatsAppStep.ID
	second := a.Draft.Value.Steps.Steps[1].OneOf.WhatsAppStep.ID
	err = publishAutomation(ctx, c, a)
	require.NoError(t, err)
	env.Meta.Refuse(secondWhatsAppNumber, metaTemplatePaused)

	// test writes: the Event enrolls the first Contact.
	err = testhelper.RecordEvents(ctx, env.ExternalScoped(t, apitokens.ScopeEventsWrite), &externalapi.RecordEventsInput{
		Events: []externalapi.EventInput{{Action: "cart_abandoned", Email: externalapi.NewOptNilEmailAddress(fixtures.ContactTexterEmail)}},
	})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	// Its first step sends and its second is held.
	runSteps(t, env, 2)

	// test writes: the Event enrolls the second Contact.
	err = testhelper.RecordEvents(ctx, env.ExternalScoped(t, apitokens.ScopeEventsWrite), &externalapi.RecordEventsInput{
		Events: []externalapi.EventInput{{Action: "cart_abandoned", Phone: externalapi.NewOptNilString(fixtures.ContactTexterConfirmedPhone)}},
	})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	// The held step waits, the second Contact's first step sends, and its second step is held too.
	runSteps(t, env, 4)
	recipients := env.marketingRecipients(t)
	assert.Equal(t, []string{whatsAppRecipient, whatsAppRecipient, fixtures.ContactTexterConfirmedPhone}, recipients,
		"the first step goes on for the second Contact, and the held step is asked of Meta once")
	frontend := env.SiteActor(t, fixtures.OwnerJohnEmail)
	shown := siteapi.SiteAutomationsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: siteapi.EntityID(a.ID),
	}
	held, err := frontend.SiteAutomationsGet(ctx, shown)
	require.NoError(t, err)
	assert.Equal(t, []siteapi.AutomationStepTemplateHold{
		{StepID: siteapi.StepID(second), Standing: siteapi.TemplateHoldStandingWaiting},
	}, held.TemplateHolds)
	listed := attentionHolds(ctx, t, env, siteapi.AttentionKindAutomationCannotSend)
	assert.Equal(t, []string{"template_unavailable waiting"}, listed)

	env.Meta.Accept(secondWhatsAppNumber)
	rejected := marketingTemplate("spring_sale")
	rejected.Status = whatsapp.StatusRejected
	env.Meta.SetTemplates("2000000001", rejected, marketingTemplate("autumn_sale"))
	clock.Advance(time.Hour + time.Minute)
	runSteps(t, env, 2)
	listed = attentionHolds(ctx, t, env, siteapi.AttentionKindAutomationCannotSend)
	assert.Equal(t, []string{"template_unavailable replace_template"}, listed)

	env.Meta.SetTemplates("2000000001", marketingTemplate("spring_sale"), marketingTemplate("autumn_sale"))
	autumn := springSaleContent()
	autumn.TemplateName = "autumn_sale"
	kept := whatsAppStep(springSaleContent())
	kept.ID = externalapi.NewOptStepID(first)
	picked := whatsAppStep(autumn)
	picked.ID, picked.IntegrationID = externalapi.NewOptStepID(second), externalapi.NewOptNilEntityID(env.second)
	// test writes: picking another template is an edit of the step and a Publish.
	edited, err := c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{Steps: testhelper.ExternalPathEdit(kept, picked)},
		externalapi.AutomationsUpdateParams{AutomationID: a.ID, IfMatch: testhelper.ETag(env.AutomationRevision(ctx, t, testhelper.Key(a.ID)))})
	require.NoError(t, err)
	err = publishAutomation(ctx, c, &edited.Response)
	require.NoError(t, err)
	before := len(env.marketingSends())
	clock.Advance(time.Hour)

	runSteps(t, env, 2)

	sends := env.marketingSends()[before:]
	require.NotEmpty(t, sends)
	assert.Contains(t, sends[0].body, `"name":"autumn_sale"`)
	lifted, err := frontend.SiteAutomationsGet(ctx, shown)
	require.NoError(t, err)
	assert.Empty(t, lifted.TemplateHolds)
}

// A Path preview shows the step Meta refused as held, and reads no template from Meta for it. Once the
// retry is due a Contact the send would not go to is Skipped, as the send itself decides first.
func TestAPathPreviewShowsAStepHeldForItsTemplate(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := confirmedWhatsApp(t, testhelper.WithClock(clock.Now))
	ctx := t.Context()
	env.Meta.SetTemplates("2000000001", marketingTemplate("spring_sale"))
	c := automationClient(t, env)
	a := createAutomation(ctx, t, c, testhelper.ExternalTrigger("cart_abandoned"), whatsAppStep(springSaleContent()))
	err := publishAutomation(ctx, c, a)
	require.NoError(t, err)
	reader := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeContactsRead)
	before := previewedSend(ctx, t, reader, a.ID, fixtures.ContactTexterID)
	message := externalapi.NewOptPathPreviewWhatsApp(externalapi.PathPreviewWhatsApp{
		IntegrationID: externalapi.NewOptEntityID(env.first), TemplateName: "spring_sale", TemplateLanguage: "en_US",
		Body: []string{"Tess"}, Buttons: []string{},
	})
	assert.Equal(t, externalapi.PathPreviewSend{Verdict: externalapi.PreviewSendVerdictSent, Buttons: []externalapi.PreviewMessageButton{}, Whatsapp: message}, before)
	env.Meta.Refuse(firstWhatsAppNumber, metaTemplatePaused)
	// test writes: the Event enrolls the Contact, whose send Meta refuses for the template.
	err = testhelper.RecordEvents(ctx, env.ExternalScoped(t, apitokens.ScopeEventsWrite), &externalapi.RecordEventsInput{
		Events: []externalapi.EventInput{{Action: "cart_abandoned", Email: externalapi.NewOptNilEmailAddress(fixtures.ContactTexterEmail)}},
	})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	runSteps(t, env, 1)
	reads := len(env.templateReads())
	held := externalapi.PathPreviewSend{
		Verdict: externalapi.PreviewSendVerdictSkipped, HoldReason: externalapi.NewOptHoldReason(externalapi.HoldReasonTemplateUnavailable),
		Buttons: []externalapi.PreviewMessageButton{}, Whatsapp: message,
	}

	waiting := previewedSend(ctx, t, reader, a.ID, fixtures.ContactTexterID)
	clock.Advance(time.Hour + time.Minute)
	due := previewedSend(ctx, t, reader, a.ID, fixtures.ContactTexterID)
	dueWithNoPhone := previewedSend(ctx, t, reader, a.ID, fixtures.ContactAliceID)

	assert.Equal(t, held, waiting)
	assert.Equal(t, held, due)
	assert.Equal(t, externalapi.SkippedReasonNoDestination, dueWithNoPhone.SkippedReason.Or(""))
	assert.Empty(t, env.templateReads()[reads:])
}

// A Path preview shows each value of a WhatsApp message with its links as written, and stores no short
// link for them, not even for a button on the Tracking host, whose link a send always shortens.
func TestAPathPreviewShowsAWhatsAppMessageAndShortensNoLink(t *testing.T) {
	env := confirmedWhatsApp(t)
	ctx := t.Context()
	content := springSaleContent()
	content.HeaderMedia = externalapi.NewOptWhatsAppHeaderMedia(externalapi.WhatsAppHeaderMedia{Kind: externalapi.WhatsAppMediaKindImage, URL: "https://cdn.example.com/a.png"})
	content.Body[0].Value = "{{ first_name }}, " + whatsAppOffer
	content.Buttons = []externalapi.WhatsAppButtonValue{
		{Index: 0, URL: env.trackingBase() + "{{1}}", Suffix: whatsAppProduct},
	}
	a := createAutomation(ctx, t, automationClient(t, env), testhelper.ExternalTrigger("cart_abandoned"), whatsAppStep(content))
	links := env.DB.Scoped(fixtures.AcmeID).TrackedLink().Query()
	before, err := links.Clone().IDs(ctx)
	require.NoError(t, err)

	// test writes: the path preview is the operation under test, and it writes nothing
	got, err := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeContactsRead).AutomationPathPreviewsPreview(ctx, &externalapi.PathPreviewInput{
		ContactID: entityIDString(fixtures.ContactTexterID), Version: externalapi.PathPreviewVersionDraft,
	}, externalapi.AutomationPathPreviewsPreviewParams{AutomationID: a.ID})

	require.NoError(t, err)
	require.NotEmpty(t, got.Steps)
	assert.Equal(t, externalapi.NewOptPathPreviewWhatsApp(externalapi.PathPreviewWhatsApp{
		IntegrationID: externalapi.NewOptEntityID(env.first), TemplateName: "spring_sale", TemplateLanguage: "en_US",
		Body: []string{"Tess, " + whatsAppOffer}, Buttons: []string{whatsAppProduct}, HeaderMediaURL: "https://cdn.example.com/a.png",
	}), got.Steps[0].Send.Value.Whatsapp)
	after, err := links.Clone().IDs(ctx)
	require.NoError(t, err)
	assert.ElementsMatch(t, before, after)
}

// A step whose number Meta refused shows the message it holds and the number it would go through.
func TestAPathPreviewOfARefusedNumberNamesItsIntegration(t *testing.T) {
	env := confirmedWhatsApp(t)
	ctx := t.Context()
	a := createAutomation(ctx, t, automationClient(t, env), testhelper.ExternalTrigger("cart_abandoned"), whatsAppStep(springSaleContent()))
	env.Meta.Refuse(firstWhatsAppNumber, 131031)
	res := env.send(t, "locked", env.first, plainTemplate())
	require.Equal(t, holdreason.ProviderRefused, res.Hold)

	// test writes: the path preview is the operation under test, and it writes nothing
	got, err := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeContactsRead).AutomationPathPreviewsPreview(ctx, &externalapi.PathPreviewInput{
		ContactID: entityIDString(fixtures.ContactTexterID), Version: externalapi.PathPreviewVersionDraft,
	}, externalapi.AutomationPathPreviewsPreviewParams{AutomationID: a.ID})

	require.NoError(t, err)
	require.NotEmpty(t, got.Steps)
	send := got.Steps[0].Send.Value
	assert.Equal(t, externalapi.NewOptHoldReason(externalapi.HoldReasonProviderRefused), send.HoldReason)
	assert.Equal(t, externalapi.NewOptEntityID(env.first), send.Whatsapp.Value.IntegrationID)
}

// previewedSend is the send of the first step of the live version, previewed for the Contact.
func previewedSend(ctx context.Context, t *testing.T, reader *externalapi.Client, automation externalapi.EntityID, contactID int64) externalapi.PathPreviewSend {
	t.Helper()
	// test writes: the path preview is the operation under test, and it writes nothing
	got, err := reader.AutomationPathPreviewsPreview(ctx, &externalapi.PathPreviewInput{
		ContactID: entityIDString(contactID), Version: externalapi.PathPreviewVersionLive,
	}, externalapi.AutomationPathPreviewsPreviewParams{AutomationID: automation})
	require.NoError(t, err)
	require.NotEmpty(t, got.Steps)
	send, ok := got.Steps[0].Send.Get()
	require.True(t, ok)
	return send
}

// A refused replacement leaves the Broadcast held.
func TestAReplacementMetaDoesNotOfferIsRefused(t *testing.T) {
	b := holdWhatsAppBroadcast(t)
	ctx := t.Context()
	held := b.shown(t)

	// test writes: the refused replacement is the operation under test.
	_, err := b.SiteActor(t, fixtures.OwnerJohnEmail).SiteWhatsAppBroadcastsReplaceTemplate(ctx, &siteapi.SiteReplaceWhatsAppTemplateInput{
		Revision: held.Revision, Content: siteapi.WhatsAppContent{
			TemplateName: "gone_sale", TemplateLanguage: "en_US",
			Body:    []siteapi.WhatsAppVariable{{Placeholder: "1", Value: "friend"}},
			Buttons: []siteapi.WhatsAppButtonValue{},
		},
	}, siteapi.SiteWhatsAppBroadcastsReplaceTemplateParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: siteapi.EntityID(b.id),
	})

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	after := b.shown(t)
	assert.Equal(t, "template_unavailable waiting", holdShown(after.HoldReason, after.TemplateHold))
}

// pausedLater is a failed status Meta reports of a message it had taken, for its paused template.
func pausedLater(id string) string {
	return statusWebhook(id, "failed", fmt.Sprintf(`,"errors":[{"code":%d,"title":"paused"}]`, metaTemplatePaused))
}

func TestAPausedTemplateReportedByAStatusHoldsABroadcast(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env, c := whatsAppBroadcasts(t, testhelper.WithClock(clock.Now))
	ctx := t.Context()
	consents := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	var err error
	for _, number := range []string{fixtures.ContactTexterConfirmedPhone, fixtures.ContactTexterOptedOutPhone} {
		// test writes: the third Recipient still waits when the status of the first arrives.
		_, err = consents.ConfirmationsCreate(ctx, whatsAppConsent(number), externalapi.ConfirmationsCreateParams{})
		require.NoError(t, err)
	}
	// test writes: one message a second, so that the second Recipient takes the next slot and the third
	// waits while the clock stands.
	_, err = env.c.ConnectionsUpdate(ctx, &externalapi.UpdateConnectionInput{
		Name: "Meta app", MaxPerSecond: externalapi.NewOptNilMaxPerSecond(1),
	}, externalapi.ConnectionsUpdateParams{ConnectionID: env.connection, IfMatch: testhelper.ETag(env.ConnectionRevision(ctx, t, testhelper.Key(env.connection)))})
	require.NoError(t, err)
	b := heldForTemplate{whatsAppEnv: env, c: c, id: draftWhatsApp(ctx, t, env, c, springSaleContent()), clock: clock}
	// test writes: the first delivery; the third Recipient waits for the Connection's limit.
	err = env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env.TestEnv), testhelper.Key(b.id))
	require.ErrorIs(t, err, testhelper.ErrBroadcastWaits)

	code := env.deliver(t, pausedLater("wamid.fixture-1"))
	env.Meta.SetTemplates("2000000001", pausedTemplate())
	err = b.anHourLater(t)

	assert.Equal(t, http.StatusOK, code)
	require.ErrorIs(t, err, testhelper.ErrBroadcastWaits)
	held := b.shown(t)
	assert.Equal(t, "template_unavailable waiting", holdShown(held.HoldReason, held.TemplateHold))
}

func TestAPausedTemplateReportedByAStatusHoldsItsAutomationStep(t *testing.T) {
	for name, tc := range map[string]struct {
		publishes func(context.Context, *testing.T, whatsAppEnv, *externalapi.Client, *externalapi.AutomationResource, externalapi.StepID)
		standings []siteapi.TemplateHoldStanding
	}{
		"the step still sends it": {
			publishes: func(context.Context, *testing.T, whatsAppEnv, *externalapi.Client, *externalapi.AutomationResource, externalapi.StepID) {
			},
			standings: []siteapi.TemplateHoldStanding{siteapi.TemplateHoldStandingWaiting},
		},
		"the step sends another": {publishes: publishAutumnSale},
	} {
		t.Run(name, func(t *testing.T) {
			env := confirmedWhatsApp(t)
			ctx := t.Context()
			env.Meta.SetTemplates("2000000001", marketingTemplate("spring_sale"), marketingTemplate("autumn_sale"))
			c := automationClient(t, env)
			a := createAutomation(ctx, t, c, testhelper.ExternalTrigger("cart_abandoned"), whatsAppStep(springSaleContent()))
			step := a.Draft.Value.Steps.Steps[0].OneOf.WhatsAppStep.ID
			err := publishAutomation(ctx, c, a)
			require.NoError(t, err)
			// test writes: the Event enrolls the Contact.
			err = testhelper.RecordEvents(ctx, env.ExternalScoped(t, apitokens.ScopeEventsWrite), &externalapi.RecordEventsInput{
				Events: []externalapi.EventInput{{Action: "cart_abandoned", Email: externalapi.NewOptNilEmailAddress(fixtures.ContactTexterEmail)}},
			})
			require.NoError(t, err)
			env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
			runSteps(t, env, 1)
			tc.publishes(ctx, t, env, c, a, step)

			code := env.deliver(t, pausedLater("wamid.fixture-1"))

			assert.Equal(t, http.StatusOK, code)
			held, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{
				WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: siteapi.EntityID(a.ID),
			})
			require.NoError(t, err)
			standings := lo.Map(held.TemplateHolds, func(h siteapi.AutomationStepTemplateHold, _ int) siteapi.TemplateHoldStanding { return h.Standing })
			assert.ElementsMatch(t, tc.standings, standings)
		})
	}
}

// publishAutumnSale publishes another template for the step, which the status of the first send is
// then stale for.
func publishAutumnSale(ctx context.Context, t *testing.T, env whatsAppEnv, c *externalapi.Client, a *externalapi.AutomationResource, step externalapi.StepID) {
	t.Helper()
	autumn := springSaleContent()
	autumn.TemplateName = "autumn_sale"
	picked := whatsAppStep(autumn)
	picked.ID = externalapi.NewOptStepID(step)
	// test writes: the Publish of another template is what makes the status stale.
	edited, err := c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{Steps: testhelper.ExternalPathEdit(picked)},
		externalapi.AutomationsUpdateParams{AutomationID: a.ID, IfMatch: testhelper.ETag(env.AutomationRevision(ctx, t, testhelper.Key(a.ID)))})
	require.NoError(t, err)
	err = publishAutomation(ctx, c, &edited.Response)
	require.NoError(t, err)
}
