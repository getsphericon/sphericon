package jobs_test

import (
	"errors"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/usecase/customfieldretyping"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
	"github.com/getsphericon/sphericon/internal/vocabulary/datetrigger"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
)

// The Set field and Notify steps (ADR 0125), through the jobs that run them, on Acme's Contacts: an
// Automation on `demo.requested` with the Steps given, published through the module that owns it.

const demoRequested = "demo.requested"

// setFieldStep is a Set field step on the Custom field key.
func setFieldStep(key string, value ruleaction.Value) automationstep.Step {
	return automationstep.New(automationstep.SetField{Field: key, Value: value})
}

func notifyStep(members []int64, text string) automationstep.Step {
	return automationstep.New(automationstep.Notify{MembershipIDs: members, Text: text})
}

// effectAutomation publishes an Automation of Acme named name on `demo.requested` with the steps,
// and returns its id.
func effectAutomation(t *testing.T, env *testhelper.TestEnv, name string, steps ...automationstep.Step) int64 {
	t.Helper()
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	// test writes: the Automation under test is made and published through the module that owns it
	created, err := m.Create(ctx, s, automations.CreateInput{
		Name: name, Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: demoRequested}},
		Steps: new(automationstep.Root(steps...)),
	})
	require.NoError(t, err)
	// test writes: the Publish arms the Automation so that the Event enrolls the Contact
	_, err = m.Publish(ctx, s, created.ID, testhelper.AutomationRevisionIn(ctx, t, s, created.ID))
	require.NoError(t, err)
	return created.ID
}

// demoRequestedBy records `demo.requested` for the Contact and runs the jobs it queues.
func demoRequestedBy(t *testing.T, env *testhelper.TestEnv, contactID int64, properties map[string]any) {
	t.Helper()
	publishIn(t.Context(), t, env, &events.CollectedEvent{
		WorkspaceID: fixtures.AcmeID, ContactID: contactID, Action: demoRequested, Properties: properties,
	})
	// the Automations' own jobs only: the Workspace's webhooks and the mail are not the point here
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{}, automations.RunStepArgs{})
}

// customFieldOf is what the Contact's Custom field key holds.
func customFieldOf(t *testing.T, env *testhelper.TestEnv, contactID int64, key string) any {
	t.Helper()
	c, err := testhelper.Module[*contacts.Module](env).Get(t.Context(), scoped.New(env.DB, fixtures.AcmeID), contactID)
	require.NoError(t, err)
	return c.CustomFields[key]
}

// recordOfStep is the Step record of the Enrollment's Step at position pos of the root path.
func recordOfStep(t *testing.T, env *testhelper.TestEnv, runID int64, pos int) *ent.AutomationStepRecord {
	t.Helper()
	return recordOf(t, env, runID, env.StepIDAt(t, runID, pos))
}

// fieldChangesOf are the `contact.field_changed` Events the Contact has, by the key each changed.
func fieldChangesOf(t *testing.T, env *testhelper.TestEnv, contactID int64) []any {
	t.Helper()
	rows := env.Unscoped.Event.Query().Where(event.ContactID(contactID), event.Action("contact.field_changed")).AllX(t.Context())
	return lo.Map(rows, func(e *ent.Event, _ int) any { return e.Properties["customFieldKey"] })
}

