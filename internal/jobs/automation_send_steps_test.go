package jobs_test

import (
	"fmt"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/tag"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// The send steps of an Automation (ADR 0081): each step sends through the Integration it names, a
// skipped send moves the Enrollment on, and a hold stops only the Enrollments at its steps. The
// fixture Automation emails through the default, waits, emails through the Mailgun relay, then
// applies the tag "walked-past".

// automationReport is the Automation's report, read through /api by the fixture token of the Automation's Workspace.
func automationReport(t *testing.T, env *testhelper.TestEnv, automationID int64) *externalapi.AutomationReport {
	t.Helper()
	ws := env.Unscoped.Automation.GetX(t.Context(), automationID).WorkspaceID
	report, err := env.ExternalWithToken(t, env.ScopedBearerFor(t, ws, apitokens.ScopeAutomationsRead)).AutomationsReport(t.Context(), externalapi.AutomationsReportParams{AutomationID: testhelper.EID[externalapi.EntityID](automationID)})
	require.NoError(t, err)
	return report
}

// stepFigures is the Automation's report of its send steps by Step id, read through /api, as
// stepCounts.
func stepFigures(t *testing.T, env *testhelper.TestEnv, automationID int64) []externalapi.AutomationStepFigures {
	t.Helper()
	return stepCounts(automationReport(t, env, automationID).Steps)
}

// stepCounts is the Step figures without their Revenue per recipient, which these tests do not drive
// and whose credit closes after the send times: what the Steps sent, skipped and wait on.
func stepCounts(figures []externalapi.AutomationStepFigures) []externalapi.AutomationStepFigures {
	return lo.Map(figures, func(f externalapi.AutomationStepFigures, _ int) externalapi.AutomationStepFigures {
		f.RevenuePerRecipient = externalapi.RevenuePerRecipient{}
		return f
	})
}

// versionStepCounts is stepCounts for the Step figures by version.
func versionStepCounts(figures []externalapi.AutomationVersionStepFigures) []externalapi.AutomationVersionStepFigures {
	return lo.Map(figures, func(f externalapi.AutomationVersionStepFigures, _ int) externalapi.AutomationVersionStepFigures {
		f.RevenuePerRecipient = externalapi.RevenuePerRecipient{}
		return f
	})
}

// sendStep is an email Step's figures as the report gives them: no delivery or engagement observed,
// none waiting, every Skipped reason at zero but the ones skipped names, no click, and Acme's one
// Result, whose run over the past the fixtures hold, with nothing after these messages.
func sendStep(stepID externalapi.StepID, sent int32, skipped map[externalapi.SkippedReason]int32) externalapi.AutomationStepFigures {
	noOpens := externalapi.OpenCount{Confidence: externalapi.FigureConfidenceLow}
	return externalapi.AutomationStepFigures{
		StepID: stepID, Sent: sent, Skipped: lo.Sum(lo.Values(skipped)),
		Figures: externalapi.AutomationChannelFigures{OneOf: externalapi.NewAutomationEmailFiguresAutomationChannelFiguresSum(externalapi.AutomationEmailFigures{
			Channel: externalapi.AutomationEmailFiguresChannelEmail, Opens: noOpens, MachineOpens: noOpens,
		})},
		SkippedByReason: lo.Map(externalapi.SkippedReason("").AllValues(), func(r externalapi.SkippedReason, _ int) externalapi.SkippedReasonCount {
			return externalapi.SkippedReasonCount{Reason: r, Count: skipped[r]}
		}),
		WaitingByCause: lo.Map(externalapi.DeferralCause("").AllValues(), func(c externalapi.DeferralCause, _ int) externalapi.DeferralCauseCount {
			return externalapi.DeferralCauseCount{Cause: c}
		}),
		WorkspaceResults: []externalapi.WorkspaceResultNamedFigure{{
			ResultID: testhelper.EID[externalapi.EntityID](fixtures.WorkspaceResultAcmeID), Name: "Demo booked",
			Counting: externalapi.NewNilFloat32(0),
		}},
	}
}

// versionSendStep is sendStep for one version's send Step.
func versionSendStep(version int32, stepID externalapi.StepID, sent int32, skipped map[externalapi.SkippedReason]int32) externalapi.AutomationVersionStepFigures {
	f := sendStep(stepID, sent, skipped)
	return externalapi.AutomationVersionStepFigures{
		Version: version, StepID: f.StepID, Figures: f.Figures, Sent: f.Sent, Skipped: f.Skipped,
		SkippedByReason: f.SkippedByReason, WaitingByCause: f.WaitingByCause, WorkspaceResults: f.WorkspaceResults,
	}
}

// The ids of the fixture Automation "Jobs emails then tag"'s two email steps, at positions 0 and 2.
var (
	firstEmailStepID  = automationstep.MustParseID("11bbd2a8-1c74-5ea8-8d63-b2bb27f4f0c6")
	secondEmailStepID = automationstep.MustParseID("5c33d45c-1063-576c-b4d6-673ee91ac7f2")
)

// tagNames is the names of the Contact's Tags, in name order.
func tagNames(t *testing.T, env *testhelper.TestEnv, contactID int64) []string {
	t.Helper()
	names, err := env.Unscoped.Tag.Query().
		Where(tag.HasContactsWith(contact.ID(contactID))).
		Order(ent.Asc(tag.FieldName)).
		Select(tag.FieldName).
		Strings(t.Context())
	require.NoError(t, err)
	return names
}

// A Contact who cannot be emailed walks past both email steps to the tag step and completes: the
// skips do not end the sequence, and the report counts one skip at each email step.
func TestASkippedEmailMovesTheEnrollmentOnToTheStepsAfterIt(t *testing.T) {
	cannotBeEmailed := map[string]struct {
		runID, contactID int64
		reason           externalapi.SkippedReason
	}{
		"no email address":        {fixtures.AutomationRunJobsEmailsThenTagNoEmailID, fixtures.ContactJobsNoEmailID, externalapi.SkippedReasonNoDestination},
		"suppressed":              {fixtures.AutomationRunJobsEmailsThenTagComplainedID, fixtures.ContactComplainedID, externalapi.SkippedReasonSuppressed},
		"unsubscribed everything": {fixtures.AutomationRunJobsEmailsThenTagUnsubscribedEverythingID, fixtures.ContactUnsubscribedEverythingID, externalapi.SkippedReasonUnsubscribedEverything},
	}
	for name, enrolled := range cannotBeEmailed {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			runID, contactID := enrolled.runID, enrolled.contactID
			queueStep(t, env, runID)
			fs := newMailbox()

			env.RunQueuedSteps(t, stepperOf(env, resolvingTo(fs.sender)))

			assert.Empty(t, fs.sent(), "no email goes out")
			assert.Equal(t, runstate.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(t.Context(), runID).ProgressState, "the skips do not end the Enrollment")
			tags := tagNames(t, env, contactID)
			assert.Contains(t, tags, "walked-past", "the step after the emails ran")
			skipped := map[externalapi.SkippedReason]int32{enrolled.reason: 1}
			figures := stepFigures(t, env, fixtures.AutomationJobsEmailsThenTagID)
			assert.Equal(t, []externalapi.AutomationStepFigures{sendStep(externalapi.StepID(firstEmailStepID), 0, skipped), sendStep(externalapi.StepID(secondEmailStepID), 0, skipped)}, figures)
		})
	}
}

