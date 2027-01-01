package automations_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

// handSourcedEvent hands the Event of the Contact stored under sourceID, with the action, occurred
// at, to the Automations, as its trigger job does.
func handSourcedEvent(t *testing.T, env *testhelper.TestEnv, contactID int64, action, sourceID string, at time.Time) {
	t.Helper()
	in := automations.OnEventInput{ContactID: contactID, Event: automations.Event{Action: action, SourceID: testStoredSource(sourceID), OccurredAt: at}}
	workspaceID := env.Unscoped.Contact.GetX(t.Context(), contactID).WorkspaceID
	// test writes: persist the live Event the evaluation receives, as publication does before enqueue.
	require.NoError(t, env.Bus.Publish(t.Context(), &events.CollectedEvent{
		WorkspaceID: workspaceID, ContactID: contactID, Action: action, DedupID: sourceID, OccurredAt: at,
	}))
	// test writes: the hand-over of the Event is what every caller exercises: the Entry policy decides on the history of those handed, and the caller asserts what it enrolled, exited or skipped
	require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(t.Context(), scoped.New(env.DB, workspaceID), in))
}

func testStoredSource(upstreamID string) string {
	return (events.Envelope{Name: events.NameCollected, DedupKey: upstreamID}).SourceID()
}

// skippedOf is the Contact's skipped entries into the Automation, read through the module.
func skippedOf(t *testing.T, env *testhelper.TestEnv, automationID, contactID int64) []*ent.AutomationSkippedEntry {
	t.Helper()
	workspaceID := env.Unscoped.Automation.GetX(t.Context(), automationID).WorkspaceID
	page, err := testhelper.Module[*automations.Module](env).SkippedEntries(t.Context(), scoped.New(env.DB, workspaceID),
		pagination.Params{Page: 1, PageSize: 100}, automations.SkippedEntriesFilter{AutomationID: automationID, ContactID: contactID})
	require.NoError(t, err)
	return page.Items
}

// runSources is the source id of the Event that began each Enrollment, in the order given.
func runSources(runs []*ent.AutomationRun) []string {
	return lo.Map(runs, func(r *ent.AutomationRun, _ int) string { return lo.FromPtr(r.TriggerSourceID) })
}

// runFirings is the Rule Firing that made each Enrollment, nil for one a Trigger made, in the order
// given.
func runFirings(runs []*ent.AutomationRun) []*int64 {
	return lo.Map(runs, func(r *ent.AutomationRun, _ int) *int64 { return r.FiringID })
}

// skippedSources is the source id of the Event of each skipped entry, in the order given.
func skippedSources(skipped []*ent.AutomationSkippedEntry) []string {
	return lo.Map(skipped, func(e *ent.AutomationSkippedEntry, _ int) string { return lo.FromPtr(e.SourceID) })
}

// skippedFirings is the Rule Firing of each skipped entry, nil for none, in the order given.
func skippedFirings(skipped []*ent.AutomationSkippedEntry) []*int64 {
	return lo.Map(skipped, func(e *ent.AutomationSkippedEntry, _ int) *int64 { return e.FiringID })
}

// moment is a time minutes ago, kept to the microsecond as Postgres keeps it.
func moment(minutesAgo int) time.Time {
	return time.Now().Add(-time.Duration(minutesAgo) * time.Minute).Truncate(time.Microsecond)
}