// A recorded `demo.requested` with `plan: "pro"` enters an Automation that sets `plan` from `event`
// and notifies the Workspace's owner: the Contact's plan reads `pro`, and the owner's Notice comes
// from the System sender, naming the Automation and linking to the Contact.
func TestASetFieldStepAndANotifyStepWriteWhatTheEventSaidAndTellTheOwner(t *testing.T) {
	env := testhelper.Setup(t)
	auto := effectAutomation(t, env, "Demo requests",
		setFieldStep(fixtures.CustomFieldAcmePlanKey, fromEvent("plan")),
		notifyStep(notifyMembers[:1], "Plan: {{ event.properties.plan }}"))
	contactID := notifyContact(t, env, "lead@example.org", "Lena")

	demoRequestedBy(t, env, contactID, map[string]any{"plan": "pro"})

	runID := enrollmentOf(t, env, auto, contactID)
	got1 := customFieldOf(t, env, contactID, fixtures.CustomFieldAcmePlanKey)
	assert.Equal(t, "pro", got1)
	got2 := lo.FromPtr(recordOfStep(t, env, runID, 0).Outcome)
	assert.Equal(t, automationstep.OutcomeDone, got2)
	got3 := lo.FromPtr(recordOfStep(t, env, runID, 1).Outcome)
	assert.Equal(t, automationstep.OutcomeDone, got3)
	assert.Equal(t, runstate.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(t.Context(), runID).ProgressState)
	got := env.SystemMail.To(ownerAddress)
	require.NotEmpty(t, got)
	assert.True(t, got[0].Unsigned, "from the System sender")
	assert.Contains(t, got[0].Subject, "Demo requests")
	assert.Contains(t, got[0].Text, "Plan: pro")
	testhelper.TextLinkTo(t, got[0].Text, pagelinks.WorkspacesWorkspaceIdContactsContactId(testhelper.ID(fixtures.AcmeID), testhelper.ID(contactID)))
}

// A literal sets the field and records contact.field_changed; the same value again records none; a
// clear removes the field.
func TestASetFieldStepWritesALiteralOnceAndAClearRemovesIt(t *testing.T) {
	env := testhelper.Setup(t)
	effectAutomation(t, env, "Literal",
		setFieldStep(fixtures.CustomFieldAcmePlanKey, literal("pro")),
		setFieldStep(fixtures.CustomFieldAcmePlanKey, literal("pro")))
	contactID := notifyContact(t, env, "lead@example.org", "Lena")

	demoRequestedBy(t, env, contactID, nil)

	got4 := customFieldOf(t, env, contactID, fixtures.CustomFieldAcmePlanKey)
	assert.Equal(t, "pro", got4)
	got5 := fieldChangesOf(t, env, contactID)
	assert.Equal(t, []any{fixtures.CustomFieldAcmePlanKey}, got5, "the second write changed nothing")

	effectAutomation(t, env, "Clear", setFieldStep(fixtures.CustomFieldAcmePlanKey, ruleaction.Value{Kind: ruleaction.Clear}))
	demoRequestedBy(t, env, contactID, nil)
	got6 := customFieldOf(t, env, contactID, fixtures.CustomFieldAcmePlanKey)
	assert.Nil(t, got6)
}

// A property the Event lacks and a value the field's type does not read are skipped with their
// reasons, and the Enrollment goes on to the Step after.
func TestASetFieldStepWithNoPropertyOrAMismatchedValueIsSkippedAndTheEnrollmentGoesOn(t *testing.T) {
	env := testhelper.Setup(t)
	auto := effectAutomation(t, env, "Skips",
		setFieldStep(fixtures.CustomFieldAcmePlanKey, fromEvent("missing")),
		setFieldStep("courses_completed", fromEvent("count")),
		setFieldStep(fixtures.CustomFieldAcmePlanKey, literal("kept")))
	contactID := notifyContact(t, env, "lead@example.org", "Lena")

	demoRequestedBy(t, env, contactID, map[string]any{"count": "42"})

	runID := enrollmentOf(t, env, auto, contactID)
	first, second := recordOfStep(t, env, runID, 0), recordOfStep(t, env, runID, 1)
	assert.Equal(t, automationstep.OutcomeSkipped, lo.FromPtr(first.Outcome))
	assert.Equal(t, automationstep.SkipNoProperty, lo.FromPtr(first.SkipReason))
	assert.Equal(t, automationstep.SkipTypeMismatch, lo.FromPtr(second.SkipReason))
	got7 := customFieldOf(t, env, contactID, fixtures.CustomFieldAcmePlanKey)
	assert.Equal(t, "kept", got7, "the Enrollment went on")
	assert.Equal(t, runstate.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(t.Context(), runID).ProgressState)
}

// overBudgetText loops over an Event's list inside a loop over it: it parses, and renders nothing
// while the list is empty, but passes the render's budget with no list longer than about seventy.
const overBudgetText = "{% for a in event.properties.list %}{% for b in event.properties.list %}x{% endfor %}{% endfor %}"