// A send Step the Enrollment moved on from without sending records that it was skipped, and why
// (ADR 0124); the Steps it did run record that they were done.
func TestASkippedEmailStepRecordsWhy(t *testing.T) {
	cannotBeEmailed := map[string]struct {
		runID int64
		why   skipreason.Reason
	}{
		"no email address":        {fixtures.AutomationRunJobsEmailsThenTagNoEmailID, skipreason.NoDestination},
		"suppressed":              {fixtures.AutomationRunJobsEmailsThenTagComplainedID, skipreason.Suppressed},
		"unsubscribed everything": {fixtures.AutomationRunJobsEmailsThenTagUnsubscribedEverythingID, skipreason.UnsubscribedEverything},
	}
	for name, enrolled := range cannotBeEmailed {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			queueStep(t, env, enrolled.runID)

			env.RunQueuedSteps(t, stepperOf(env, resolvingTo(acceptingSender())))

			records := stepRecordsOf(t, env, enrolled.runID)
			assert.Equal(t, []automationstep.Outcome{automationstep.OutcomeSkipped, automationstep.OutcomeDone, automationstep.OutcomeSkipped, automationstep.OutcomeDone},
				lo.Map(records, func(r *ent.AutomationStepRecord, _ int) automationstep.Outcome { return lo.FromPtr(r.Outcome) }))
			assert.Equal(t, []string{string(enrolled.why), "", string(enrolled.why), ""},
				lo.Map(records, func(r *ent.AutomationStepRecord, _ int) string { return string(lo.FromPtr(r.SkipReason)) }))
		})
	}
}

