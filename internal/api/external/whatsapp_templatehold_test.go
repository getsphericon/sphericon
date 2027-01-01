package external_test

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"regexp"
	"testing"
	"time"

	"github.com/riverqueue/river"

	"uuid"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/templatehold"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/libs/whatsapp"
)

// The Hold of a source whose WhatsApp template Meta does not let be sent (ADR 0079).

// The Meta code of a paused template.
const metaTemplatePaused = 132015

// chatlineAt is Chatline at a time of the day its held sources are about: their retry is due at 20:00.
func chatlineAt(t *testing.T, hour, minute int) whatsAppEnv {
	t.Helper()
	now := time.Date(2026, 3, 11, hour, minute, 0, 0, time.UTC)
	return chatline(t, testhelper.WithClock(func() time.Time { return now }))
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

// holdRows are the stored template holds of a source: the held step, by the last digit of its id,
// and whether the hold waits for Meta, until when, or has stopped.
func (e whatsAppEnv) holdRows(t *testing.T, of predicate.TemplateHold) []string {
	t.Helper()
	rows := e.Unscoped.TemplateHold.Query().Where(of).AllX(t.Context())
	return lo.Map(rows, func(h *ent.TemplateHold, _ int) string {
		step := lo.TernaryF(h.StepID == nil, func() string { return "" }, func() string {
			id := uuid.UUID(*h.StepID).String()
			return "step " + id[len(id)-1:] + " "
		})
		return step + lo.Ternary(h.StoppedAt == nil, "waiting until "+h.RetryAt.UTC().Format("15:04"), "stopped")
	})
}

var sentTemplate = regexp.MustCompile(`"name":"([a-z_]+)"`)

// sentTemplates are the marketing sends Meta was asked for: the number's path and the template.
func (e whatsAppEnv) sentTemplates() []string {
	return lo.Map(e.marketingSends(), func(s marketingSend, _ int) string {
		name := sentTemplate.FindStringSubmatch(s.body)
		return s.path + " " + name[len(name)-1]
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

func TestAPausedTemplateHoldsABroadcast(t *testing.T) {
	env := chatlineAt(t, 19, 30)
	env.Meta.SetTemplates("2000000001", marketingTemplate("spring_sale"))
	env.Meta.Refuse(chatFirstNumber, metaTemplatePaused)

	// test writes: the delivery whose refusal holds the Broadcast.
	err := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env.TestEnv), fixtures.BroadcastChatlineDraftID)

	require.ErrorIs(t, err, testhelper.ErrBroadcastWaits)
	recipients := env.marketingRecipients(t)
	assert.Equal(t, []string{fixtures.ContactChatlineTessPhone}, recipients, "the refused attempt alone")
	kept := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastChatlineDraftID)
	assert.Equal(t, "template_unavailable", string(lo.FromPtr(kept.HoldReason)))
	holds := env.holdRows(t, templatehold.BroadcastID(fixtures.BroadcastChatlineDraftID))
	assert.Equal(t, []string{"waiting until 20:30"}, holds)
}

func TestAHeldBroadcastIsShownWithWhatItWaitsFor(t *testing.T) {
	for name, tc := range map[string]struct {
		broadcast int64
		shown     string
	}{
		"for its retry":          {fixtures.BroadcastChatlineHeldWaitingID, "template_unavailable waiting"},
		"for another to be used": {fixtures.BroadcastChatlineHeldStoppedID, "template_unavailable replace_template"},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t)

			got, err := env.SiteActor(t, fixtures.ChatlineOwnerEmail).SiteWhatsAppBroadcastsGet(t.Context(), siteapi.SiteWhatsAppBroadcastsGetParams{
				WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.ChatlineID), BroadcastID: testhelper.EID[siteapi.EntityID](tc.broadcast),
			})

			require.NoError(t, err)
			assert.Equal(t, tc.shown, holdShown(got.HoldReason, got.TemplateHold))
		})
	}
}

