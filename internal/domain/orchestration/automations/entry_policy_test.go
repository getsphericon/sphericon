package automations_test

import (
	"errors"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationskippedentry"
	"github.com/getsphericon/sphericon/ent/automationversion"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
)

// The Entry policy (ADR 0127): under `again` a Contact enrolls once more after its Enrollment
// ended and the cooldown from that Enrollment's beginning passed, one active at a time, each
// Enrollment numbered by its ordinal; under `once` it enrolls once, ever.

const (
	// repeatTrigger starts AutomationRepeatsAgain, under `again` with the default cooldown, an hour;
	// repeatExit ends its Enrollment. Its one Step, a month's wait, keeps an Enrollment active until then.
	repeatTrigger = "repeats_again_purchase"
	repeatExit    = "repeats_again_refunded"
)

// reasonsBySource is why each of the Contact's entries into the Automation was skipped, by the
// source id of the Event that tried.
func reasonsBySource(t *testing.T, env *testhelper.TestEnv, automationID, contactID int64) map[string]automationskippedentry.Reason {
	t.Helper()
	return lo.SliceToMap(skippedOf(t, env, automationID, contactID), func(e *ent.AutomationSkippedEntry) (string, automationskippedentry.Reason) {
		return lo.FromPtr(e.SourceID), e.Reason
	})
}

// byOrdinal is the Contact's Enrollments in the Automation, the first first.
func byOrdinal(t *testing.T, env *testhelper.TestEnv, automationID, contactID int64) []*ent.AutomationRun {
	t.Helper()
	runs, err := env.Unscoped.AutomationRun.Query().
		Where(automationrun.AutomationID(automationID), automationrun.ContactID(contactID)).
		Order(ent.Asc(automationrun.FieldOrdinal)).
		All(t.Context())
	require.NoError(t, err)
	return runs
}

// Under `again`, once the first Enrollment ended and an hour passed since it began, the next
// triggering Event begins a second Enrollment, the Contact's second in the Automation.
func TestAgainEnrollsOnceMoreAfterTheEnrollmentEndedAndTheCooldownPassed(t *testing.T) {
	env := testhelper.Setup(t)
	automationID := int64(fixtures.AutomationRepeatsAgainID)
	c := contactIn(t, env.DB.Scoped(fixtures.OrScenariosID), fixtures.ContactOrScenariosBeaID)
	handSourcedEvent(t, env, c.ID, repeatTrigger, "evt-first", moment(300))
	handSourcedEvent(t, env, c.ID, repeatExit, "evt-refund", moment(280))

	second := moment(200)
	handSourcedEvent(t, env, c.ID, repeatTrigger, "evt-second", second)

	runs := byOrdinal(t, env, automationID, c.ID)
	sources := runSources(runs)
	require.Equal(t, []string{testStoredSource("evt-first"), testStoredSource("evt-second")}, sources)
	assert.Equal(t, 1, runs[0].Ordinal)
	assert.Equal(t, automationrun.ProgressStateExited, runs[0].ProgressState)
	assert.Equal(t, 2, runs[1].Ordinal)
	assert.Equal(t, automationrun.ProgressStateActive, runs[1].ProgressState)
	assert.Equal(t, new(testStoredSource("evt-second")), runs[1].TriggerSourceID)
	assert.True(t, second.Equal(runs[1].BeganAt))
	skipped := skippedOf(t, env, automationID, c.ID)
	assert.Empty(t, skipped)
}

// Under `again`, an Event less than the cooldown after the previous Enrollment began records
// `cooldown`, though that Enrollment ended; one while it is active records `active_enrollment`.
func TestAgainRecordsTheCooldownAndTheActiveEnrollment(t *testing.T) {
	env := testhelper.Setup(t)
	automationID := int64(fixtures.AutomationRepeatsAgainID)
	c := contactIn(t, env.DB.Scoped(fixtures.OrScenariosID), fixtures.ContactOrScenariosBeaID)
	handSourcedEvent(t, env, c.ID, repeatTrigger, "evt-first", moment(300))
	handSourcedEvent(t, env, c.ID, repeatTrigger, "evt-while-active", moment(290))
	handSourcedEvent(t, env, c.ID, repeatExit, "evt-refund", moment(280))

	handSourcedEvent(t, env, c.ID, repeatTrigger, "evt-within-the-cooldown", moment(250))

	reasons := reasonsBySource(t, env, automationID, c.ID)
	assert.Equal(t, map[string]automationskippedentry.Reason{
		testStoredSource("evt-while-active"):        automationskippedentry.ReasonActiveEnrollment,
		testStoredSource("evt-within-the-cooldown"): automationskippedentry.ReasonCooldown,
	}, reasons)
	runs := runsOf(t, env, automationID, c.ID)
	sources := runSources(runs)
	assert.Equal(t, []string{testStoredSource("evt-first")}, sources)
}

