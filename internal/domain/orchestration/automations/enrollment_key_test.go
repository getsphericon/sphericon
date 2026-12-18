package automations_test

import (
	"slices"
	"strconv"
	"testing"
	"time"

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
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The Enrollment key (ADR 0165): a version keyed by a property of its Trigger Event runs one
// Enrollment per value of it, so each order gets its own series in parallel, and an exit or goal
// Event carrying the property acts on the Enrollment of its value only.

const (
	// orderPlaced starts the Automation keyedAutomation gives under `once`, orderCancelled exits it and
	// orderPaid reaches its goal; the againOrder ones are those of the Automation under `again`.
	orderPlaced    = "keyed_order_placed"
	orderCancelled = "keyed_order_cancelled"
	orderPaid      = "keyed_order_paid"

	againOrderPlaced    = "keyed_again_placed"
	againOrderCancelled = "keyed_again_cancelled"
	againOrderPaid      = "keyed_again_paid"
)

// keyedAutomation is the fixture Automation keyed by order_id under the Entry policy: orderPlaced
// enrolls, orderCancelled exits, orderPaid reaches the goal, and its one Step, a month's wait, keeps
// an Enrollment active until then. Under `again` its Events are the againOrder ones.
func keyedAutomation(policy automationversion.EntryPolicy) int64 {
	return lo.Ternary[int64](policy == automationversion.EntryPolicyAgain, fixtures.AutomationKeyedAgainID, fixtures.AutomationKeyedOnceID)
}

// order hands the Automations a stored Event of the action for the Contact, occurred at, whose
// properties are props.
func order(t *testing.T, env *testhelper.TestEnv, contactID int64, action string, at time.Time, props map[string]any) {
	t.Helper()
	// test writes: the Event's arrival is the operation under test of every caller: it enrolls, exits or reaches the goal of the keyed Enrollments the caller asserts
	handStored(t, env, contactID, action, collected(contactID, action, at, props))
}

// keyed is the properties of an Event about the order.
func keyed(orderID any) map[string]any {
	return map[string]any{"order_id": orderID}
}

// statusByKey is the status of each of the Contact's Enrollments in the Automation, by its key
// value.
func statusByKey(t *testing.T, env *testhelper.TestEnv, automationID, contactID int64) map[string]automationrun.ProgressState {
	t.Helper()
	return lo.SliceToMap(runsOf(t, env, automationID, contactID), func(r *ent.AutomationRun) (string, automationrun.ProgressState) {
		return lo.FromPtr(r.KeyValue), r.ProgressState
	})
}

// runKeys is the key value of each Enrollment, in the order given.
func runKeys(runs []*ent.AutomationRun) []string {
	return lo.Map(runs, func(r *ent.AutomationRun, _ int) string { return lo.FromPtr(r.KeyValue) })
}

// reasonsOf is the reasons the Contact's skipped entries into the Automation record, oldest first.
func reasonsOf(t *testing.T, env *testhelper.TestEnv, automationID, contactID int64) []automationskippedentry.Reason {
	t.Helper()
	skipped := skippedOf(t, env, automationID, contactID)
	reasons := lo.Map(skipped, func(e *ent.AutomationSkippedEntry, _ int) automationskippedentry.Reason { return e.Reason })
	slices.Reverse(reasons)
	return reasons
}

// A triggering Event without the key's property enrolls no one and records `no_enrollment_key`.
func TestAnEventWithoutTheKeyPropertyRecordsNoEnrollmentKey(t *testing.T) {
	env := testhelper.Setup(t)
	automationID := keyedAutomation(automationversion.EntryPolicyOnce)
	c := contactIn(t, env.DB.Scoped(fixtures.OrScenariosID), fixtures.ContactOrScenariosBeaID)

	order(t, env, c.ID, orderPlaced, moment(10), map[string]any{"total": 30})

	runs := runsOf(t, env, automationID, c.ID)
	assert.Empty(t, runs)
	reasons := reasonsOf(t, env, automationID, c.ID)
	assert.Equal(t, []automationskippedentry.Reason{automationskippedentry.ReasonNoEnrollmentKey}, reasons)
}

func TestKeyedEnrollmentOutcomesPairWhenOrdersEndInReverse(t *testing.T) {
	env := testhelper.Setup(t)
	contact := contactIn(t, env.DB.Scoped(fixtures.OrScenariosID), fixtures.ContactOrScenariosBeaID)
	order(t, env, contact.ID, orderPlaced, moment(50), keyed("A"))
	order(t, env, contact.ID, orderPlaced, moment(40), keyed("B"))
	order(t, env, contact.ID, orderCancelled, moment(30), keyed("B"))
	order(t, env, contact.ID, orderPaid, moment(20), keyed("A"))
	order(t, env, contact.ID, orderCancelled, moment(10), keyed("A"))

	starts := testhelper.Queued[*orchestrationevents.EnrollmentChange](t, env, systemevent.AutomationEnrolled)
	exits := testhelper.Queued[*orchestrationevents.EnrollmentChange](t, env, systemevent.AutomationExited)
	goals := testhelper.Queued[*orchestrationevents.EnrollmentChange](t, env, systemevent.AutomationGoalReached)
	ids := func(changes []*orchestrationevents.EnrollmentChange) []string {
		return lo.Map(changes, func(change *orchestrationevents.EnrollmentChange, _ int) string {
			return change.EnrollmentID
		})
	}
	startIDs, exitIDs, goalIDs := ids(starts), ids(exits), ids(goals)
	paired := append(slices.Clone(goalIDs), exitIDs...)
	require.Equal(t, startIDs, paired)
	require.NotEmpty(t, goals)
	require.NotEmpty(t, exits)
	assert.NotEmpty(t, goals[0].EnrollmentID)
	assert.NotEqual(t, goals[0].EnrollmentID, exits[0].EnrollmentID)
	assert.Equal(t, starts[1].AutomationVersion, exits[0].AutomationVersion)
	assert.Equal(t, starts[1].AutomationID, exits[0].AutomationID)
	assert.Equal(t, "configured", exits[0].Reason)
	assert.Equal(t, orderCancelled, exits[0].DecidingAction)
	assert.Equal(t, orderPaid, goals[0].DecidingAction)
	assert.NotNil(t, exits[0].StepID)
}

// Keyed by order_id, orders A and B make two active Enrollments, each keeping its value; a cancel
// for A ends A's only, and a cancel without order_id ends every one left.
func TestEachOrderRunsItsOwnEnrollmentAndACancelEndsItsOwnOnly(t *testing.T) {
	env := testhelper.Setup(t)
	automationID := keyedAutomation(automationversion.EntryPolicyOnce)
	c := contactIn(t, env.DB.Scoped(fixtures.OrScenariosID), fixtures.ContactOrScenariosBeaID)
	order(t, env, c.ID, orderPlaced, moment(50), keyed("A"))
	order(t, env, c.ID, orderPlaced, moment(40), keyed("B"))
	order(t, env, c.ID, orderPlaced, moment(35), keyed("C"))
	afterTheOrders := statusByKey(t, env, automationID, c.ID)

	order(t, env, c.ID, orderCancelled, moment(30), keyed("A"))
	afterCancellingA := statusByKey(t, env, automationID, c.ID)
	order(t, env, c.ID, orderCancelled, moment(20), map[string]any{"reason": "account closed"})

	active := automationrun.ProgressStateActive
	assert.Equal(t, map[string]automationrun.ProgressState{"A": active, "B": active, "C": active}, afterTheOrders)
	assert.Equal(t, map[string]automationrun.ProgressState{"A": automationrun.ProgressStateExited, "B": active, "C": active}, afterCancellingA)
	exited := automationrun.ProgressStateExited
	afterTheCancels := statusByKey(t, env, automationID, c.ID)
	assert.Equal(t, map[string]automationrun.ProgressState{"A": exited, "B": exited, "C": exited}, afterTheCancels)
	skipped := skippedOf(t, env, automationID, c.ID)
	assert.Empty(t, skipped)
}

// A goal Event carrying the key reaches the goal of the Enrollment of its value only.
func TestAGoalEventWithTheKeyReachesTheGoalOfItsOwnEnrollmentOnly(t *testing.T) {
	env := testhelper.Setup(t)
	automationID := keyedAutomation(automationversion.EntryPolicyOnce)
	c := contactIn(t, env.DB.Scoped(fixtures.OrScenariosID), fixtures.ContactOrScenariosKeyedHolderID) // holds active Enrollments for orders A and B

	order(t, env, c.ID, orderPaid, moment(30), keyed("B"))

	statuses := statusByKey(t, env, automationID, c.ID)
	assert.Equal(t, map[string]automationrun.ProgressState{"A": automationrun.ProgressStateActive, "B": automationrun.ProgressStateGoalReached}, statuses)
}

// The module's Exit, which an unsubscribe from the Automation runs, ends every active Enrollment of
// the Contact in it, whatever its key value.
func TestExitEndsEveryKeyedEnrollmentOfTheContact(t *testing.T) {
	env := testhelper.Setup(t)
	automationID := keyedAutomation(automationversion.EntryPolicyOnce)
	c := contactIn(t, env.DB.Scoped(fixtures.OrScenariosID), fixtures.ContactOrScenariosKeyedHolderID) // holds active Enrollments for orders A and B

	// test writes: the exit is the operation under test: it must end every keyed enrollment of the Contact
	exited, err := env.ExitEnrollment(t.Context(), env.DB.Scoped(fixtures.OrScenariosID), automationID, c.ID)

	require.NoError(t, err)
	assert.True(t, exited)
	statuses := statusByKey(t, env, automationID, c.ID)
	assert.Equal(t, map[string]automationrun.ProgressState{"A": automationrun.ProgressStateExited, "B": automationrun.ProgressStateExited}, statuses)
}

// Under `once`, the same order never starts the series again, recording `once`, while a new order
// does: the Entry policy counts per key value.
func TestOnceCountsPerKeyValue(t *testing.T) {
	env := testhelper.Setup(t)
	automationID := keyedAutomation(automationversion.EntryPolicyOnce)
	c := contactIn(t, env.DB.Scoped(fixtures.OrScenariosID), fixtures.ContactOrScenariosBeaID)
	order(t, env, c.ID, orderPlaced, moment(50), keyed("A"))
	order(t, env, c.ID, orderCancelled, moment(40), keyed("A"))

	order(t, env, c.ID, orderPlaced, moment(30), keyed("A"))
	order(t, env, c.ID, orderPlaced, moment(20), keyed("C"))

	statuses := statusByKey(t, env, automationID, c.ID)
	assert.Equal(t, map[string]automationrun.ProgressState{"A": automationrun.ProgressStateExited, "C": automationrun.ProgressStateActive}, statuses)
	reasons := reasonsOf(t, env, automationID, c.ID)
	assert.Equal(t, []automationskippedentry.Reason{automationskippedentry.ReasonOnce}, reasons)
	runs := byOrdinal(t, env, automationID, c.ID)
	keys := runKeys(runs)
	require.Equal(t, []string{"A", "C"}, keys)
	assert.Equal(t, new("C"), runs[1].KeyValue)
	assert.Equal(t, 2, runs[1].Ordinal, "the ordinal counts the Contact's Enrollments of every key value")
}

// A second Event for an order whose Enrollment is active records `active_enrollment`, and under
// `again` the cooldown counts from the beginning of that order's previous Enrollment only.
func TestTheActiveEnrollmentAndTheCooldownCountPerKeyValue(t *testing.T) {
	env := testhelper.Setup(t)
	automationID := keyedAutomation(automationversion.EntryPolicyAgain)
	c := contactIn(t, env.DB.Scoped(fixtures.OrScenariosID), fixtures.ContactOrScenariosBeaID)
	order(t, env, c.ID, againOrderPlaced, moment(50), keyed("A"))
	order(t, env, c.ID, againOrderPlaced, moment(45), keyed("A"))
	order(t, env, c.ID, againOrderCancelled, moment(40), keyed("A"))

	order(t, env, c.ID, againOrderPlaced, moment(30), keyed("A"))
	order(t, env, c.ID, againOrderPlaced, moment(29), keyed("B"))

	reasons := reasonsOf(t, env, automationID, c.ID)
	assert.Equal(t, []automationskippedentry.Reason{automationskippedentry.ReasonActiveEnrollment, automationskippedentry.ReasonCooldown}, reasons)
	statuses := statusByKey(t, env, automationID, c.ID)
	assert.Equal(t, map[string]automationrun.ProgressState{"A": automationrun.ProgressStateExited, "B": automationrun.ProgressStateActive}, statuses)
}

// A keyed Automation allows a Contact 10 active Enrollments: the 11th concurrent order records
// `enrollment_ceiling`.
func TestTheEleventhConcurrentOrderRecordsTheCeiling(t *testing.T) {
	env := testhelper.Setup(t)
	automationID := keyedAutomation(automationversion.EntryPolicyOnce)
	c := contactIn(t, env.DB.Scoped(fixtures.OrScenariosID), fixtures.ContactOrScenariosBeaID)
	for i := range 10 {
		order(t, env, c.ID, orderPlaced, moment(100-i), keyed(i))
	}

	order(t, env, c.ID, orderPlaced, moment(50), keyed("eleventh"))

	want := map[string]automationrun.ProgressState{}
	for i := range 10 {
		want[strconv.Itoa(i)] = automationrun.ProgressStateActive
	}
	statuses := statusByKey(t, env, automationID, c.ID)
	assert.Equal(t, want, statuses)
	reasons := reasonsOf(t, env, automationID, c.ID)
	assert.Equal(t, []automationskippedentry.Reason{automationskippedentry.ReasonEnrollmentCeiling}, reasons)
}

// A keyed Automation allows a Contact 10 Enrollments begun in 24 hours, ended or not: the 11th
// records `enrollment_ceiling`, and once a day has passed since they began a new order enrolls.
func TestTheEleventhOrderBegunInADayRecordsTheCeiling(t *testing.T) {
	env := testhelper.Setup(t)
	automationID := keyedAutomation(automationversion.EntryPolicyOnce)
	c := contactIn(t, env.DB.Scoped(fixtures.OrScenariosID), fixtures.ContactOrScenariosBeaID)
	for i := range 10 {
		order(t, env, c.ID, orderPlaced, moment(200-i), keyed(i))
	}
	order(t, env, c.ID, orderCancelled, moment(150), nil)

	order(t, env, c.ID, orderPlaced, moment(100), keyed("eleventh"))
	order(t, env, c.ID, orderPlaced, moment(-25*60), keyed("next day"))

	reasons := reasonsOf(t, env, automationID, c.ID)
	assert.Equal(t, []automationskippedentry.Reason{automationskippedentry.ReasonEnrollmentCeiling}, reasons)
	want := map[string]automationrun.ProgressState{"next day": automationrun.ProgressStateActive}
	for i := range 10 {
		want[strconv.Itoa(i)] = automationrun.ProgressStateExited
	}
	byKey := statusByKey(t, env, automationID, c.ID)
	assert.Equal(t, want, byKey)
	assert.Equal(t, automationrun.ProgressStateActive, byKey["next day"])
}

// The key's value is the property's string form, exact for a number however large: two orders
// whose ids a float would not tell apart run apart, and a cancel of one ends its own only.
func TestANumericKeyIsKeptExactly(t *testing.T) {
	env := testhelper.Setup(t)
	automationID := keyedAutomation(automationversion.EntryPolicyOnce)
	c := contactIn(t, env.DB.Scoped(fixtures.OrScenariosID), fixtures.ContactOrScenariosBeaID)
	order(t, env, c.ID, orderPlaced, moment(50), keyed(int64(9007199254740993)))
	order(t, env, c.ID, orderPlaced, moment(40), keyed(int64(9007199254740992)))

	order(t, env, c.ID, orderCancelled, moment(30), keyed(int64(9007199254740993)))

	statuses := statusByKey(t, env, automationID, c.ID)
	assert.Equal(t, map[string]automationrun.ProgressState{
		"9007199254740993": automationrun.ProgressStateExited, "9007199254740992": automationrun.ProgressStateActive,
	}, statuses)
}

// A cancel of order A recorded after order B's Event occurred, but handled before B's entry, does
// not make B's Enrollment already ended: the check at entry narrows by the key too. A cancel
// without the key would.
func TestACancelOfAnotherOrderRecordedBeforeTheEntryDoesNotEndIt(t *testing.T) {
	env := testhelper.Setup(t)
	automationID := keyedAutomation(automationversion.EntryPolicyOnce)
	c := contactIn(t, env.DB.Scoped(fixtures.OrScenariosID), fixtures.ContactOrScenariosBeaID)
	order(t, env, c.ID, orderPlaced, moment(50), keyed("A"))
	order(t, env, c.ID, orderCancelled, moment(30), keyed("A"))

	order(t, env, c.ID, orderPlaced, moment(40), keyed("B"))
	order(t, env, c.ID, orderCancelled, moment(20), nil)
	order(t, env, c.ID, orderPlaced, moment(25), keyed("C"))

	statuses := statusByKey(t, env, automationID, c.ID)
	assert.Equal(t, map[string]automationrun.ProgressState{
		"A": automationrun.ProgressStateExited, "B": automationrun.ProgressStateExited, "C": automationrun.ProgressStateExited,
	}, statuses)
	runs := byOrdinal(t, env, automationID, c.ID)
	keys := runKeys(runs)
	require.Equal(t, []string{"A", "B", "C"}, keys)
	assert.Less(t, moment(20).Sub(lo.FromPtr(runs[1].EndedAt)).Abs(), time.Minute,
		"B ends on the cancel without the key, not on A's")
}

// enrollOnStored runs a Rule Firing's Enroll Action for the Contact in the Automation on the Event
// last stored of the action.
func enrollOnStored(t *testing.T, env *testhelper.TestEnv, automationID, contactID, firingID int64, action string) automations.EnrollOnRuleResult {
	t.Helper()
	stored := env.StoredEvents(t, action)
	require.NotEmpty(t, stored)
	// test writes: EnrollOnRule is the operation under test: every caller asserts whether it enrolled
	made, err := testhelper.Module[*automations.StepExecution](env).EnrollOnRule(t.Context(), env.DB.Scoped(fixtures.OrScenariosID),
		automations.EnrollOnRuleInput{AutomationID: automationID, ContactID: contactID, FiringID: firingID, SourceID: *stored[len(stored)-1].SourceID})
	require.NoError(t, err)
	return made
}

// A Rule's Enroll Action reads the key from the Event the Rule fired on, as the Trigger does: an
// Event with order_id makes the Enrollment of its value, one without records `no_enrollment_key`.
func TestARulesEnrollActionReadsTheKeyFromTheEventTheRuleFiredOn(t *testing.T) {
	env := testhelper.Setup(t)
	automationID := keyedAutomation(automationversion.EntryPolicyOnce)
	c := contactIn(t, env.DB.Scoped(fixtures.OrScenariosID), fixtures.ContactOrScenariosBeaID)
	require.NoError(t, env.Publisher().Publish(t.Context(), collected(c.ID, "order.reviewed", moment(30), keyed("R"))))
	made := enrollOnStored(t, env, automationID, c.ID, fixtures.RuleFiringOrScenariosDoneID, "order.reviewed")
	require.NoError(t, env.Publisher().Publish(t.Context(), collected(c.ID, "order.reviewed", moment(20), nil)))
	refused := enrollOnStored(t, env, automationID, c.ID, fixtures.RuleFiringOrScenariosPendingID, "order.reviewed")

	assert.Equal(t, automations.EnrollOnRuleResult{Enrolled: true}, made)
	assert.Equal(t, automations.EnrollOnRuleResult{Skipped: automationskippedentry.ReasonNoEnrollmentKey}, refused)
	statuses := statusByKey(t, env, automationID, c.ID)
	assert.Equal(t, map[string]automationrun.ProgressState{"R": automationrun.ProgressStateActive}, statuses)
}

// The Enrollment key is part of the definition: an edit of it alone writes the draft, a key is
// trimmed, and an edit of the Trigger without it or with a blank one removes it.
func TestTheEnrollmentKeyIsWrittenWithTheTriggerAndCheckedForForm(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.OrScenariosID)
	m := testhelper.Module[*automations.Module](env)
	automationID := keyedAutomation(automationversion.EntryPolicyOnce)
	revision := func() int64 { return testhelper.AutomationRevisionIn(ctx, t, s, automationID) }

	rekeyed, err := m.Update(ctx, s, automationID, automations.UpdateInput{
		Revision: new(revision()), Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: orderPlaced}}, Entry: &automations.Entry{Key: new(" invoice_id ")},
	})
	require.NoError(t, err)
	live, draft := versioneddefinition.LiveAndDraft(rekeyed)
	require.NotNil(t, draft)
	assert.Equal(t, new("order_id"), live.EnrollmentKey)
	assert.Equal(t, new("invoice_id"), draft.EnrollmentKey)

	unkeyed, err := m.Update(ctx, s, automationID, automations.UpdateInput{
		Revision: new(revision()), Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: orderPlaced}}, Entry: &automations.Entry{},
	})
	require.NoError(t, err)
	_, draft = versioneddefinition.LiveAndDraft(unkeyed)
	assert.Nil(t, draft.EnrollmentKey)

	blank, err := m.Update(ctx, s, automationID, automations.UpdateInput{
		Revision: new(revision()), Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: orderPlaced}}, Entry: &automations.Entry{Key: new("  ")},
	})
	require.NoError(t, err)
	_, draft = versioneddefinition.LiveAndDraft(blank)
	assert.Nil(t, draft.EnrollmentKey, "a blank key is none")
}