// attentionHolds are the holds Needs attention lists on Chatline's items of the kind, each under the id
// of its Broadcast or Automation.
func attentionHolds(ctx context.Context, t *testing.T, env whatsAppEnv, kind siteapi.AttentionKind) []string {
	t.Helper()
	res, err := env.SiteActor(t, fixtures.ChatlineOwnerEmail).SiteAttentionGet(ctx,
		siteapi.SiteAttentionGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.ChatlineID)})
	require.NoError(t, err)
	return lo.FilterMap(res.Items, func(i siteapi.SiteAttentionItem, _ int) (string, bool) {
		subject, _ := i.Subject.Get()
		broadcast, _ := subject.OneOf.GetSiteAttentionBroadcastSubject()
		automation, _ := subject.OneOf.GetSiteAttentionAutomationSubject()
		return fmt.Sprintf("%s %s", cmp.Or(broadcast.ID, automation.ID), holdShown(i.HoldReason, i.TemplateHold)), i.Kind == kind
	})
}

func TestNeedsAttentionListsTheHeldBroadcasts(t *testing.T) {
	env := chatline(t)

	listed := attentionHolds(t.Context(), t, env, siteapi.AttentionKindBroadcastHeld)

	assert.ElementsMatch(t, []string{
		fmt.Sprintf("%d template_unavailable waiting", fixtures.BroadcastChatlineHeldWaitingID),
		fmt.Sprintf("%d template_unavailable replace_template", fixtures.BroadcastChatlineHeldStoppedID),
		fmt.Sprintf("%d template_unavailable waiting", fixtures.BroadcastChatlineHeldDisabledID),
	}, listed)
}

func TestAHeldBroadcastsRecipientsStayPending(t *testing.T) {
	env := chatline(t)

	report, err := env.c.WhatsappBroadcastsReport(t.Context(), externalapi.WhatsappBroadcastsReportParams{
		BroadcastID: testhelper.EID[externalapi.EntityID](fixtures.BroadcastChatlineHeldDisabledID),
	})

	require.NoError(t, err)
	assert.Equal(t, int32(1), report.PendingCount)
}

// A due retry reads the template before any message is tried: still paused, or Meta unreachable, is a
// wait; a template that cannot come back stops the retries; an approved one resumes the Broadcast.
func TestADueRetryOfAHeldTemplateReadsItFirst(t *testing.T) {
	rejected, disabled, utility := marketingTemplate("spring_sale"), marketingTemplate("spring_sale"), marketingTemplate("spring_sale")
	rejected.Status = whatsapp.StatusRejected
	disabled.Status = whatsapp.StatusDisabled
	utility.Category = whatsapp.CategoryUtility

	for name, tc := range map[string]struct {
		templates  []whatsapp.Template
		breaks     []string
		waits      error
		recipients []string
		holds      []string
	}{
		"still paused":     {templates: []whatsapp.Template{pausedTemplate()}, waits: testhelper.ErrBroadcastWaits, recipients: []string{}, holds: []string{"waiting until 21:30"}},
		"Meta unreachable": {breaks: []string{"2000000001"}, waits: testhelper.ErrBroadcastWaits, recipients: []string{}, holds: []string{"waiting until 21:30"}},
		"approved": {templates: []whatsapp.Template{marketingTemplate("spring_sale")},
			recipients: chatConfirmed(), holds: []string{}},
		"rejected":          {templates: []whatsapp.Template{rejected}, waits: testhelper.ErrBroadcastWaits, recipients: []string{}, holds: []string{"stopped"}},
		"disabled":          {templates: []whatsapp.Template{disabled}, waits: testhelper.ErrBroadcastWaits, recipients: []string{}, holds: []string{"stopped"}},
		"not for marketing": {templates: []whatsapp.Template{utility}, waits: testhelper.ErrBroadcastWaits, recipients: []string{}, holds: []string{"stopped"}},
		"deleted":           {waits: testhelper.ErrBroadcastWaits, recipients: []string{}, holds: []string{"stopped"}},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatlineAt(t, 20, 30)
			env.Meta.SetTemplates("2000000001", tc.templates...)
			lo.ForEach(tc.breaks, func(account string, _ int) { env.Meta.Break(account) })

			// test writes: the due retry is the operation under test.
			err := env.retryHeld(t)

			require.ErrorIs(t, err, tc.waits)
			reads, recipients := env.templateReads(), env.marketingRecipients(t)
			assert.Equal(t, []string{"2000000001"}, reads)
			assert.ElementsMatch(t, tc.recipients, recipients)
			holds := env.holdRows(t, templatehold.BroadcastID(fixtures.BroadcastChatlineHeldWaitingID))
			assert.Equal(t, tc.holds, holds)
		})
	}
}