// A Contact has one active Enrollment in an Automation: an Event that occurred before the active
// Enrollment began, handled while it runs, records `active_enrollment` rather than starting a
// second beside it, however long before it occurred.
func TestAnEventOlderThanTheActiveEnrollmentRecordsActiveEnrollment(t *testing.T) {
	env := testhelper.Setup(t)
	automationID := int64(fixtures.AutomationRepeatsAgainID)
	c := contactIn(t, env.DB.Scoped(fixtures.OrScenariosID), fixtures.ContactOrScenariosBeaID)
	handSourcedEvent(t, env, c.ID, repeatTrigger, "evt-first", moment(30))

	handSourcedEvent(t, env, c.ID, repeatTrigger, "evt-backdated", moment(600))

	reasons := reasonsBySource(t, env, automationID, c.ID)
	assert.Equal(t, map[string]automationskippedentry.Reason{testStoredSource("evt-backdated"): automationskippedentry.ReasonActiveEnrollment}, reasons)
	runs := runsOf(t, env, automationID, c.ID)
	sources := runSources(runs)
	assert.Equal(t, []string{testStoredSource("evt-first")}, sources)
}

// enrollOnFiringResult runs a Rule Firing's Enroll Action for the Contact in the Automation, on an
// Event no longer stored, so the Enrollment would begin now.
func enrollOnFiringResult(t *testing.T, env *testhelper.TestEnv, automationID, contactID, firingID int64) automations.EnrollOnRuleResult {
	t.Helper()
	// test writes: EnrollOnRule is the operation under test: every caller asserts whether it enrolled
	made, err := testhelper.Module[*automations.StepExecution](env).EnrollOnRule(t.Context(), env.DB.Scoped(fixtures.OrScenariosID),
		automations.EnrollOnRuleInput{AutomationID: automationID, ContactID: contactID, FiringID: firingID, SourceID: "evt-not-stored"})
	require.NoError(t, err)
	return made
}

// A Rule's Enroll Action obeys `again` as the Trigger does: after the Enrollment the Trigger made
// ended and the cooldown passed it makes the second, and while that one is active the next Firing
// is skipped as `active_enrollment`, which the result names.
func TestARulesEnrollActionEnrollsAgainUnderAgain(t *testing.T) {
	env := testhelper.Setup(t)
	automationID := int64(fixtures.AutomationRepeatsAgainID)
	c := contactIn(t, env.DB.Scoped(fixtures.OrScenariosID), fixtures.ContactOrScenariosBeaID)
	handSourcedEvent(t, env, c.ID, repeatTrigger, "evt-first", moment(300))
	handSourcedEvent(t, env, c.ID, repeatExit, "evt-refund", moment(280))

	made := enrollOnFiringResult(t, env, automationID, c.ID, fixtures.RuleFiringOrScenariosDoneID)
	refused := enrollOnFiringResult(t, env, automationID, c.ID, fixtures.RuleFiringOrScenariosPendingID)

	assert.Equal(t, automations.EnrollOnRuleResult{Enrolled: true}, made)
	assert.Equal(t, automations.EnrollOnRuleResult{Skipped: automationskippedentry.ReasonActiveEnrollment}, refused)
	runs := byOrdinal(t, env, automationID, c.ID)
	firings := runFirings(runs)
	require.Equal(t, []*int64{nil, new(int64(fixtures.RuleFiringOrScenariosDoneID))}, firings)
	assert.Equal(t, 2, runs[1].Ordinal)
}

// A Rule's Enroll Action within the cooldown of the previous Enrollment's beginning is skipped as
// `cooldown`, and the result names it.
func TestARulesEnrollActionWithinTheCooldownRecordsCooldown(t *testing.T) {
	env := testhelper.Setup(t)
	automationID := int64(fixtures.AutomationRepeatsAgainID)
	c := contactIn(t, env.DB.Scoped(fixtures.OrScenariosID), fixtures.ContactOrScenariosBeaID)
	handSourcedEvent(t, env, c.ID, repeatTrigger, "evt-first", moment(30))
	handSourcedEvent(t, env, c.ID, repeatExit, "evt-refund", moment(20))

	refused := enrollOnFiringResult(t, env, automationID, c.ID, fixtures.RuleFiringOrScenariosDoneID)

	assert.Equal(t, automations.EnrollOnRuleResult{Skipped: automationskippedentry.ReasonCooldown}, refused)
	skipped := skippedOf(t, env, automationID, c.ID)
	skippedOn := skippedFirings(skipped)
	require.Equal(t, []*int64{new(int64(fixtures.RuleFiringOrScenariosDoneID))}, skippedOn)
	assert.Equal(t, automationskippedentry.ReasonCooldown, skipped[0].Reason)
}

