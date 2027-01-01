package jobs_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The Record opt-out step (ADR 0277), through the jobs that run it, on Acme's Contacts: an Automation
// on `demo.requested` with the Steps given, as the Set field and Notify steps are run.

// optOutStep is a Record opt-out step on the Channel, leaving the source.
func optOutStep(channel channels.Channel, source sendingsource.Source) automationstep.Step {
	return automationstep.New(automationstep.OptOut{Channel: channel, SendingSource: source})
}

// selfOptOutAutomation publishes an Automation of Acme on `demo.requested` whose first step opts out of
// the Automation itself, followed by the steps given.
func selfOptOutAutomation(t *testing.T, env *testhelper.TestEnv, after ...automationstep.Step) int64 {
	t.Helper()
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	// test writes: the Automation under test is made first, since the step names its id
	created, err := m.Create(ctx, s, automations.CreateInput{
		Name: "Self opt-out", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: demoRequested}},
		Steps: new(automationstep.Root(automationstep.New(automationstep.End{}))),
	})
	require.NoError(t, err)
	steps := append([]automationstep.Step{optOutStep(channels.Email, sendingsource.Automation(created.ID))}, after...)
	// test writes: the steps the Automation under test runs, which name its own id
	_, err = m.Update(ctx, s, created.ID, automations.UpdateInput{Steps: new(automationstep.Root(steps...))})
	require.NoError(t, err)
	// test writes: the Publish arms the Automation so that the Event enrolls the Contact
	_, err = m.Publish(ctx, s, created.ID, testhelper.AutomationRevisionIn(ctx, t, s, created.ID))
	require.NoError(t, err)
	return created.ID
}

// A Contact that reaches the step is opted out of its source as an Action, and the Steps after it run
// when the opt-out does not cover this Automation.
func TestARecordOptOutStepOptsTheContactOutOfItsSourceAndTheStepsAfterItRun(t *testing.T) {
	env := testhelper.Setup(t)
	auto := effectAutomation(t, env, "Demo requests",
		optOutStep(channels.Email, sendingsource.Broadcasts()),
		setFieldStep(fixtures.CustomFieldAcmePlanKey, literal("pro")))
	contactID := notifyContact(t, env, "leaver@example.org", "Lena")

	demoRequestedBy(t, env, contactID, nil)

	runID := enrollmentOf(t, env, auto, contactID)
	recorded := actionOptOuts(t, env, contactID)
	assert.Equal(t, []sendingsource.Source{sendingsource.Broadcasts()}, recorded, "the Contact's page says that an Action recorded it")
	outcome := lo.FromPtr(recordOfStep(t, env, runID, 0).Outcome)
	assert.Equal(t, automationstep.OutcomeDone, outcome)
	plan := customFieldOf(t, env, contactID, fixtures.CustomFieldAcmePlanKey)
	assert.Equal(t, "pro", plan, "the next step ran")
	run := env.Unscoped.AutomationRun.GetX(t.Context(), runID)
	assert.Equal(t, runstate.ProgressStateCompleted, run.ProgressState)
}

// A Step that opts out of its own Automation completes and the next Step runs.
func TestARecordOptOutStepOfItsOwnAutomationCompletesAndAdvancesTheEnrollment(t *testing.T) {
	env := testhelper.Setup(t)
	auto := selfOptOutAutomation(t, env, setFieldStep(fixtures.CustomFieldAcmePlanKey, literal("pro")))
	contactID := notifyContact(t, env, "leaver@example.org", "Lena")

	demoRequestedBy(t, env, contactID, nil)

	runID := enrollmentOf(t, env, auto, contactID)
	run := env.Unscoped.AutomationRun.GetX(t.Context(), runID)
	assert.Equal(t, runstate.ProgressStateCompleted, run.ProgressState)
	outcome := lo.FromPtr(recordOfStep(t, env, runID, 0).Outcome)
	assert.Equal(t, automationstep.OutcomeDone, outcome, "the step completes")
	reached := recordStepIDs(stepRecordsOf(t, env, runID))
	first := env.StepIDAt(t, runID, 0)
	second := env.StepIDAt(t, runID, 1)
	assert.Equal(t, []automationstep.ID{first, second}, reached)
	plan := customFieldOf(t, env, contactID, fixtures.CustomFieldAcmePlanKey)
	assert.Equal(t, "pro", plan, "the next Step ran")
	recorded := actionOptOuts(t, env, contactID)
	assert.Equal(t, []sendingsource.Source{sendingsource.Automation(auto)}, recorded)
}

// optedOutByHand records, by hand, that the address opted out of the source before the Contact reaches
// a step that does it again.
func optedOutByHand(t *testing.T, env *testhelper.TestEnv, address string, source sendingsource.Source) {
	t.Helper()
	// test writes: an opt-out that stands before the step runs
	_, err := testhelper.Module[*unsubscriberecording.Hand](env).OptOut(t.Context(), scoped.New(env.DB, fixtures.AcmeID), unsubscriberecording.OptOutInput{
		Channel: channels.Email, Destination: address, Source: source,
	})
	require.NoError(t, err)
}