// Under `once`, a second triggering Event after the first Enrollment ended enrolls no one and
// records `once`, with the Event that tried and its moment.
func TestASecondTriggerAfterTheEnrollmentEndedRecordsOnce(t *testing.T) {
	env := testhelper.Setup(t)
	c := contactIn(t, scoped.New(env.DB, fixtures.AcmeID), fixtures.ContactDanielSqlID)
	handSourcedEvent(t, env, c.ID, "payment_failed", "evt-first", moment(30))
	handSourcedEvent(t, env, c.ID, recoveryExit, "evt-exit", moment(20))

	second := moment(10)
	handSourcedEvent(t, env, c.ID, "payment_failed", "evt-second", second)

	runs := runsOf(t, env, fixtures.AutomationPaymentRecoveryID, c.ID)
	sources := runSources(runs)
	require.Equal(t, []string{testStoredSource("evt-first")}, sources)
	assert.Equal(t, runstate.ProgressStateExited, runs[0].ProgressState)
	skipped := skippedOf(t, env, fixtures.AutomationPaymentRecoveryID, c.ID)
	skippedFrom := skippedSources(skipped)
	require.Equal(t, []string{testStoredSource("evt-second")}, skippedFrom)
	assert.Equal(t, automationstep.SkipOnce, skipped[0].Reason)
	assert.Equal(t, new(testStoredSource("evt-second")), skipped[0].SourceID)
	assert.True(t, second.Equal(skipped[0].OccurredAt))
}

// A triggering Event that occurred while an Enrollment was active records `active_enrollment`, even
// when it is handled after that Enrollment ended: it wins over `once`. Active means begun at the
// Event's moment or before and not yet ended then.
func TestATriggerThatOccurredWhileAnEnrollmentWasActiveRecordsActiveEnrollment(t *testing.T) {
	env := testhelper.Setup(t)
	c := contactIn(t, scoped.New(env.DB, fixtures.AcmeID), fixtures.ContactDanielSqlID)
	began, ended := moment(30), moment(10)
	handSourcedEvent(t, env, c.ID, "payment_failed", "evt-first", began)
	handSourcedEvent(t, env, c.ID, recoveryExit, "evt-exit", ended)

	handSourcedEvent(t, env, c.ID, "payment_failed", "evt-during", moment(20))
	handSourcedEvent(t, env, c.ID, "payment_failed", "evt-at-the-beginning", began)
	handSourcedEvent(t, env, c.ID, "payment_failed", "evt-at-the-end", ended)
	handSourcedEvent(t, env, c.ID, "payment_failed", "evt-before", moment(40))

	skipped := skippedOf(t, env, fixtures.AutomationPaymentRecoveryID, c.ID)
	reasons := lo.SliceToMap(skipped, func(e *ent.AutomationSkippedEntry) (string, automationstep.SkipReason) {
		return lo.FromPtr(e.SourceID), e.Reason
	})
	assert.Equal(t, map[string]automationstep.SkipReason{
		testStoredSource("evt-during"):           automationstep.SkipActiveEnrollment,
		testStoredSource("evt-at-the-beginning"): automationstep.SkipActiveEnrollment,
		testStoredSource("evt-at-the-end"):       automationstep.SkipOnce,
		testStoredSource("evt-before"):           automationstep.SkipOnce,
	}, reasons)
	runs := runsOf(t, env, fixtures.AutomationPaymentRecoveryID, c.ID)
	sources := runSources(runs)
	assert.Equal(t, []string{testStoredSource("evt-first")}, sources)
}

// The same Event handled twice makes one Enrollment and no skipped entry, and an Event skipped once
// is not recorded again when it is handled again.
func TestTheSameEventHandledTwiceMakesOneEnrollmentAndAtMostOneSkippedEntry(t *testing.T) {
	env := testhelper.Setup(t)
	c := contactIn(t, scoped.New(env.DB, fixtures.AcmeID), fixtures.ContactDanielSqlID)
	first, second := moment(20), moment(10)

	handSourcedEvent(t, env, c.ID, "payment_failed", "evt-first", first)
	handSourcedEvent(t, env, c.ID, "payment_failed", "evt-first", first)
	handSourcedEvent(t, env, c.ID, "payment_failed", "evt-second", second)
	handSourcedEvent(t, env, c.ID, "payment_failed", "evt-second", second)

	runs := runsOf(t, env, fixtures.AutomationPaymentRecoveryID, c.ID)
	sources := runSources(runs)
	require.Equal(t, []string{testStoredSource("evt-first")}, sources)
	skipped := skippedOf(t, env, fixtures.AutomationPaymentRecoveryID, c.ID)
	skippedFrom := skippedSources(skipped)
	require.Equal(t, []string{testStoredSource("evt-second")}, skippedFrom)
	assert.Equal(t, automationstep.SkipActiveEnrollment, skipped[0].Reason)
}