// With several Enrollments of one Contact in the Automation, an exit Event ends the active one
// only, and the module's Exit too: the ended ones keep how and when they ended.
func TestTheEndingsActOnTheActiveEnrollmentAmongSeveral(t *testing.T) {
	env := testhelper.Setup(t)
	automationID := int64(fixtures.AutomationRepeatsAgainID)
	c := contactIn(t, env.DB.Scoped(fixtures.OrScenariosID), fixtures.ContactOrScenariosBeaID)
	firstEnd := moment(280)
	handSourcedEvent(t, env, c.ID, repeatTrigger, "evt-first", moment(300))
	handSourcedEvent(t, env, c.ID, repeatExit, "evt-refund", firstEnd)
	handSourcedEvent(t, env, c.ID, repeatTrigger, "evt-second", moment(200))
	handSourcedEvent(t, env, c.ID, repeatExit, "evt-second-refund", moment(150))
	handSourcedEvent(t, env, c.ID, repeatTrigger, "evt-third", moment(100))

	// test writes: the exit is the operation under test: it acts on the active enrollment among several
	exited, err := env.ExitEnrollment(t.Context(), env.DB.Scoped(fixtures.OrScenariosID), automationID, c.ID)

	require.NoError(t, err)
	assert.True(t, exited)
	runs := byOrdinal(t, env, automationID, c.ID)
	sources := runSources(runs)
	require.Equal(t, []string{testStoredSource("evt-first"), testStoredSource("evt-second"), testStoredSource("evt-third")}, sources)
	statuses := lo.Map(runs, func(r *ent.AutomationRun, _ int) automationrun.ProgressState { return r.ProgressState })
	assert.Equal(t, []automationrun.ProgressState{automationrun.ProgressStateExited, automationrun.ProgressStateExited, automationrun.ProgressStateExited}, statuses)
	assert.True(t, firstEnd.Equal(lo.FromPtr(runs[0].EndedAt)), "the first keeps the moment its exit Event occurred")
	// test writes: the second exit is the operation under test: it finds no active enrollment left
	again, err := env.ExitEnrollment(t.Context(), env.DB.Scoped(fixtures.OrScenariosID), automationID, c.ID)
	require.NoError(t, err)
	assert.False(t, again, "no Enrollment is active any more")
}

// The report counts each Enrollment of a Contact that enrolled twice, the one Contact among them,
// and the entry the cooldown refused.
func TestTheReportCountsEveryEnrollmentOfAContactAndTheCooldown(t *testing.T) {
	env := testhelper.Setup(t)
	automationID := int64(fixtures.AutomationRepeatsAgainID)
	c := contactIn(t, env.DB.Scoped(fixtures.OrScenariosID), fixtures.ContactOrScenariosBeaID)
	handSourcedEvent(t, env, c.ID, repeatTrigger, "evt-first", moment(300))
	handSourcedEvent(t, env, c.ID, repeatExit, "evt-refund", moment(280))
	handSourcedEvent(t, env, c.ID, repeatTrigger, "evt-within-the-cooldown", moment(270))
	handSourcedEvent(t, env, c.ID, repeatTrigger, "evt-second", moment(200))

	report, err := testhelper.Module[*automations.Module](env).ReportOf(t.Context(), env.DB.Scoped(fixtures.OrScenariosID), automationID, automations.ReportInput{Period: automations.ReportPeriod7Days})

	require.NoError(t, err)
	current := report.Results.Current
	assert.Equal(t, 2, current.Entered)
	assert.Equal(t, 1, current.Exited)
	assert.Equal(t, 1, current.Contacts)
	assert.Equal(t, automations.SkippedCounts{Cooldown: 1}, current.Skipped)
}