// A standing opt-out also leaves the Enrollment running.
func TestARecordOptOutStepOfItsOwnAutomationAdvancesWhenTheOptOutAlreadyStood(t *testing.T) {
	env := testhelper.Setup(t)
	auto := selfOptOutAutomation(t, env, setFieldStep(fixtures.CustomFieldAcmePlanKey, literal("pro")))
	contactID := notifyContact(t, env, "leaver@example.org", "Lena")
	optedOutByHand(t, env, "leaver@example.org", sendingsource.Automation(auto))

	demoRequestedBy(t, env, contactID, nil)

	runID := enrollmentOf(t, env, auto, contactID)
	run := env.Unscoped.AutomationRun.GetX(t.Context(), runID)
	assert.Equal(t, runstate.ProgressStateCompleted, run.ProgressState)
	outcome := lo.FromPtr(recordOfStep(t, env, runID, 0).Outcome)
	assert.Equal(t, automationstep.OutcomeDone, outcome)
	plan := customFieldOf(t, env, contactID, fixtures.CustomFieldAcmePlanKey)
	assert.Equal(t, "pro", plan, "the next Step ran")
}

// A Contact with no Destination on the Channel is recorded as skipped with its reason, and moves on.
func TestARecordOptOutStepOfAContactWithNoDestinationIsSkippedAndTheEnrollmentMovesOn(t *testing.T) {
	env := testhelper.Setup(t)
	auto := effectAutomation(t, env, "Demo requests",
		optOutStep(channels.SMS, sendingsource.Everything()),
		setFieldStep(fixtures.CustomFieldAcmePlanKey, literal("pro")))
	contactID := notifyContact(t, env, "leaver@example.org", "Lena")

	demoRequestedBy(t, env, contactID, nil)

	runID := enrollmentOf(t, env, auto, contactID)
	rec := recordOfStep(t, env, runID, 0)
	assert.Equal(t, automationstep.OutcomeSkipped, lo.FromPtr(rec.Outcome))
	assert.Equal(t, automationstep.SkipNoDestination, lo.FromPtr(rec.SkipReason))
	plan := customFieldOf(t, env, contactID, fixtures.CustomFieldAcmePlanKey)
	assert.Equal(t, "pro", plan)
}

// An opt-out a step records publishes `email.unsubscribed` only when it is new: one that already stands
// publishes none, so the step fires a Rule at most once.
func TestARecordOptOutStepPublishesItsEventOnlyWhenTheOptOutIsNew(t *testing.T) {
	env := testhelper.Setup(t)
	effectAutomation(t, env, "Demo requests", optOutStep(channels.Email, sendingsource.Everything()))
	contactID := notifyContact(t, env, "leaver@example.org", "Lena")
	optedOutByHand(t, env, "leaver@example.org", sendingsource.Everything())

	demoRequestedBy(t, env, contactID, nil)

	unsubscribed := testhelper.Queued[*contactevents.EmailUnsubscribed](t, env, systemevent.EmailUnsubscribed)
	emails := lo.Map(unsubscribed, func(e *contactevents.EmailUnsubscribed, _ int) string { return e.Email })
	assert.Equal(t, []string{"leaver@example.org"}, emails, "the one recorded by hand")
}

// A Record opt-out is refused when saved for a source its Channel does not take, or an Automation the
// Workspace does not have.
func TestARecordOptOutStepIsRefusedForASourceTheChannelDoesNotTake(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	create := func(st automationstep.Step) error {
		// test writes: the save under test of an Automation with a Record opt-out
		_, err := m.Create(ctx, s, automations.CreateInput{
			Name: "Opt out", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: demoRequested}},
			Steps: new(automationstep.Root(st)),
		})
		return err
	}

	require.ErrorIs(t, create(optOutStep(channels.SMS, sendingsource.Broadcasts())), automations.ErrInvalidStep, "sms takes everything only")
	require.ErrorIs(t, create(optOutStep(channels.Telegram, sendingsource.Automation(fixtures.AutomationWelcomeSeriesID))), automations.ErrInvalidStep)
	require.ErrorIs(t, create(optOutStep(channels.Email, sendingsource.Source{})), automations.ErrInvalidStep, "a source is named")
	require.ErrorIs(t, create(optOutStep("fax", sendingsource.Everything())), automations.ErrInvalidStep, "the Channel is known")
	require.ErrorIs(t, create(optOutStep(channels.Email, sendingsource.Automation(999999))), automations.ErrInvalidStep, "an Automation the Workspace does not have")
	require.ErrorIs(t, create(optOutStep(channels.Email, sendingsource.Topic(999999))), automations.ErrInvalidStep, "a Topic the Workspace does not have")
	require.ErrorIs(t, create(optOutStep(channels.Email, sendingsource.Topic(fixtures.TopicGlobexID))), automations.ErrInvalidStep, "a Topic of another Workspace")
	require.ErrorIs(t, create(optOutStep(channels.SMS, sendingsource.Topic(fixtures.TopicPromotionsID))), automations.ErrInvalidStep, "sms takes everything only")
	require.NoError(t, create(optOutStep(channels.Email, sendingsource.Topic(fixtures.TopicArchivedID))), "an archived Topic is still a source to leave")
	require.NoError(t, create(optOutStep(channels.Email, sendingsource.Automation(fixtures.AutomationWelcomeSeriesID))))
	require.NoError(t, create(optOutStep(channels.Telegram, sendingsource.Everything())))
}

// A Record opt-out of a Topic is accepted at Publish, and a Contact that reaches the step is opted out
// of the Topic alone.
func TestARecordOptOutStepOfATopicIsPublishedAndOptsTheContactOutOfIt(t *testing.T) {
	env := testhelper.Setup(t)
	promotions := sendingsource.Topic(fixtures.TopicPromotionsID)
	effectAutomation(t, env, "Demo requests", optOutStep(channels.Email, promotions))
	contactID := notifyContact(t, env, "leaver@example.org", "Lena")

	demoRequestedBy(t, env, contactID, nil)

	recorded := actionOptOuts(t, env, contactID)
	assert.Equal(t, []sendingsource.Source{promotions}, recorded)
}