// A Notify whose text goes past the render's budget with this Contact's data is skipped with
// `render_failed`, never failed, and the Enrollment goes on: missing data never fails a flow.
func TestANotifyStepWhoseTextCannotBeRenderedWithTheContactsDataIsSkippedAndTheEnrollmentGoesOn(t *testing.T) {
	env := testhelper.Setup(t)
	auto := effectAutomation(t, env, "Too much", notifyStep(notifyMembers[:1], overBudgetText),
		setFieldStep(fixtures.CustomFieldAcmePlanKey, literal("kept")))
	contactID := notifyContact(t, env, "lead@example.org", "Lena")

	demoRequestedBy(t, env, contactID, map[string]any{"list": lo.Times(80, func(i int) any { return i })})

	runID := enrollmentOf(t, env, auto, contactID)
	record := recordOfStep(t, env, runID, 0)
	assert.Equal(t, automationstep.OutcomeSkipped, lo.FromPtr(record.Outcome))
	assert.Equal(t, automationstep.SkipRenderFailed, lo.FromPtr(record.SkipReason))
	plan := customFieldOf(t, env, contactID, fixtures.CustomFieldAcmePlanKey)
	assert.Equal(t, "kept", plan, "the Enrollment went on")
	assert.Equal(t, runstate.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(t.Context(), runID).ProgressState)
	assert.Empty(t, env.SystemMail.Messages(), "no Notice went out")
}

// A Step job run twice writes once and notifies once.
func TestAStepJobRunTwiceWritesAndNotifiesOnce(t *testing.T) {
	env := testhelper.Setup(t)
	auto := effectAutomation(t, env, "Twice",
		setFieldStep(fixtures.CustomFieldAcmePlanKey, literal("pro")),
		notifyStep(notifyMembers[:1], "hello"))
	contactID := notifyContact(t, env, "lead@example.org", "Lena")
	demoRequestedBy(t, env, contactID, nil)
	runID := enrollmentOf(t, env, auto, contactID)

	for pos := range 2 {
		// test writes: the repeated execution of the Step is the operation under test: it must do nothing new
		err := testhelper.Module[*automations.StepExecution](env).Step(t.Context(), scoped.New(env.DB, fixtures.AcmeID), runID, env.StepIDAt(t, runID, pos))
		require.NoError(t, err)
	}
	env.PerformEnqueuedJobs(t, automations.RunStepArgs{})

	assert.Equal(t, []string{ownerAddress}, recipients(env))
	got8 := fieldChangesOf(t, env, contactID)
	assert.Equal(t, []any{fixtures.CustomFieldAcmePlanKey}, got8)
}

// A Notify mails each chosen Member one Notice, and a Notice queued goes out though the Enrollment
// ends right after the Step.
func TestANotifyStepMailsEachMemberAndTheNoticeGoesOutAfterAnEnd(t *testing.T) {
	env := testhelper.Setup(t)
	effectAutomation(t, env, "Hand-off", notifyStep(notifyMembers, "hello"), automationstep.New(automationstep.End{}))
	contactID := notifyContact(t, env, "lead@example.org", "Lena")

	demoRequestedBy(t, env, contactID, nil)

	assert.ElementsMatch(t, []string{ownerAddress, adminAddress}, recipients(env))
}

// A Notice that cannot be delivered is the mail job's to retry: the Enrollment completes and the
// Step is done, whatever the System sender did.
func TestANotifyStepWhoseNoticeFailsToDeliverLeavesTheEnrollmentCompleted(t *testing.T) {
	env := testhelper.Setup(t)
	auto := effectAutomation(t, env, "Hand-off", notifyStep(notifyMembers[:1], "hello"))
	contactID := notifyContact(t, env, "lead@example.org", "Lena")
	env.SystemMail.SetErr(errors.New("the System sender is down"))

	demoRequestedBy(t, env, contactID, nil)

	runID := enrollmentOf(t, env, auto, contactID)
	record := recordOfStep(t, env, runID, 0)
	assert.Equal(t, automationstep.OutcomeDone, lo.FromPtr(record.Outcome))
	assert.Equal(t, runstate.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(t.Context(), runID).ProgressState)
	assert.Empty(t, env.SystemMail.Messages(), "nothing went out")
}