// A version's Entry policy defaults to `once` with an hour's cooldown, and a cooldown of no hours
// is refused on save, naming the field.
func TestTheEntryPolicyDefaultsToOnceAndACooldownUnderAnHourIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.OrScenariosID)
	m := testhelper.Module[*automations.Module](env)

	// test writes: the Create under test: a version made without an Entry policy gets `once` and an hour's cooldown
	plain, err := m.Create(ctx, s, automations.CreateInput{Name: "Plain", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: repeatTrigger}}})
	require.NoError(t, err)
	// test writes: the Create under test: it refuses a cooldown under an hour, naming the field
	_, refused := m.Create(ctx, s, automations.CreateInput{
		Name: "Too often", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: repeatTrigger}},
		Entry: automations.Entry{Policy: automationversion.EntryPolicyAgain, CooldownHours: new(0)},
	})

	_, draft := versioneddefinition.LiveAndDraft(plain)
	require.NotNil(t, draft)
	assert.Equal(t, automationversion.EntryPolicyOnce, draft.EntryPolicy)
	assert.Equal(t, 3600, draft.CooldownSeconds)
	require.ErrorIs(t, refused, validation.ErrOutOfRange)
	field, ok := errors.AsType[*validation.RefusalError](refused)
	require.True(t, ok, "a cooldown under an hour is a refusal: %v", refused)
	assert.Equal(t, "trigger.cooldownHours", field.Field())
}

// A change of the Entry policy alone is a change of the definition: it writes the draft.
func TestAnEditOfTheEntryPolicyAloneWritesTheDraft(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.OrScenariosID)
	m := testhelper.Module[*automations.Module](env)
	automationID := int64(fixtures.AutomationRepeatsAgainID)

	edited, err := m.Update(ctx, s, automationID, automations.UpdateInput{
		Revision: new(testhelper.AutomationRevisionIn(ctx, t, s, automationID)),
		Trigger:  automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: repeatTrigger}},
		Entry:    &automations.Entry{Policy: automationversion.EntryPolicyAgain, CooldownHours: new(2)},
	})

	require.NoError(t, err)
	live, draft := versioneddefinition.LiveAndDraft(edited)
	require.NotNil(t, draft)
	assert.Equal(t, 3600, live.CooldownSeconds)
	assert.Equal(t, 7200, draft.CooldownSeconds)
	assert.Equal(t, automationversion.EntryPolicyAgain, draft.EntryPolicy)
}

// The cooldown counts from the beginning of the previous Enrollment, not its end: an Event a minute
// after a long Enrollment ended, hours after it began, enrolls.
func TestTheCooldownCountsFromTheBeginningOfThePreviousEnrollment(t *testing.T) {
	env := testhelper.Setup(t)
	automationID := int64(fixtures.AutomationRepeatsAgainID)
	c := contactIn(t, env.DB.Scoped(fixtures.OrScenariosID), fixtures.ContactOrScenariosBeaID)
	handSourcedEvent(t, env, c.ID, repeatTrigger, "evt-first", moment(300))
	handSourcedEvent(t, env, c.ID, repeatExit, "evt-refund", moment(100))

	handSourcedEvent(t, env, c.ID, repeatTrigger, "evt-second", moment(99))

	runs := byOrdinal(t, env, automationID, c.ID)
	sources := runSources(runs)
	require.Equal(t, []string{testStoredSource("evt-first"), testStoredSource("evt-second")}, sources)
	skipped := skippedOf(t, env, automationID, c.ID)
	assert.Empty(t, skipped)
}

// Under `again`, an Event handled again after the Enrollment it made ended and the next began is
// no new entry: it makes nothing and records no skip, and so is a Firing run again.
func TestAnEntryHandledAgainUnderAgainRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	automationID := int64(fixtures.AutomationRepeatsAgainID)
	c := contactIn(t, env.DB.Scoped(fixtures.OrScenariosID), fixtures.ContactOrScenariosBeaID)
	first := moment(300)
	handSourcedEvent(t, env, c.ID, repeatTrigger, "evt-first", first)
	handSourcedEvent(t, env, c.ID, repeatExit, "evt-refund", moment(280))
	made := enrollOnFiringResult(t, env, automationID, c.ID, fixtures.RuleFiringOrScenariosDoneID)

	handSourcedEvent(t, env, c.ID, repeatTrigger, "evt-first", first)
	again := enrollOnFiringResult(t, env, automationID, c.ID, fixtures.RuleFiringOrScenariosDoneID)

	assert.True(t, made.Enrolled)
	assert.Equal(t, automations.EnrollOnRuleResult{}, again)
	runs := byOrdinal(t, env, automationID, c.ID)
	firings := runFirings(runs)
	assert.Equal(t, []*int64{nil, new(int64(fixtures.RuleFiringOrScenariosDoneID))}, firings)
	skipped := skippedOf(t, env, automationID, c.ID)
	assert.Empty(t, skipped)
}