// enrollOnFiring runs a Rule Firing's Enroll Action for the Contact in the Automation.
func enrollOnFiring(t *testing.T, env *testhelper.TestEnv, automationID, contactID, firingID int64) bool {
	t.Helper()
	// test writes: EnrollOnRule is the operation under test: every caller asserts whether it enrolled
	made, err := testhelper.Module[*automations.StepExecution](env).EnrollOnRule(t.Context(), scoped.New(env.DB, fixtures.AcmeID),
		automations.EnrollOnRuleInput{AutomationID: automationID, ContactID: contactID, FiringID: firingID, SourceID: "evt-not-stored"})
	require.NoError(t, err)
	return made.Enrolled
}

// A Rule Firing's Enroll Action run twice makes one Enrollment, and a Firing refused by the entry
// checks records one skipped entry however often it runs.
func TestTheSameFiringRunTwiceMakesOneEnrollmentAndAtMostOneSkippedEntry(t *testing.T) {
	env := testhelper.Setup(t)
	c := contactIn(t, scoped.New(env.DB, fixtures.AcmeID), fixtures.ContactAliceID)

	enrolled := enrollOnFiring(t, env, fixtures.AutomationPaymentRecoveryID, c.ID, fixtures.RuleFiringDoneID)
	again := enrollOnFiring(t, env, fixtures.AutomationPaymentRecoveryID, c.ID, fixtures.RuleFiringDoneID)
	refused := enrollOnFiring(t, env, fixtures.AutomationPaymentRecoveryID, c.ID, fixtures.RuleFiringOldID)
	refusedAgain := enrollOnFiring(t, env, fixtures.AutomationPaymentRecoveryID, c.ID, fixtures.RuleFiringOldID)

	assert.True(t, enrolled)
	assert.False(t, again)
	assert.False(t, refused)
	assert.False(t, refusedAgain)
	runs := runsOf(t, env, fixtures.AutomationPaymentRecoveryID, c.ID)
	firings := runFirings(runs)
	require.Equal(t, []*int64{new(int64(fixtures.RuleFiringDoneID))}, firings)
	skipped := skippedOf(t, env, fixtures.AutomationPaymentRecoveryID, c.ID)
	skippedOn := skippedFirings(skipped)
	require.Equal(t, []*int64{new(int64(fixtures.RuleFiringOldID))}, skippedOn)
	assert.Nil(t, skipped[0].SourceID)
	assert.Equal(t, automationstep.SkipActiveEnrollment, skipped[0].Reason)
}

// A skipped entry names the Firing that caused it, and the Firing belongs to the entry's Contact
// (ADR 0250): the write that records a skip refuses a Firing of another Contact and records nothing,
// where the one of the Contact's own is recorded (the test above). Alice is enrolled in the course-completion
// Automation by her own Firing (a fixture), so a second entry is judged and skipped.
func TestASkippedEntryOfAFiringOfAnotherContactIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: EnrollOnRule is the operation under test; the Firing is another Contact's
	_, err := testhelper.Module[*automations.StepExecution](env).EnrollOnRule(t.Context(), scoped.New(env.DB, fixtures.AcmeID),
		automations.EnrollOnRuleInput{AutomationID: fixtures.AutomationCourseCompletionID, ContactID: fixtures.ContactAliceID, FiringID: fixtures.RuleFiringPendingID, SourceID: "evt-not-stored"})

	require.ErrorContains(t, err, "belongs to another Contact")
	skipped := skippedOf(t, env, fixtures.AutomationCourseCompletionID, fixtures.ContactAliceID)
	assert.Empty(t, skipped)
}