// A Notify over the Workspace's hourly cap, or whose Members all left, is skipped with its reason
// and the Enrollment goes on.
func TestANotifyStepOverTheCapIsSkippedWithItsReason(t *testing.T) {
	clock := testhelper.NewClock(time.Now().UTC().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now), testhelper.WithConfig(func(c *config.Config) { c.NotifyCapPerHour = 1 }))
	auto := effectAutomation(t, env, "Capped", notifyStep(notifyMembers[:1], "hello"))
	first := notifyContact(t, env, "first@example.org", "Fay")
	second := notifyContact(t, env, "second@example.org", "Sam")

	demoRequestedBy(t, env, first, nil)
	demoRequestedBy(t, env, second, nil)

	record := recordOfStep(t, env, enrollmentOf(t, env, auto, second), 0)
	assert.Equal(t, automationstep.OutcomeSkipped, lo.FromPtr(record.Outcome))
	assert.Equal(t, automationstep.SkipNotifyCap, lo.FromPtr(record.SkipReason))
	assert.Equal(t, []string{ownerAddress}, recipients(env))
	shown := notifyCapShown(t, env)
	assert.True(t, shown, "Needs attention shows the cap while a skip lies in the last hour")

	clock.Set(clock.Now().Add(time.Hour + time.Minute))

	gone := notifyCapShown(t, env)
	assert.False(t, gone, "and stops showing it an hour later")
}

// Publishing a version with a Notify on an Instance with no System sender is refused.
func TestPublishingANotifyStepWithNoSystemSenderIsRefused(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutSystemSender())
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	// test writes: the draft is saved; the Publish under test is the refusal
	created, err := m.Create(ctx, s, automations.CreateInput{
		Name: "No mail", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: demoRequested}},
		Steps: new(automationstep.Root(notifyStep(notifyMembers[:1], "hi"))),
	})
	require.NoError(t, err)

	// test writes: the Publish under test of a version with a Notify and no System sender
	_, err = m.Publish(ctx, s, created.ID, testhelper.AutomationRevisionIn(ctx, t, s, created.ID))

	require.ErrorIs(t, err, automations.ErrInvalidStep)
}

// An Erasure after a Notify step, before its Notice is sent, leaves no Notice to send.
func TestAnErasureAfterANotifyStepLeavesNoNoticeToSend(t *testing.T) {
	env := testhelper.Setup(t)
	effectAutomation(t, env, "Erased", notifyStep(notifyMembers[:1], "hello"))
	contactID := notifyContact(t, env, "lead@example.org", "Lena")
	in := automations.OnEventInput{ContactID: contactID, Event: automations.Event{Action: demoRequested, OccurredAt: time.Now()}}
	// test writes: the entry and the Steps run, but not the mail jobs the Notify queued: the Erasure comes before them
	steps := testhelper.Module[*automations.StepExecution](env)
	// test writes: the entry is the operation under test here, it enrolls and queues the first Step
	occurrence := testhelper.PublishedAutomationOccurrence(t.Context(), t, env, fixtures.AcmeID, in)
	// test writes: apply the occurrence whose effect on Enrollment is asserted below.
	require.NoError(t, steps.OnEvent(t.Context(), scoped.New(env.DB, fixtures.AcmeID), occurrence))
	env.RunQueuedSteps(t, steps)

	// test writes: the Erasure under test
	require.NoError(t, testhelper.Module[*contacterasure.UseCase](env).Erase(t.Context(), scoped.New(env.DB, fixtures.AcmeID),
		contacterasure.Identifier{ContactID: contactID}, contacterasure.Requester{Kind: contactevents.RequestedByAPIToken}))
	env.PerformEnqueuedJobs(t, jobs.NoticeEventArgs{}, jobs.SendNotifyNoticeArgs{})

	assert.Empty(t, env.SystemMail.Messages(), "no Notice is left to send")
}