// controlledSender sends as Controlled's Sending domain, as newMailbox does as Acme's.
func controlledSender() *mailbox {
	box := newMailbox()
	box.sender.DefaultFromFunc = func() (emailaddress.Address, string) {
		return "hello@" + fixtures.SendingDomainControlledDomain, "Controlled"
	}
	return box
}

// An Enrollment of a Contact in the Control group (ADR 0163) skips its sends with control_group and
// goes on to the Steps after them, as past any Skipped send. Controlled's open period draws its
// Member into the group.
func TestAnEnrollmentInTheControlGroupSkipsItsSendsAndGoesOn(t *testing.T) {
	env := testhelper.Setup(t)
	runID := int64(fixtures.AutomationRunControlledEmailsThenTagMemberID)
	queueStep(t, env, runID)
	fs := controlledSender()

	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(fs.sender)))

	assert.Empty(t, fs.sent(), "no email goes out")
	assert.Equal(t, runstate.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(t.Context(), runID).ProgressState)
	tags := tagNames(t, env, fixtures.ContactControlledMemberID)
	assert.Contains(t, tags, "walked-past", "the step after the emails ran")
	records := stepRecordsOf(t, env, runID)
	assert.Equal(t, []automationstep.SkipReason{automationstep.SkipControlGroup, "", automationstep.SkipControlGroup, ""},
		lo.Map(records, func(r *ent.AutomationStepRecord, _ int) automationstep.SkipReason { return lo.FromPtr(r.SkipReason) }))
}

// Each email step sends through the Integration it names: the first through the Workspace default,
// the second through the Mailgun relay.
func TestEachEmailStepSendsThroughItsOwnIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	runID := int64(fixtures.AutomationRunJobsEmailsThenTagAliceID)
	queueStep(t, env, runID)
	fs := newMailbox()
	var through []int64

	env.RunQueuedSteps(t, stepperOf(env, recordingSenders(fs, &through)))

	assert.Equal(t, []string{"First", "Second"}, subjectsOf(fs))
	assert.Equal(t, []int64{fixtures.IntegrationAcmeDefaultID, fixtures.IntegrationAcmeMailgunID}, through)
	assert.Equal(t, runstate.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(t.Context(), runID).ProgressState)
	figures := stepFigures(t, env, fixtures.AutomationJobsEmailsThenTagID)
	assert.Equal(t, []externalapi.AutomationStepFigures{sendStep(externalapi.StepID(firstEmailStepID), 1, nil), sendStep(externalapi.StepID(secondEmailStepID), 1, nil)}, figures)
}