// The report counts the entries skipped for want of the key and past the ceiling, and each order's
// Enrollment of the Contact, beside the fixture Enrollments of KeyedHolder.
func TestTheReportCountsTheKeyedSkips(t *testing.T) {
	env := testhelper.Setup(t)
	automationID := keyedAutomation(automationversion.EntryPolicyOnce)
	c := contactIn(t, env.DB.Scoped(fixtures.OrScenariosID), fixtures.ContactOrScenariosBeaID)
	for i := range 10 {
		order(t, env, c.ID, orderPlaced, moment(100-i), keyed(i))
	}
	order(t, env, c.ID, orderPlaced, moment(50), keyed("eleventh"))
	order(t, env, c.ID, orderPlaced, moment(40), nil)

	report, err := testhelper.Module[*automations.Module](env).ReportOf(t.Context(), env.DB.Scoped(fixtures.OrScenariosID), automationID, automations.ReportInput{Period: automations.ReportPeriod7Days})

	require.NoError(t, err)
	current := report.Results.Current
	// Bea's ten, and the two of KeyedHolder's orders A and B the fixtures hold (AutomationRunKeyedOnceHolderA, B).
	assert.Equal(t, 12, current.Entered)
	assert.Equal(t, 2, current.Contacts)
	assert.Equal(t, automations.SkippedCounts{NoEnrollmentKey: 1, EnrollmentCeiling: 1}, current.Skipped)
}

func TestRemovingKeyKeepsEarlierEnrollmentsInEntryChecks(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.OrScenariosID)
	m := testhelper.Module[*automations.Module](env)
	id := keyedAutomation(automationversion.EntryPolicyOnce)
	contact := int64(fixtures.ContactOrScenariosKeyedHolderID)
	revision := testhelper.AutomationRevisionIn(ctx, t, s, id)
	// test writes: removing the key changes which prior Enrollments the next entry sees.
	a, err := m.Update(ctx, s, id, automations.UpdateInput{Revision: &revision, Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: orderPlaced}}, Entry: &automations.Entry{}})
	require.NoError(t, err)
	_, err = m.Publish(ctx, s, id, a.Revision)
	require.NoError(t, err)
	order(t, env, contact, orderPlaced, moment(10), nil)
	reasons := reasonsOf(t, env, id, contact)
	assert.Equal(t, []automationskippedentry.Reason{automationskippedentry.ReasonActiveEnrollment}, reasons)
}