// A Set field on a field the save does not know, or with a literal its type does not read, is refused.
func TestASetFieldStepIsRefusedAtSaveForItsFieldAndLiteral(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	save := func(st automationstep.Step) error {
		// test writes: the Create under test
		_, err := m.Create(t.Context(), s, automations.CreateInput{
			Name: "Save", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: demoRequested}}, Steps: new(automationstep.Root(st)),
		})
		return err
	}

	require.NoError(t, save(setFieldStep(fixtures.CustomFieldAcmePlanKey, literal("pro"))))
	require.ErrorIs(t, save(setFieldStep("nope", literal("pro"))), automations.ErrInvalidStep, "a field not in the catalogue")
	require.ErrorIs(t, save(setFieldStep("courses_completed", literal("42"))), automations.ErrInvalidStep, "a literal the type does not read")
	require.ErrorIs(t, save(setFieldStep(fixtures.CustomFieldAcmePlanKey,
		ruleaction.Value{Kind: ruleaction.Property, Source: conditiontree.SourceAwaited, Key: "x"})), automations.ErrInvalidStep, "a Wait for event no Step before it holds")
	require.ErrorIs(t, save(notifyStep(nil, "x")), validation.ErrTooFew, "no Member")
}

// A Set field step whose contact.field_changed matches its own Automation's Trigger records a
// `cycle` skipped entry, not a second Enrollment: the Event carries the Enrollment's chain.
func TestASetFieldStepWhoseChangeMatchesItsOwnTriggerIsSkippedAsACycle(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	// test writes: the Automation under test, which starts on a change of a field and sets one
	created, err := m.Create(ctx, s, automations.CreateInput{
		Name: "Loop", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: "contact.field_changed"}},
		Steps: new(automationstep.Root(setFieldStep(fixtures.CustomFieldAcmePlanKey, literal("pro")))),
	})
	require.NoError(t, err)
	// test writes: the Publish arms the Automation so that a field change enrolls the Contact
	_, err = m.Publish(ctx, s, created.ID, testhelper.AutomationRevisionIn(ctx, t, s, created.ID))
	require.NoError(t, err)
	contactID := notifyContact(t, env, "lead@example.org", "Lena")

	// test writes: a person's change of the field, with no chain, starts the Automation
	require.NoError(t, testhelper.Module[*contacts.Module](env).WriteField(ctx, s, contactID, contacts.FieldWrite{Set: ruleaction.SetFieldMember{Field: fixtures.CustomFieldAcmePlanKey, Value: literal("basic")}}))
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{}, automations.RunStepArgs{})

	got9 := customFieldOf(t, env, contactID, fixtures.CustomFieldAcmePlanKey)
	assert.Equal(t, "pro", got9)
	got10 := skipsOf(t, env, fixtures.AcmeID, created.ID, contactID)
	assert.Equal(t, []automationstep.SkipReason{automationstep.SkipCycle}, got10)
}

// A Set field step of an older version whose field has since changed type is skipped with
// `type_mismatch`, as a copied value the type does not read is, and the Enrollment goes on: the save
// checked the literal against the type it had then. `no_field` is only a field gone from the catalogue.
func TestASetFieldStepOfAnOlderVersionWhoseFieldChangedTypeIsSkippedAsATypeMismatch(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	auto := effectAutomation(t, env, "Older", setFieldStep("courses_completed", literal(5)), automationstep.New(automationstep.End{}))
	contactID := notifyContact(t, env, "lead@example.org", "Lena")
	publishIn(ctx, t, env, &events.CollectedEvent{WorkspaceID: fixtures.AcmeID, ContactID: contactID, Action: demoRequested})
	// test writes: the entry only: the Enrollment stands on the Set field of the first version
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
	runID := enrollmentOf(t, env, auto, contactID)
	m := testhelper.Module[*automations.Module](env)
	// test writes: the next version drops the Set field, so the field is no longer held and may be retyped
	_, err := m.Update(ctx, s, auto, automations.UpdateInput{Steps: new(automationstep.Root(automationstep.New(automationstep.End{})))})
	require.NoError(t, err)
	// test writes: the Publish makes the version without the Set field the live one
	_, err = m.Publish(ctx, s, auto, testhelper.AutomationRevisionIn(ctx, t, s, auto))
	require.NoError(t, err)
	field, err := testhelper.Module[*contacts.Module](env).CustomFieldByKey(ctx, s, "courses_completed")
	require.NoError(t, err)
	// test writes: the retype under test, which nothing holds any more
	_, err = testhelper.Module[*customfieldretyping.UseCase](env).Update(ctx, s, field.ID, contacts.CustomFieldUpdateInput{Type: patch.Set(customfieldtype.String)})
	require.NoError(t, err)

	env.PerformEnqueuedJobs(t, automations.RunStepArgs{})

	record := recordOfStep(t, env, runID, 0)
	assert.Equal(t, automationstep.SkipTypeMismatch, lo.FromPtr(record.SkipReason))
	assert.Equal(t, runstate.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(ctx, runID).ProgressState)
}

