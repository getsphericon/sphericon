package external_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
	"uuid"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

func TestExternalPathPreviewShowsTheSendEligibilityVerdict(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeContactsRead)

	got, err := reader.AutomationPathPreviewsPreview(t.Context(), &externalapi.PathPreviewInput{
		ContactID: entityIDString(fixtures.ContactUnsubscribedEverythingID),
		Version:   externalapi.PathPreviewVersionLive,
	}, externalapi.AutomationPathPreviewsPreviewParams{AutomationID: entityIDString(fixtures.AutomationJobsEmailsThenTagID)})

	require.NoError(t, err)
	require.NotEmpty(t, got.Steps)
	send, ok := got.Steps[0].Send.Get()
	require.True(t, ok)
	assert.Equal(t, externalapi.PreviewSendVerdictSkipped, send.Verdict)
	assert.Equal(t, externalapi.SkippedReasonUnsubscribedEverything, send.SkippedReason.Or(""))
	assert.Equal(t, "First", send.Subject.Or(""))
}

func TestExternalPathPreviewMakesNoHTTPCallAndWritesNothing(t *testing.T) {
	var calls atomic.Int32
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(receiver.Close)
	env := testhelper.Setup(t, testhelper.WithWebhookReceiver(receiver.URL))
	reader := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeContactsRead)
	ctx := t.Context()
	workspace := env.DB.Scoped(fixtures.AcmeID)
	runsOfContact := workspace.AutomationRun().Query().Where(automationrun.AutomationID(fixtures.AutomationNotifySlackID), automationrun.ContactID(fixtures.ContactAliceID))
	messagesOfContact := workspace.OutboundMessage().Query().Where(outboundmessage.ContactID(fixtures.ContactAliceID))
	eventsOfContact := workspace.Event().Query().Where(event.ContactID(fixtures.ContactAliceID))
	runs, err := runsOfContact.Clone().IDs(ctx)
	require.NoError(t, err)
	messages, err := messagesOfContact.Clone().IDs(ctx)
	require.NoError(t, err)
	events, err := eventsOfContact.Clone().IDs(ctx)
	require.NoError(t, err)

	got, err := reader.AutomationPathPreviewsPreview(ctx, &externalapi.PathPreviewInput{
		ContactID: entityIDString(fixtures.ContactAliceID),
		Version:   externalapi.PathPreviewVersionLive,
	}, externalapi.AutomationPathPreviewsPreviewParams{AutomationID: entityIDString(fixtures.AutomationNotifySlackID)})
	require.NoError(t, err)
	httpStep, found := lo.Find(got.Steps, func(step externalapi.PathPreviewStep) bool { return step.Kind == externalapi.AutomationStepKindHTTP })
	require.True(t, found)
	assert.Equal(t, "hooks.slack.com", httpStep.HTTPHost.Or(""))

	afterRuns, err := runsOfContact.Clone().IDs(ctx)
	require.NoError(t, err)
	afterMessages, err := messagesOfContact.Clone().IDs(ctx)
	require.NoError(t, err)
	afterEvents, err := eventsOfContact.Clone().IDs(ctx)
	require.NoError(t, err)
	assert.ElementsMatch(t, runs, afterRuns)
	assert.ElementsMatch(t, messages, afterMessages)
	assert.ElementsMatch(t, events, afterEvents)
	observedCalls := calls.Load()
	assert.Zero(t, observedCalls)
}