// Before the retry is due, and after the retries stopped, the held source neither calls Meta nor reads
// its template.
func TestAHeldTemplateIsNotAskedAbout(t *testing.T) {
	stopped := func(t *testing.T, env whatsAppEnv) error {
		t.Helper()
		// test writes: the send of the stopped Broadcast is the operation under test.
		return env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env.TestEnv), fixtures.BroadcastChatlineHeldStoppedID)
	}
	retried := func(t *testing.T, env whatsAppEnv) error { t.Helper(); return env.retryHeld(t) }
	for name, tc := range map[string]struct {
		hour    int
		deliver func(t *testing.T, env whatsAppEnv) error
	}{
		"before the retry is due":  {19, retried},
		"once the retries stopped": {20, stopped},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatlineAt(t, tc.hour, 30)
			env.Meta.SetTemplates("2000000001", marketingTemplate("spring_sale"))

			// test writes: the delivery is the operation under test.
			err := tc.deliver(t, env)

			require.ErrorIs(t, err, testhelper.ErrBroadcastWaits)
			reads, sends := env.templateReads(), env.marketingSends()
			assert.Empty(t, reads)
			assert.Empty(t, sends)
		})
	}
}

// retryHeld works the jobs the Recipients of the HeldWaiting Broadcast wait on, snoozed by the hold.
func (e whatsAppEnv) retryHeld(t *testing.T) error {
	t.Helper()
	// test writes: the queued jobs of the held Recipients, which no fixture holds
	e.EnqueueJobs(t, lo.Map([]int64{4841090, 4841091, 4841092}, func(id int64, _ int) river.JobArgs {
		return broadcasts.SendRecipientArgs{
			WorkspaceID: fixtures.ChatlineID, RecipientID: id, BroadcastID: fixtures.BroadcastChatlineHeldWaitingID,
		}
	})...)
	return e.TryDeliverQueuedBroadcasts(t)
}

// replaceTemplate picks the template of the name for the held Broadcast, as its author does.
func replaceTemplate(t *testing.T, env whatsAppEnv, broadcast int64, name string) (*siteapi.SiteWhatsAppBroadcastResource, error) {
	t.Helper()
	// test writes: picking another template is the operation under test.
	return env.SiteActor(t, fixtures.ChatlineOwnerEmail).SiteWhatsAppBroadcastsReplaceTemplate(t.Context(), &siteapi.SiteReplaceWhatsAppTemplateInput{
		Revision: 5, Content: siteapi.WhatsAppContent{
			TemplateName: name, TemplateLanguage: "en_US",
			Body:    []siteapi.WhatsAppVariable{{Placeholder: "1", Value: "friend"}},
			Buttons: []siteapi.WhatsAppButtonValue{},
		},
	}, siteapi.SiteWhatsAppBroadcastsReplaceTemplateParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.ChatlineID), BroadcastID: testhelper.EID[siteapi.EntityID](broadcast),
	})
}

func TestAnotherTemplateResumesAStoppedBroadcast(t *testing.T) {
	env := chatlineAt(t, 20, 30)
	env.Meta.SetTemplates("2000000001", marketingTemplate("autumn_sale"))

	replaced, err := replaceTemplate(t, env, fixtures.BroadcastChatlineHeldStoppedID, "autumn_sale")

	require.NoError(t, err)
	assert.Empty(t, holdShown(replaced.HoldReason, replaced.TemplateHold))
	env.DeliverQueuedBroadcasts(t)
	sends := env.sentTemplates()
	assert.Equal(t, []string{"/4841111111/marketing_messages autumn_sale"}, sends)
}

// A refused replacement leaves the Broadcast held.
func TestAReplacementMetaDoesNotOfferIsRefused(t *testing.T) {
	env := chatline(t)
	env.Meta.SetTemplates("2000000001", marketingTemplate("spring_sale"))

	_, err := replaceTemplate(t, env, fixtures.BroadcastChatlineHeldWaitingID, "gone_sale")

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	kept := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastChatlineHeldWaitingID)
	holds := env.holdRows(t, templatehold.BroadcastID(fixtures.BroadcastChatlineHeldWaitingID))
	assert.Equal(t, int64(5), kept.Revision)
	assert.Equal(t, "template_unavailable", string(lo.FromPtr(kept.HoldReason)))
	assert.Equal(t, []string{"waiting until 20:00"}, holds)
}