// The report counts, for each Set field and Notify step, the Enrollments it did and those it skipped
// by reason, over the period, through /api.
func TestTheReportCountsWhatEachSetFieldAndNotifyStepDidAndSkipped(t *testing.T) {
	env := testhelper.Setup(t)
	auto := effectAutomation(t, env, "Counted",
		setFieldStep(fixtures.CustomFieldAcmePlanKey, fromEvent("plan")),
		notifyStep(notifyMembers[:1], "hello"))
	given := notifyContact(t, env, "given@example.org", "Gus")
	lacking := notifyContact(t, env, "lacking@example.org", "Lia")

	demoRequestedBy(t, env, given, map[string]any{"plan": "pro"})
	demoRequestedBy(t, env, lacking, nil)

	report := automationReport(t, env, auto)
	run := enrollmentOf(t, env, auto, given)
	setStep, notifyStepID := env.StepIDAt(t, run, 0), env.StepIDAt(t, run, 1)
	assert.Equal(t, []externalapi.AutomationSetFieldFigures{{
		StepID: externalapi.StepID(setStep), Done: 1, SkippedTotal: 1, Skipped: externalapi.AutomationSetFieldSkippedCounts{NoProperty: 1}}}, report.SetFieldSteps)
	assert.Equal(t, []externalapi.AutomationNotifyFigures{{StepID: externalapi.StepID(notifyStepID), Done: 2}}, report.NotifySteps)
}

// A Set field on a datetime field gives the Contact the date a date Trigger reads: the Automation
// that starts on the field enrolls the Contact at that date's next occurrence, and not before.
func TestASetFieldStepOnADateFieldLetsTheDateTriggerEnrollAtTheNextOccurrence(t *testing.T) {
	clock := testhelper.NewClock(time.Date(2027, time.March, 1, 12, 0, 0, 0, time.UTC))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	effectAutomation(t, env, "Dates", setFieldStep(fixtures.CustomFieldAcmeRenewalOnKey, literal("2027-03-14")))
	m := testhelper.Module[*automations.Module](env)
	s := scoped.New(env.DB, fixtures.AcmeID)
	// test writes: the date Automation that starts on the field, published so the date scheduler reaches it
	dated, err := m.Create(t.Context(), s, automations.CreateInput{
		Name: "Renewal", Trigger: automations.DateTrigger{Date: datetrigger.Date{
			Field: datetrigger.Field{Kind: datetrigger.CustomField, Key: fixtures.CustomFieldAcmeRenewalOnKey}, Recurrence: localcalendar.Once, LocalTime: "10:00"}},
		Steps: new(automationstep.Root(automationstep.New(automationstep.End{}))),
	})
	require.NoError(t, err)
	// test writes: the Publish arms the date Automation so that the scheduler reaches it
	_, err = m.Publish(t.Context(), s, dated.ID, testhelper.AutomationRevisionIn(t.Context(), t, s, dated.ID))
	require.NoError(t, err)

	demoRequestedBy(t, env, fixtures.ContactBobID, nil)
	tick := func() {
		env.EnqueueJob(t, jobs.DateTickArgs{})
		env.PerformEnqueuedJobs(t, jobs.DateTickArgs{}, jobs.DecideOccurrencesArgs{})
	}
	enrolled := func() bool {
		return env.Unscoped.AutomationRun.Query().
			Where(automationrun.AutomationID(dated.ID), automationrun.ContactID(fixtures.ContactBobID)).ExistX(t.Context())
	}
	tick()
	before := enrolled()
	clock.Set(time.Date(2027, time.March, 14, 20, 0, 0, 0, time.UTC))
	tick()
	after := enrolled()

	assert.False(t, before, "not before the date")
	assert.True(t, after, "the tick after the date enrolls the Contact")
}