func TestExternalDraftPreviewAndEnrollmentTakeTheSameBranchAndSplit(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	writer := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite, apitokens.ScopeAutomationsPublish)
	reader := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeContactsRead)
	emailID := uuid.MustParse(variantStep)
	unknownPath := uuid.MustParse(nestedID)
	opened := testhelper.JSONOf(t, &externalapi.StepMessageLeafInput{
		Kind: externalapi.StepMessageLeafInputKindStepMessage, Step: externalapi.StepID(emailID), Engagement: externalapi.MessageEngagementOpened,
	})
	branch := externalapi.BranchStepInput{
		Type: externalapi.BranchStepInputTypeBranch,
		Paths: []externalapi.BranchPathInput{
			{ID: stepID(vipPathID), Condition: testhelper.ConditionInput[externalapi.BranchConditionInput](t, freePlanCondition), Steps: []externalapi.PathStepInput{}},
			{ID: stepID(otherwiseID), Condition: testhelper.ConditionInput[externalapi.BranchConditionInput](t, testhelper.GroupOf(t, conditiontree.And, opened)), Steps: []externalapi.PathStepInput{}},
		},
		Otherwise: externalapi.AutomationPathInput{Steps: []externalapi.AutomationStepInput{}},
		Unknown: externalapi.NewOptAutomationPathInput(externalapi.AutomationPathInput{
			ID: externalapi.NewOptStepID(externalapi.StepID(unknownPath)), Steps: []externalapi.AutomationStepInput{},
		}),
	}
	split := externalapi.SplitStepInput{
		Type:  externalapi.SplitStepInputTypeSplit,
		Paths: []externalapi.SplitPathInput{splitPath(50), splitPath(50)},
	}
	// test writes: the previewed draft will be published and run to compare its decisions with a real Enrollment.
	draft, err := writer.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{
		Name:       "Preview compared with an Enrollment",
		PublicName: externalapi.NewOptName("Preview parity"),
		Trigger:    testhelper.ExternalTrigger("preview_parity"),
		Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(
			externalapi.EmailStepInput{ID: externalapi.NewOptStepID(externalapi.StepID(emailID)), Subject: "Hello", Doc: testhelper.ExternalBlocks(t, testhelper.ParagraphBlocks("Hello"))},
			externalapi.SetFieldStepInput{
				Field: "plan",
				Value: externalapi.SetFieldStepValueInput{
					OneOf: externalapi.NewSetFieldLiteralInputSetFieldStepValueInputSum(externalapi.SetFieldLiteralInput{
						Kind: externalapi.SetFieldLiteralInputKindLiteral, Value: []byte(`"silver"`),
					}),
				},
			},
			branch, split,
		)),
	}, externalapi.AutomationsCreateParams{})
	require.NoError(t, err)
	id := draft.Response.ID
	contact := int64(fixtures.ContactUnsubscribedEverythingID)
	preview, err := reader.AutomationPathPreviewsPreview(ctx, &externalapi.PathPreviewInput{
		ContactID: entityIDString(contact), Version: externalapi.PathPreviewVersionDraft,
	}, externalapi.AutomationPathPreviewsPreviewParams{AutomationID: id})
	require.NoError(t, err)
	previewKinds := lo.Map(preview.Steps, func(step externalapi.PathPreviewStep, _ int) externalapi.AutomationStepKind { return step.Kind })
	require.Equal(t, []externalapi.AutomationStepKind{externalapi.AutomationStepKindEmail, externalapi.AutomationStepKindSetField, externalapi.AutomationStepKindBranch, externalapi.AutomationStepKindSplit}, previewKinds)

	ws := env.DB.Scoped(fixtures.AcmeID)
	before, err := ws.Contact().Get(ctx, contact)
	require.NoError(t, err)
	plan := before.CustomFields["plan"]
	assert.Equal(t, "free", plan, "previewing Set field does not write its value")

	// test writes: publish and execute the same version to observe the real Branch and Split.
	_, err = writer.AutomationsPublish(ctx, externalapi.AutomationsPublishParams{
		AutomationID: id, IfMatch: testhelper.ETag(env.AutomationRevision(ctx, t, testhelper.Key(id))),
	})
	require.NoError(t, err)
	// Unfenced on purpose: this test rides the rolled-back env, where the real fence's second
	// connection would starve the send's own (see FenceOn); the fence is covered by the fence tests.
	unfenced := func(ctx context.Context, _ *ent.Scoped, _ int64, effect automations.Effect) error {
		return effect(ctx, nil)
	}
	stepper := automations.NewStepExecution(env.Bus, testhelper.Module[*outboundmessages.Module](env), automations.NewStepEffects(testhelper.Module[*contacts.Module](env), testhelper.Module[*notifies.Module](env), nil), unfenced, time.Now)
	// test writes: the real trigger enters the Contact whose Branch and Split the preview predicts.
	occurrence := testhelper.PublishedAutomationOccurrence(t.Context(), t, env, ws.WorkspaceID(), automations.OnEventInput{
		ContactID: contact, Event: automations.Event{Action: "preview_parity", OccurredAt: time.Now()},
	})
	// test writes: execute the Trigger whose actual path is compared with the preview.
	require.NoError(t, stepper.OnEvent(ctx, ws, occurrence))
	env.RunQueuedSteps(t, stepper)

	enrollments := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead)
	runs, err := enrollments.EnrollmentsList(ctx, externalapi.EnrollmentsListParams{AutomationID: id})
	require.NoError(t, err)
	run, found := lo.Find(runs.Items, func(run externalapi.EnrollmentResource) bool { return run.ContactID == entityIDString(contact) })
	require.True(t, found)
	record, err := enrollments.EnrollmentsTimeline(ctx, externalapi.EnrollmentsTimelineParams{EnrollmentID: run.ID})
	require.NoError(t, err)
	timeline := record.Timeline
	actualKinds := lo.Map(timeline, func(step externalapi.EnrollmentTimelineStep, _ int) externalapi.AutomationStepKind { return step.Kind })
	require.Equal(t, previewKinds, actualKinds)
	assert.Equal(t, externalapi.NewOptStepID(externalapi.StepID(unknownPath)), timeline[2].PathID)
	assert.Equal(t, externalapi.EnrollmentTimelineStepBranchOutcomes{vipPathID: externalapi.ConditionTruthFalse, otherwiseID: externalapi.ConditionTruthUnknown}, timeline[2].BranchOutcomes.Or(nil))
	assert.Equal(t, map[string]externalapi.ConditionTruth(timeline[2].BranchOutcomes.Or(nil)), map[string]externalapi.ConditionTruth(preview.Steps[2].BranchOutcomes.Or(nil)))
	assert.Equal(t, timeline[2].PathID, preview.Steps[2].PathID)
	require.True(t, timeline[3].PathID.Set)
	assert.Equal(t, timeline[3].PathID, preview.Steps[3].PathID)
	field := timeline[1].FieldValue.Or(nil)
	assert.JSONEq(t, `"silver"`, string(field["value"]))
}