func TestOnlyABroadcastHeldForItsTemplateTakesAnother(t *testing.T) {
	env := chatline(t)

	// test writes: the refused replacement is the operation under test.
	_, err := testhelper.Module[*broadcasts.Module](env.TestEnv).ReplaceTemplate(t.Context(), scoped.New(env.DB, fixtures.ChatlineID), fixtures.BroadcastChatlineDraftID, broadcasts.ReplaceTemplateInput{
		Revision: 1, Content: plainTemplate(),
	})

	require.ErrorIs(t, err, broadcasts.ErrNotHeldForTemplate)
}

// A Hold of the sender ranks above the template's: the author is told of it first.
func TestAHoldOfTheSenderRanksAboveTheTemplateHold(t *testing.T) {
	env := chatlineAt(t, 20, 30)

	// test writes: the delivery is the operation under test.
	err := env.SendBroadcastThrough(t, testhelper.Module[*outboundmessages.Module](env.TestEnv), fixtures.BroadcastChatlineHeldDisabledID)

	require.ErrorIs(t, err, testhelper.ErrBroadcastWaits)
	kept := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastChatlineHeldDisabledID)
	assert.Equal(t, "no_integration", string(lo.FromPtr(kept.HoldReason)))
}

// A step is held alone: the Enrollment waits on it, the step before it still sends, and the held step
// is not asked of Meta again until its retry is due.
func TestAnAutomationStepIsHeldForItsTemplateAlone(t *testing.T) {
	rejected := marketingTemplate("spring_sale")
	rejected.Status = whatsapp.StatusRejected
	first, second := "/4841111111/marketing_messages ", "/4842222222/marketing_messages "

	for name, tc := range map[string]struct {
		hour       int
		action     string
		refuses    []int
		templates  []whatsapp.Template
		sends      []string
		automation int64
		holds      []string
	}{
		"Meta refuses the second step": {hour: 19, action: "cart_two", refuses: []int{metaTemplatePaused},
			sends: []string{first + "spring_sale", second + "spring_sale"}, automation: fixtures.AutomationChatlineTwoNumbersID, holds: []string{"step 2 waiting until 20:30"}},
		"a held step waits": {hour: 19, action: "cart_held",
			sends: []string{first + "spring_sale"}, automation: fixtures.AutomationChatlineHeldID, holds: []string{"step 2 waiting until 20:00"}},
		"a due retry finds it rejected": {hour: 20, action: "cart_held", templates: []whatsapp.Template{rejected},
			sends: []string{first + "spring_sale"}, automation: fixtures.AutomationChatlineHeldID, holds: []string{"step 2 stopped"}},
		"another template was published": {hour: 19, action: "cart_repicked",
			sends: []string{first + "spring_sale", second + "autumn_sale"}, automation: fixtures.AutomationChatlineRepickedID, holds: []string{"step 2 waiting until 20:00"}},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatlineAt(t, tc.hour, 30)
			env.Meta.SetTemplates("2000000001", tc.templates...)
			lo.ForEach(tc.refuses, func(code, _ int) { env.Meta.Refuse(chatSecondNumber, code) })

			// test writes: the Event enrolls the Contact, and what the steps then did is asserted.
			err := testhelper.RecordEvents(t.Context(), env.c, &externalapi.RecordEventsInput{
				Events: []externalapi.EventInput{{Action: tc.action, Email: externalapi.NewOptNilEmailAddress("tess@chatline.test")}},
			})

			require.NoError(t, err)
			env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
			runSteps(t, env, 2)
			sends := env.sentTemplates()
			assert.Equal(t, tc.sends, sends)
			holds := env.holdRows(t, templatehold.AutomationID(tc.automation))
			assert.Equal(t, tc.holds, holds)
		})
	}
}

// heldStep is the second step of the fixture Automations whose templates Meta holds.
var heldStep = siteapi.StepID(uuid.MustParse("3f1f0f5a-0f4e-4d3e-9a43-000000000002"))