// A held Integration stops only the Enrollments at the steps that send through it: the step
// through the default sends, and the Enrollment then waits at the step through the relay that
// cannot send, asking again later, neither moved on nor ended, and nothing falls back to the
// default.
func TestAHeldIntegrationStopsOnlyTheStepsThatSendThroughIt(t *testing.T) {
	// Gone's two relays: one fixture holds disabled and one archived, each with an Automation through it.
	unusable := map[string]int64{
		"disabled": fixtures.AutomationRunGoneRelayDisabledAliceID,
		"archived": fixtures.AutomationRunGoneRelayArchivedAliceID,
	}
	for name, runID := range unusable {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ctx := t.Context()
			queueStep(t, env, runID)
			fs := newMailbox()
			var through []int64
			mod := stepperOf(env, recordingSenders(fs, &through))

			stepped := env.RunNextStep(t, mod) // the email through the default
			require.True(t, stepped)
			stepped = env.RunNextStep(t, mod) // the wait
			require.True(t, stepped)
			stepped = env.RunNextStep(t, mod) // the email through the relay
			require.True(t, stepped)

			assert.Equal(t, []string{"First"}, subjectsOf(fs), "the default's step sent")
			assert.Equal(t, []int64{fixtures.IntegrationGoneDefaultID}, through, "nothing fell back to the default")
			run := env.Unscoped.AutomationRun.GetX(ctx, runID)
			assert.Equal(t, runstate.ProgressStateActive, run.ProgressState)
			heldStep := env.StepIDAt(t, runID, 2)
			assert.Equal(t, heldStep, lo.FromPtr(run.CurrentStepID), "the Enrollment waits at the held step")
			heldJob := stepJob(t, env, runID, 2)
			queued := queuedSteps(t, env)
			assert.Equal(t, []map[string]any{heldJob}, queued, "the held step is asked again later")
			tags := tagNames(t, env, fixtures.ContactGoneAliceID)
			assert.NotContains(t, tags, "walked-past")
		})
	}
}

// editableEmailStepID is the id of the email step of the fixture Automation "Jobs editable", which
// its version 1 holds after a wait.
var editableEmailStepID = automationstep.MustParseID("e8ca8a35-46c4-53e4-bc98-00181ff0a38d")

// A send Step keeps its figures and its messages' keys when a new version inserts a Step above it
// (ADR 0122): the report sums what both versions' Enrollments sent at the Step by its id, and
// shows each version's share, and each message's key names the Step by its id, not its place.
func TestASendStepKeepsItsFiguresAndKeysWhenAStepIsInsertedAboveIt(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := scoped.New(env.DB, fixtures.AcmeID)
	mod := testhelper.Module[*automations.Module](env)
	stepper := stepperOf(env, resolvingTo(acceptingSender()))
	early := int64(fixtures.AutomationRunPublishEditableBobID) // Bob's Enrollment, past its wait, stands on the email step
	queueStep(t, env, early)
	env.RunQueuedSteps(t, stepper)
	// Version 2 inserts a wait above the email, which keeps its id.
	// test writes: the edit saves the draft, version 2, whose wait above the email the Publish below makes live
	_, err := mod.Update(ctx, acme, fixtures.AutomationJobsEditableID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(ctx, t, acme, fixtures.AutomationJobsEditableID)), Steps: new(automationstep.Root(
		automationstep.New(automationstep.Wait{Seconds: 60}),
		automationstep.New(automationstep.Wait{Seconds: 1}),
		automationstep.Step{ID: editableEmailStepID, Payload: automationstep.Email{Subject: "Old steps", Doc: paragraphDoc("old")}},
	))})
	require.NoError(t, err)
	// test writes: publishing version 2, which inserts a wait above the email, is the operation under test: figures and message keys must stay by the step's id across both versions
	_, err = mod.Publish(ctx, acme, fixtures.AutomationJobsEditableID, testhelper.AutomationRevisionIn(ctx, t, acme, fixtures.AutomationJobsEditableID))
	require.NoError(t, err)
	late := enrollVia(t, env, fixtures.AutomationJobsEditableID, fixtures.ContactCarolID)

	env.RunQueuedSteps(t, stepper)

	report := automationReport(t, env, fixtures.AutomationJobsEditableID)
	assert.Equal(t, []externalapi.AutomationStepFigures{sendStep(externalapi.StepID(editableEmailStepID), 2, nil)}, stepCounts(report.Steps))
	assert.Equal(t, []externalapi.AutomationVersionStepFigures{
		versionSendStep(1, externalapi.StepID(editableEmailStepID), 1, nil),
		versionSendStep(2, externalapi.StepID(editableEmailStepID), 1, nil),
	}, versionStepCounts(report.VersionSteps))
	keys := env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.AutomationRunIDIn(early, late)).
		Order(ent.Asc(outboundmessage.FieldID)).
		Select(outboundmessage.FieldIdempotencyKey).
		StringsX(ctx)
	assert.Equal(t, []string{
		fmt.Sprintf("automation:%d:%s", early, editableEmailStepID),
		fmt.Sprintf("automation:%d:%s", late, editableEmailStepID),
	}, keys)
}
