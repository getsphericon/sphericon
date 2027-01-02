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
	"github.com/getsphericon/sphericon/ent/automationsteprecord"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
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
	workspace := scoped.New(env.DB, fixtures.AcmeID)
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

// The preview of a Contact's path takes the Branch and the Split its Enrollment then takes. Fixtures:
// Rebuy's AutomationRebuyPreviewParity, an email, a Set field, a Branch and a Split.
func TestExternalPreviewAndEnrollmentTakeTheSameBranchAndSplit(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	reader := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.RebuyID, apitokens.ScopeAutomationsRead, apitokens.ScopeContactsRead))
	contact := int64(fixtures.ContactRebuyNoEmailID)
	form := &externalapi.PathPreviewInput{ContactID: entityIDString(contact), Version: externalapi.PathPreviewVersionLive}
	params := externalapi.AutomationPathPreviewsPreviewParams{AutomationID: entityIDString(fixtures.AutomationRebuyPreviewParityID)}

	preview, err := reader.AutomationPathPreviewsPreview(ctx, form, params)

	require.NoError(t, err)
	previewKinds := lo.Map(preview.Steps, func(step externalapi.PathPreviewStep, _ int) externalapi.AutomationStepKind { return step.Kind })
	require.Equal(t, []externalapi.AutomationStepKind{externalapi.AutomationStepKindEmail, externalapi.AutomationStepKindSetField, externalapi.AutomationStepKindBranch, externalapi.AutomationStepKindSplit}, previewKinds)
	assert.Equal(t, externalapi.NewOptStepID(externalapi.StepID(uuid.MustParse(nestedID))), preview.Steps[2].PathID)
	assert.Equal(t, externalapi.PathPreviewStepBranchOutcomes{vipPathID: externalapi.ConditionTruthFalse, otherwiseID: externalapi.ConditionTruthUnknown}, preview.Steps[2].BranchOutcomes.Or(nil))
	untouched := env.Unscoped.Contact.GetX(ctx, contact)
	assert.Equal(t, "free", untouched.CustomFields["plan"], "previewing Set field does not write its value")

	// The Enrollment of the same Contact, run by the worker, not by a request.
	ws := scoped.New(env.DB, fixtures.RebuyID)
	// Unfenced on purpose: this test rides the rolled-back env, where the real fence's second
	// connection would starve the send's own (see FenceOn); the fence is covered by the fence tests.
	unfenced := func(ctx context.Context, _ *scoped.Scoped, _ int64, effect automations.Effect) error {
		return effect(ctx, nil)
	}
	stepper := automations.NewStepExecution(env.Bus, testhelper.Module[*outboundmessages.Module](env), automations.NewStepEffects(testhelper.Module[*contacts.Module](env), testhelper.Module[*notifies.Module](env), nil), unfenced, time.Now)
	// test writes: the real trigger enters the Contact whose Branch and Split the preview predicts.
	occurrence := testhelper.PublishedAutomationOccurrence(ctx, t, env, ws.WorkspaceID(), automations.OnEventInput{
		ContactID: contact, Event: automations.Event{Action: "preview_parity", OccurredAt: time.Now()},
	})
	// test writes: execute the Trigger whose actual path is compared with the preview.
	require.NoError(t, stepper.OnEvent(ctx, ws, occurrence))
	env.RunQueuedSteps(t, stepper)

	records := env.Unscoped.AutomationStepRecord.Query().
		Where(automationsteprecord.WorkspaceID(fixtures.RebuyID), automationsteprecord.RunIDNEQ(fixtures.AutomationRunRebuyRecordedID)).Order(ent.Asc(automationsteprecord.FieldID)).AllX(ctx)
	walked := lo.Map(preview.Steps, func(step externalapi.PathPreviewStep, _ int) string { return uuid.UUID(step.StepID).String() })
	run := lo.Map(records, func(r *ent.AutomationStepRecord, _ int) string { return r.StepID.String() })
	require.Equal(t, walked, run)
	require.NotNil(t, records[2].PathID)
	require.NotNil(t, records[3].PathID)
	assert.Equal(t, uuid.UUID(preview.Steps[2].PathID.Value).String(), records[2].PathID.String())
	assert.Equal(t, uuid.UUID(preview.Steps[3].PathID.Value).String(), records[3].PathID.String())
	require.NotNil(t, records[1].Effect)
	assert.Equal(t, map[string]any{"value": "silver"}, records[1].Effect.FieldValue)
	outcomes := lo.MapEntries(records[2].PathOutcomes, func(id automationstep.ID, truth conditiontree.Truth) (string, conditiontree.Truth) {
		return id.String(), truth
	})
	assert.Equal(t, map[string]conditiontree.Truth{vipPathID: conditiontree.TruthFalse, otherwiseID: conditiontree.TruthUnknown}, outcomes)
}

// The timeline of an Enrollment shows what its Set field wrote and how its Branch was decided.
// Fixtures: Zed's recorded Enrollment in AutomationRebuyPreviewParity.
func TestExternalTimelineShowsTheWrittenFieldAndTheBranchOutcomes(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.RebuyID, apitokens.ScopeEnrollmentsRead, apitokens.ScopeContactsRead))
	params := externalapi.EnrollmentsTimelineParams{EnrollmentID: entityIDString(fixtures.AutomationRunRebuyRecordedID)}

	got, err := reader.EnrollmentsTimeline(t.Context(), params)

	require.NoError(t, err)
	kinds := lo.Map(got.Timeline, func(step externalapi.EnrollmentTimelineStep, _ int) externalapi.AutomationStepKind { return step.Kind })
	require.Equal(t, []externalapi.AutomationStepKind{externalapi.AutomationStepKindSetField, externalapi.AutomationStepKindBranch}, kinds)
	field := got.Timeline[0].FieldValue.Or(nil)
	value := testhelper.JSONValue[string](t, field["value"])
	assert.Equal(t, "silver", value)
	assert.Equal(t, externalapi.NewOptStepID(externalapi.StepID(uuid.MustParse(nestedID))), got.Timeline[1].PathID)
	assert.Equal(t, externalapi.EnrollmentTimelineStepBranchOutcomes{vipPathID: externalapi.ConditionTruthFalse, otherwiseID: externalapi.ConditionTruthUnknown}, got.Timeline[1].BranchOutcomes.Or(nil))
}