func TestAnAutomationShowsTheStepsHeldForTheirTemplate(t *testing.T) {
	for name, tc := range map[string]struct {
		automation int64
		holds      []siteapi.AutomationStepTemplateHold
	}{
		"waiting":                       {fixtures.AutomationChatlineHeldID, []siteapi.AutomationStepTemplateHold{{StepID: heldStep, Standing: siteapi.TemplateHoldStandingWaiting}}},
		"stopped":                       {fixtures.AutomationChatlineStoppedID, []siteapi.AutomationStepTemplateHold{{StepID: heldStep, Standing: siteapi.TemplateHoldStandingReplaceTemplate}}},
		"another template is published": {fixtures.AutomationChatlineRepickedID, []siteapi.AutomationStepTemplateHold{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t)

			got, err := env.SiteActor(t, fixtures.ChatlineOwnerEmail).SiteAutomationsGet(t.Context(), siteapi.SiteAutomationsGetParams{
				WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.ChatlineID), AutomationID: testhelper.EID[siteapi.EntityID](tc.automation),
			})

			require.NoError(t, err)
			assert.Equal(t, tc.holds, got.TemplateHolds)
		})
	}
}

func TestNeedsAttentionListsTheHeldSteps(t *testing.T) {
	env := chatline(t)

	listed := attentionHolds(t.Context(), t, env, siteapi.AttentionKindAutomationCannotSend)

	assert.ElementsMatch(t, []string{
		fmt.Sprintf("%d template_unavailable waiting", fixtures.AutomationChatlineHeldID),
		fmt.Sprintf("%d template_unavailable replace_template", fixtures.AutomationChatlineStoppedID),
		fmt.Sprintf("%d template_unavailable waiting", fixtures.AutomationChatlineSingleHeldID),
	}, listed)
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

// A Path preview shows the step Meta refused as held, and reads no template from Meta for it. Once the
// retry is due a Contact the send would not go to is Skipped, as the send itself decides first.
func TestAPathPreviewShowsAStepHeldForItsTemplate(t *testing.T) {
	message := externalapi.NewOptPathPreviewWhatsApp(externalapi.PathPreviewWhatsApp{
		IntegrationID: externalapi.NewOptEntityID(entityIDString(fixtures.IntegrationChatlineFirstSenderID)),
		TemplateName:  "spring_sale", TemplateLanguage: "en_US", Body: []string{"Tess"}, Buttons: []string{},
	})
	sent := externalapi.PathPreviewSend{Verdict: externalapi.PreviewSendVerdictSent, Buttons: []externalapi.PreviewMessageButton{}, Whatsapp: message}
	held := externalapi.PathPreviewSend{
		Verdict: externalapi.PreviewSendVerdictSkipped, HoldReason: externalapi.NewOptHoldReason(externalapi.HoldReasonTemplateUnavailable),
		Buttons: []externalapi.PreviewMessageButton{}, Whatsapp: message,
	}

	for name, tc := range map[string]struct {
		hour       int
		automation int64
		want       externalapi.PathPreviewSend
	}{
		"not held":            {19, fixtures.AutomationChatlineSingleID, sent},
		"held":                {19, fixtures.AutomationChatlineSingleHeldID, held},
		"held, retry now due": {20, fixtures.AutomationChatlineSingleHeldID, held},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatlineAt(t, tc.hour, 30)

			got := previewedSend(t.Context(), t, env.c, chatAutomationID(tc.automation), fixtures.ContactChatlineTessID)

			reads := env.templateReads()
			assert.Equal(t, tc.want, got)
			assert.Empty(t, reads)
		})
	}
}

func TestAPathPreviewOfAHeldStepSkipsAContactWithNoNumber(t *testing.T) {
	env := chatlineAt(t, 20, 30)

	got := previewedSend(t.Context(), t, env.c, chatAutomationID(fixtures.AutomationChatlineSingleHeldID), fixtures.ContactChatlineBobID)

	assert.Equal(t, externalapi.SkippedReasonNoDestination, got.SkippedReason.Or(""))
}

// A Path preview shows each value of a WhatsApp message with its links as written, and stores no short
// link for them, not even for a button on the Tracking host, whose link a send always shortens.
//
// request sequence: the button's URL holds the test Instance's tracking origin, which no fixture can
// name, so the draft is saved first.
func TestAPathPreviewShowsAWhatsAppMessageAndShortensNoLink(t *testing.T) {
	env := chatline(t)
	ctx := t.Context()
	content := springSaleContent()
	content.HeaderMedia = externalapi.NewOptWhatsAppHeaderMedia(externalapi.WhatsAppHeaderMedia{Kind: externalapi.WhatsAppMediaKindImage, URL: "https://cdn.example.com/a.png"})
	content.Body[0].Value = "{{ first_name }}, " + whatsAppOffer
	content.Buttons = []externalapi.WhatsAppButtonValue{
		{Index: 0, URL: env.trackingBase() + "{{1}}", Suffix: whatsAppProduct},
	}
	writer := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ChatlineID,
		apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite, apitokens.ScopeContactsErase, apitokens.ScopeContactsExport,
		apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite, apitokens.ScopeAttentionRead,
		apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite, apitokens.ScopeBroadcastsSend,
		apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite, apitokens.ScopeAutomationsPublish, apitokens.ScopeEventsWrite))
	a := createAutomation(ctx, t, writer, testhelper.ExternalTrigger("cart_preview"), whatsAppStep(content))
	before := env.Unscoped.TrackedLink.Query().IDsX(ctx)

	// test writes: the path preview is the operation under test, and it writes nothing
	got, err := env.c.AutomationPathPreviewsPreview(ctx, &externalapi.PathPreviewInput{
		ContactID: entityIDString(fixtures.ContactChatlineTessID), Version: externalapi.PathPreviewVersionDraft,
	}, externalapi.AutomationPathPreviewsPreviewParams{AutomationID: a.ID})

	require.NoError(t, err)
	require.NotEmpty(t, got.Steps)
	assert.Equal(t, externalapi.NewOptPathPreviewWhatsApp(externalapi.PathPreviewWhatsApp{
		IntegrationID: externalapi.NewOptEntityID(env.first), TemplateName: "spring_sale", TemplateLanguage: "en_US",
		Body: []string{"Tess, " + whatsAppOffer}, Buttons: []string{whatsAppProduct}, HeaderMediaURL: "https://cdn.example.com/a.png",
	}), got.Steps[0].Send.Value.Whatsapp)
	after := env.Unscoped.TrackedLink.Query().IDsX(ctx)
	assert.ElementsMatch(t, before, after)
}

// A step whose number Meta refused shows the message it holds and the number it would go through.
func TestAPathPreviewOfARefusedNumberNamesItsIntegration(t *testing.T) {
	env := chatline(t)

	// test writes: the path preview is the operation under test, and it writes nothing
	got, err := env.c.AutomationPathPreviewsPreview(t.Context(), &externalapi.PathPreviewInput{
		ContactID: entityIDString(fixtures.ContactChatlineTessID), Version: externalapi.PathPreviewVersionDraft,
	}, externalapi.AutomationPathPreviewsPreviewParams{AutomationID: chatAutomationID(fixtures.AutomationChatlineLockedDraftID)})

	require.NoError(t, err)
	require.NotEmpty(t, got.Steps)
	send := got.Steps[0].Send.Value
	assert.Equal(t, externalapi.NewOptHoldReason(externalapi.HoldReasonProviderRefused), send.HoldReason)
	assert.Equal(t, externalapi.NewOptEntityID(entityIDString(fixtures.IntegrationChatlineLockedNumberID)), send.Whatsapp.Value.IntegrationID)
}

// pausedLater is a failed status Meta reports of a message it had taken, for its paused template.
func pausedLater(id string) string {
	return statusWebhook(id, "failed", metaError(metaTemplatePaused, "paused"))
}

func TestAPausedTemplateReportedByAStatusHoldsABroadcast(t *testing.T) {
	env := chatlineAt(t, 19, 30)

	code := env.post(t, pausedLater("wamid.chat-12"))

	assert.Equal(t, http.StatusOK, code)
	holds := env.holdRows(t, templatehold.BroadcastID(fixtures.BroadcastChatlineSendingID))
	assert.Equal(t, []string{"waiting until 20:30"}, holds)
}

// A status of a template the step no longer sends holds nothing.
func TestAPausedTemplateReportedByAStatusHoldsItsAutomationStep(t *testing.T) {
	for name, tc := range map[string]struct {
		message    string
		automation int64
		holds      []string
	}{
		"the step still sends it": {"wamid.chat-14", fixtures.AutomationChatlineSentCurrentID, []string{"step 1 waiting until 20:30"}},
		"the step sends another":  {"wamid.chat-13", fixtures.AutomationChatlineSentOldID, []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatlineAt(t, 19, 30)

			code := env.post(t, pausedLater(tc.message))

			assert.Equal(t, http.StatusOK, code)
			holds := env.holdRows(t, templatehold.AutomationID(tc.automation))
			assert.Equal(t, tc.holds, holds)
		})
	}
}
