package automations_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationskippedentry"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/datetrigger"
	"github.com/getsphericon/sphericon/internal/kernel/localcalendar"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The date scheduler (ADR 0126), worked under the harness clock: an Automation's occurrences are
// decided by DecideOccurrences, the job its tick queues every minute. The scenarios are OrDated's
// (fixtures/workspaces.yml): its Contacts hold the birthdays and zones the tests read, and its
// Automations are live from the moment their test starts at, so a test moves the clock and ticks.
// A Contact with no time zone is read in the Workspace's, UTC while OrDated sets none.

// dateCase is an Instance whose clock a test moves, and its modules.
type dateCase struct {
	t        *testing.T
	env      *testhelper.TestEnv
	clock    *testhelper.Clock
	dated    *ent.Scoped
	module   *automations.Module
	steps    *automations.StepExecution
	contacts *contacts.Module
}

func newDateCase(t *testing.T, at time.Time) *dateCase {
	t.Helper()
	clock := testhelper.NewClock(at)
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	return &dateCase{
		t: t, env: env, clock: clock, dated: env.DB.Scoped(fixtures.OrDatedID),
		module: testhelper.Module[*automations.Module](env), steps: testhelper.Module[*automations.StepExecution](env),
		contacts: testhelper.Module[*contacts.Module](env),
	}
}

// at is a moment in UTC.
func at(year int, month time.Month, day, hour, minute int) time.Time {
	return time.Date(year, month, day, hour, minute, 0, 0, time.UTC)
}

// birthday is a yearly date Trigger on the birthday, offset days from it, at the local time.
func birthday(offset int, localTime string) datetrigger.Date {
	return datetrigger.Date{Field: datetrigger.Field{Kind: datetrigger.Birthday}, Recurrence: localcalendar.Yearly, OffsetDays: offset, LocalTime: localTime}
}

// publish publishes the Automation at the clock's now. Only the test of what a publication's moment decides
// calls it: every other test starts from an Automation already live.
func (c *dateCase) publish(id int64) {
	c.t.Helper()
	ctx := c.t.Context()
	// test writes: the Publish is the operation under test: the moment of a publication starts the span whose occurrences are decided (ADR 0126)
	_, err := c.module.Publish(ctx, c.dated, id, testhelper.AutomationRevisionIn(ctx, c.t, c.dated, id))
	require.NoError(c.t, err)
}

// tickAt moves the clock to the moment and runs the scheduler's decision of the Automation.
func (c *dateCase) tickAt(id int64, now time.Time) {
	c.t.Helper()
	c.clock.Set(now)
	require.NoError(c.t, c.steps.DecideOccurrences(c.t.Context(), c.dated, id))
}

// write changes the Contact through the contacts module, in ctx: its Core and, when given, its
// Custom fields. A test calls it only when the write is the operation under test, and says why.
func (c *dateCase) write(ctx context.Context, contactID int64, core contacts.Core, fields map[string]any) {
	c.t.Helper()
	held, err := c.env.Unscoped.Contact.Get(ctx, contactID)
	require.NoError(c.t, err)
	in := contacts.UpdateInput{Core: core, Revision: new(held.Revision)}
	if fields != nil {
		in.CustomFields = patch.Set(fields)
	}
	// test writes: the write of a Contact's date or zone is the operation under test of each test that calls this helper, which says what it changes
	_, err = c.contacts.Update(ctx, c.dated, contactID, in)
	require.NoError(c.t, err)
}

// born sets the Contact's birthday and time zone (none when empty), as an /api write does. A test calls it only
// when the write is the operation under test, and says why.
func (c *dateCase) born(contactID int64, day time.Time, zone string) {
	c.t.Helper()
	tz := patch.Clear[string]()
	if zone != "" {
		tz = patch.Set(zone)
	}
	c.write(c.t.Context(), contactID, contacts.Core{Birthday: patch.Set(day), TimeZone: tz}, nil)
}

// beganAt is when each of the Contact's Enrollments in the Automation began, in UTC.
func (c *dateCase) beganAt(id, contactID int64) []time.Time {
	c.t.Helper()
	return lo.Map(runsOf(c.t, c.env, id, contactID), func(r *ent.AutomationRun, _ int) time.Time { return r.BeganAt.UTC() })
}

// skips is why each of the Contact's occurrences in the Automation was skipped.
func (c *dateCase) skips(id, contactID int64) []automationskippedentry.Reason {
	c.t.Helper()
	page, err := testhelper.Module[*automations.Module](c.env).SkippedEntries(c.t.Context(), c.env.DB.Scoped(fixtures.OrDatedID),
		pagination.Params{Page: 1, PageSize: 100}, automations.SkippedEntriesFilter{AutomationID: id, ContactID: contactID})
	require.NoError(c.t, err)
	return lo.Map(page.Items, func(e *ent.AutomationSkippedEntry, _ int) automationskippedentry.Reason { return e.Reason })
}

// A yearly birthday Trigger at 10:00 enrolls a Berlin Contact at 10:00 Berlin time and a Contact
// with no zone at 10:00 in the Workspace's, each Enrollment beginning then with no triggering Event.
func TestADateTriggerEnrollsAtTheLocalTimeOfEachContact(t *testing.T) {
	c := newDateCase(t, at(2027, time.March, 13, 12, 0))
	id := int64(fixtures.AutomationOrDatedBirthdayID)

	c.tickAt(id, at(2027, time.March, 14, 9, 30))
	berlinFirst, localFirst := c.beganAt(id, fixtures.ContactOrDatedBerlinID), c.beganAt(id, fixtures.ContactOrDatedLocalID)
	c.tickAt(id, at(2027, time.March, 14, 10, 1))
	runs := runsOf(t, c.env, id, fixtures.ContactOrDatedLocalID)

	assert.Equal(t, []time.Time{at(2027, time.March, 14, 9, 0)}, berlinFirst, "10:00 CET")
	assert.Empty(t, localFirst)
	localBegan := c.beganAt(id, fixtures.ContactOrDatedLocalID)
	assert.Equal(t, []time.Time{at(2027, time.March, 14, 10, 0)}, localBegan)
	began := lo.Map(runs, func(r *ent.AutomationRun, _ int) time.Time { return r.BeganAt.UTC() })
	require.Equal(t, []time.Time{at(2027, time.March, 14, 10, 0)}, began)
	assert.Nil(t, runs[0].EventAction, "no Event began it")
	assert.Empty(t, runs[0].EventProperties)
}

// "3 days before" a 2 January birthday enrolls on 30 December, for the new anniversary year, and a
// second tick that day enrolls no one.
func TestADateTriggerCountsTheAnniversaryYearOfTheDateTheOffsetCountsFrom(t *testing.T) {
	c := newDateCase(t, at(2026, time.December, 29, 12, 0))
	id := int64(fixtures.AutomationOrDatedEarlyID)

	c.tickAt(id, at(2026, time.December, 30, 10, 5))
	c.tickAt(id, at(2026, time.December, 30, 18, 0))
	runs := runsOf(t, c.env, id, fixtures.ContactOrDatedJanuaryID)

	began := lo.Map(runs, func(r *ent.AutomationRun, _ int) time.Time { return r.BeganAt.UTC() })
	require.Equal(t, []time.Time{at(2026, time.December, 30, 10, 0)}, began)
	assert.Equal(t, new(datetrigger.Stored(datetrigger.Yearly{Year: 2027})), runs[0].Occurrence)
}

// A Contact enrolled for this year whose birthday is then moved to a later day this year is not
// enrolled again this year.
func TestADateCorrectedAfterItsYearEnrolledEnrollsNoOneAgain(t *testing.T) {
	c := newDateCase(t, at(2027, time.March, 13, 12, 0))
	id := int64(fixtures.AutomationOrDatedBirthdayID)
	c.tickAt(id, at(2027, time.March, 14, 10, 5))

	// test writes: the correction of the birthday after the Enrollment is the operation under test: it moves this year's occurrence, which enrolls no one again
	c.born(fixtures.ContactOrDatedLocalID, at(1990, time.March, 20, 0, 0), "")
	c.tickAt(id, at(2027, time.March, 20, 10, 5))

	assert.Equal(t, []time.Time{at(2027, time.March, 14, 10, 0)}, c.beganAt(id, fixtures.ContactOrDatedLocalID))
}

// An occurrence while last year's Enrollment is still active is skipped as `active_enrollment`;
// once it has ended, the next anniversary year enrolls the Contact again.
func TestAnOccurrenceDuringLastYearsEnrollmentIsSkippedUntilItEnds(t *testing.T) {
	c := newDateCase(t, at(2027, time.March, 13, 12, 0))
	id := int64(fixtures.AutomationOrDatedBirthdayID)
	c.tickAt(id, at(2027, time.March, 14, 10, 5))

	c.tickAt(id, at(2028, time.March, 14, 10, 5))
	skipped := c.skips(id, fixtures.ContactOrDatedLocalID)
	var exited bool
	// test writes: the Exit under test ends last year's Enrollment, after which the next anniversary year enrolls the Contact again
	err := c.env.Bus.WithinScopedTx(t.Context(), c.dated, func(ts *ent.Scoped, _ events.Publisher) (err error) {
		exited, err = c.module.Exit(t.Context(), ts, id, fixtures.ContactOrDatedLocalID)
		return err
	})
	require.NoError(t, err)
	c.tickAt(id, at(2029, time.March, 14, 10, 5))

	assert.Equal(t, []automationskippedentry.Reason{automationskippedentry.ReasonActiveEnrollment}, skipped)
	assert.True(t, exited)
	assert.Equal(t, []time.Time{at(2027, time.March, 14, 10, 0), at(2029, time.March, 14, 10, 0)}, c.beganAt(id, fixtures.ContactOrDatedLocalID))
}

// An occurrence skipped as `active_enrollment` stays decided: once last year's Enrollment has
// ended, a birthday moved to a later day of the same year enrolls no one for that year.
func TestAnOccurrenceSkippedForAnActiveEnrollmentStaysDecided(t *testing.T) {
	c := newDateCase(t, at(2027, time.March, 13, 12, 0))
	id := int64(fixtures.AutomationOrDatedBirthdayID)
	c.tickAt(id, at(2027, time.March, 14, 10, 5))
	c.tickAt(id, at(2028, time.March, 14, 10, 5))
	// test writes: the Exit ends last year's Enrollment: the skipped occurrence must stay decided after it, which the test checks
	err := c.env.Bus.WithinScopedTx(t.Context(), c.dated, func(ts *ent.Scoped, _ events.Publisher) error {
		_, err := c.module.Exit(t.Context(), ts, id, fixtures.ContactOrDatedLocalID)
		return err
	})
	require.NoError(t, err)

	c.clock.Set(at(2028, time.March, 14, 11, 0))
	// test writes: moving the birthday to a later day of the year is the operation under test: the occurrence it makes is already decided
	c.born(fixtures.ContactOrDatedLocalID, at(1990, time.March, 15, 0, 0), "")
	c.tickAt(id, at(2028, time.March, 15, 10, 5))

	assert.Equal(t, []time.Time{at(2027, time.March, 14, 10, 0)}, c.beganAt(id, fixtures.ContactOrDatedLocalID))
	assert.Equal(t, []automationskippedentry.Reason{automationskippedentry.ReasonActiveEnrollment}, c.skips(id, fixtures.ContactOrDatedLocalID))
}

// A once Trigger on a datetime Custom field enrolls the Contact once: a later tick, and a corrected
// date still ahead, enroll no one again.
func TestAOnceDateEnrollsOnce(t *testing.T) {
	c := newDateCase(t, at(2027, time.March, 19, 12, 0))
	id := int64(fixtures.AutomationOrDatedTrialEndsID)

	c.tickAt(id, at(2027, time.March, 20, 10, 5))
	c.tickAt(id, at(2027, time.March, 21, 10, 5))
	// test writes: the correction of the date, still ahead, after the Enrollment is the operation under test: a once date enrolls no one again
	c.write(t.Context(), fixtures.ContactOrDatedTrialID, contacts.Core{}, map[string]any{fixtures.CustomFieldOrDatedTrialEndsKey: "2027-04-01"})
	c.tickAt(id, at(2027, time.April, 1, 10, 5))

	assert.Equal(t, []time.Time{at(2027, time.March, 20, 10, 0)}, c.beganAt(id, fixtures.ContactOrDatedTrialID))
}

// A Contact's time zone changed before today's occurrence moves it to the new zone's local time,
// and a Workspace time zone change moves the occurrences of the Contacts without one.
func TestATimeZoneChangeMovesTheOccurrencesNotReached(t *testing.T) {
	c := newDateCase(t, at(2027, time.March, 13, 12, 0))
	id := int64(fixtures.AutomationOrDatedBirthdayID)
	c.tickAt(id, at(2027, time.March, 13, 20, 0))

	// test writes: the change of the Contact's zone is the operation under test: it moves the occurrence to the new zone's 10:00
	c.born(fixtures.ContactOrDatedBerlinID, at(1990, time.March, 14, 0, 0), "Asia/Tokyo")
	ws, err := c.dated.Workspace(t.Context())
	require.NoError(t, err)
	// test writes: the change of the Workspace's zone is the operation under test: it moves the occurrences of the Contacts without a zone
	_, err = testhelper.Module[*workspaces.Module](c.env).SetTimezone(t.Context(), c.dated, new(ws.Revision), "America/New_York")
	require.NoError(t, err)
	c.tickAt(id, at(2027, time.March, 14, 1, 5))
	c.tickAt(id, at(2027, time.March, 14, 14, 5))

	assert.Equal(t, []time.Time{at(2027, time.March, 14, 1, 0)}, c.beganAt(id, fixtures.ContactOrDatedBerlinID), "10:00 in Tokyo")
	assert.Equal(t, []time.Time{at(2027, time.March, 14, 14, 0)}, c.beganAt(id, fixtures.ContactOrDatedLocalID), "10:00 EDT")
}

// A Contact's time zone changed after it was enrolled this year moves this year's occurrence to a
// moment not reached yet, which enrolls no one again: the occurrence is the anniversary year's.
func TestATimeZoneChangedAfterThisYearsEnrollmentEnrollsNoOneAgain(t *testing.T) {
	c := newDateCase(t, at(2027, time.March, 13, 12, 0))
	id := int64(fixtures.AutomationOrDatedBirthdayID)
	c.tickAt(id, at(2027, time.March, 14, 9, 5))

	// test writes: the change of the Contact's zone after its Enrollment is the operation under test: it moves this year's occurrence, which enrolls no one again
	c.born(fixtures.ContactOrDatedBerlinID, at(1990, time.March, 14, 0, 0), "America/New_York")
	c.tickAt(id, at(2027, time.March, 14, 14, 5))

	assert.Equal(t, []time.Time{at(2027, time.March, 14, 9, 0)}, c.beganAt(id, fixtures.ContactOrDatedBerlinID), "10:00 CET, once")
	assert.Empty(t, c.skips(id, fixtures.ContactOrDatedBerlinID))
}

// Publishing after an occurrence earlier the same day enrolls no one for it, and deactivating across
// an occurrence and publishing again enrolls no one for it and counts it as no `missed`.
func TestOnlyOccurrencesOfTheActiveSpanEnroll(t *testing.T) {
	c := newDateCase(t, at(2027, time.March, 14, 12, 0))
	id := int64(fixtures.AutomationOrDatedBirthdayDraftID)
	c.publish(id)
	c.tickAt(id, at(2027, time.March, 14, 12, 5))
	afterPublish := c.beganAt(id, fixtures.ContactOrDatedLocalID)

	// test writes: the Deactivate under test stops the span, so that the occurrence across it is in no span
	_, err := c.module.Deactivate(t.Context(), c.dated, id)
	require.NoError(t, err)
	c.clock.Set(at(2028, time.March, 14, 12, 0))
	c.publish(id)
	c.tickAt(id, at(2028, time.March, 14, 12, 5))

	assert.Empty(t, afterPublish)
	assert.Empty(t, c.beganAt(id, fixtures.ContactOrDatedLocalID))
	assert.Empty(t, c.skips(id, fixtures.ContactOrDatedLocalID))
}

// An occurrence the scheduler reaches 30 hours late is `missed`; 20 hours late it enrolls.
func TestAnOccurrenceReachedLateEnrollsWithin24Hours(t *testing.T) {
	c := newDateCase(t, at(2027, time.March, 13, 12, 0))
	id := int64(fixtures.AutomationOrDatedBirthdayID)

	c.tickAt(id, at(2027, time.March, 15, 16, 0))

	assert.Empty(t, c.beganAt(id, fixtures.ContactOrDatedLocalID))
	assert.Equal(t, []automationskippedentry.Reason{automationskippedentry.ReasonMissed}, c.skips(id, fixtures.ContactOrDatedLocalID), "30 hours late")
	assert.Equal(t, []time.Time{at(2027, time.March, 14, 20, 0)}, c.beganAt(id, fixtures.ContactOrDatedHonoluluID), "10:00 in Honolulu, 20 hours late")
}

// A Contact created with today's birthday two hours after its 10:00 enrolls by the late path; one
// created 30 hours after it has no occurrence this year, and counts no `missed`.
func TestAContactCreatedWithADateSetLateEnrollsWithin24Hours(t *testing.T) {
	c := newDateCase(t, at(2027, time.March, 13, 12, 0))
	ctx := t.Context()
	day := at(1990, time.March, 14, 0, 0)
	id := int64(fixtures.AutomationOrDatedBirthdayID)
	c.tickAt(id, at(2027, time.March, 14, 11, 59))

	c.clock.Set(at(2027, time.March, 14, 12, 0))
	// test writes: the Contact's create under test: a birthday set on creation is found by the date scheduler
	early, err := c.contacts.Create(ctx, c.dated, contact.SourceAPI, contacts.CreateInput{Email: new("early@example.com"), Birthday: &day})
	require.NoError(t, err)
	c.tickAt(id, at(2027, time.March, 14, 12, 1))
	c.tickAt(id, at(2027, time.March, 15, 15, 59))
	c.clock.Set(at(2027, time.March, 15, 16, 0))
	// test writes: the Contact's create under test: a birthday set on creation is found by the date scheduler
	late, err := c.contacts.Create(ctx, c.dated, contact.SourceAPI, contacts.CreateInput{Email: new("late@example.com"), Birthday: &day})
	require.NoError(t, err)
	c.tickAt(id, at(2027, time.March, 15, 16, 1))

	assert.Equal(t, []time.Time{at(2027, time.March, 14, 10, 0)}, c.beganAt(id, early.ID), "created 2 hours after")
	assert.Empty(t, c.beganAt(id, late.ID), "created 30 hours after")
	assert.Empty(t, c.skips(id, late.ID))
}

// 29 February enrolls on 28 February in a common year, and 02:30 on the day the clocks spring
// forward enrolls at 03:00, the first moment after the gap.
func TestADateTriggerKeepsTheCalendarRules(t *testing.T) {
	c := newDateCase(t, at(2027, time.February, 27, 12, 0))
	leap := int64(fixtures.AutomationOrDatedBirthdayFebID)
	gap := int64(fixtures.AutomationOrDatedGapID)

	c.tickAt(leap, at(2027, time.February, 28, 10, 5))
	c.tickAt(gap, at(2027, time.March, 28, 1, 5))

	assert.Equal(t, []time.Time{at(2027, time.February, 28, 10, 0)}, c.beganAt(leap, fixtures.ContactOrDatedLeapID))
	assert.Equal(t, []time.Time{at(2027, time.March, 28, 1, 0)}, c.beganAt(gap, fixtures.ContactOrDatedGapBerlinID), "03:00 CEST")
}

// A birthday set to today through an Agent connection without mcp:send enrolls no one at its occurrence
// and records `send_locked`; the same value written again without the mark changes nothing, a new
// value written without it within 24 hours after the occurrence enrolls it, and a clean value
// written later enrolls the next year's occurrence.
func TestASendLockedDateEnrollsNoOneUntilAWriteWithoutTheMark(t *testing.T) {
	c := newDateCase(t, at(2027, time.March, 13, 12, 0))
	id := int64(fixtures.AutomationOrDatedBirthdayID)
	// The fixtures hold both Contacts' birthday, 14 March 1990, written without mcp:send: locked.

	c.tickAt(id, at(2027, time.March, 14, 10, 5))
	held := c.skips(id, fixtures.ContactOrDatedLockedFirstID)
	// test writes: the same value written again without the mark is the operation under test: it changes nothing
	c.born(fixtures.ContactOrDatedLockedFirstID, at(1990, time.March, 14, 0, 0), "")
	c.tickAt(id, at(2027, time.March, 14, 12, 0))
	same := c.beganAt(id, fixtures.ContactOrDatedLockedFirstID)
	// test writes: a new value written without the mark within 24 hours after the occurrence is the operation under test: it lifts the lock and enrolls
	c.born(fixtures.ContactOrDatedLockedFirstID, at(1991, time.March, 14, 0, 0), "")
	c.tickAt(id, at(2027, time.March, 14, 14, 0))
	c.clock.Set(at(2027, time.March, 20, 12, 0))
	// test writes: a clean value written later is the operation under test: it enrolls the next year's occurrence
	c.born(fixtures.ContactOrDatedLockedSecondID, at(1991, time.March, 14, 0, 0), "")
	c.tickAt(id, at(2028, time.March, 14, 10, 5))

	assert.Equal(t, []automationskippedentry.Reason{automationskippedentry.ReasonSendLocked}, held)
	assert.Empty(t, same, "the same value written again lifts nothing")
	assert.Equal(t, []time.Time{at(2027, time.March, 14, 10, 0)}, c.beganAt(id, fixtures.ContactOrDatedLockedFirstID))
	assert.Equal(t, []automationskippedentry.Reason{automationskippedentry.ReasonSendLocked}, c.skips(id, fixtures.ContactOrDatedLockedSecondID), "this year's")
	assert.Equal(t, []time.Time{at(2028, time.March, 14, 10, 0)}, c.beganAt(id, fixtures.ContactOrDatedLockedSecondID), "next year's, written clean")
}

// A date written during a scheduler outage more than 24 hours after its occurrence is a date set
// late (decision 15 of #1613): it has no occurrence this year and counts no `missed`, while a date
// in place at its occurrence is `missed`.
func TestADateWrittenDuringAnOutageAfterItsOccurrenceIsNotMissed(t *testing.T) {
	c := newDateCase(t, at(2027, time.March, 13, 12, 0))
	id := int64(fixtures.AutomationOrDatedBirthdayID)
	c.tickAt(id, at(2027, time.March, 13, 12, 5))

	c.clock.Set(at(2027, time.March, 15, 12, 0))
	// test writes: the birthday written 26 hours after its occurrence is the operation under test: a date set late has no occurrence this year
	c.born(fixtures.ContactOrDatedUndatedID, at(1990, time.March, 14, 0, 0), "")
	c.tickAt(id, at(2027, time.March, 15, 16, 0))

	assert.Empty(t, c.beganAt(id, fixtures.ContactOrDatedUndatedID))
	assert.Empty(t, c.skips(id, fixtures.ContactOrDatedUndatedID), "written 26 hours after its occurrence")
	assert.Equal(t, []automationskippedentry.Reason{automationskippedentry.ReasonMissed}, c.skips(id, fixtures.ContactOrDatedLocalID))
}

// The send lock follows the stored value of the date (ADR 0132 as amended by ADR 0126): a write
// without the mark that changes the value lifts it, even when the value's date in UTC stays the same.
func TestAWriteWithoutTheMarkThatChangesTheValueLiftsTheSendLock(t *testing.T) {
	c := newDateCase(t, at(2027, time.March, 19, 12, 0))
	id := int64(fixtures.AutomationOrDatedTrialEndsID)
	// test writes: the write without the mark of another value is the operation under test: it lifts the lock the fixture's date holds
	c.write(t.Context(), fixtures.ContactOrDatedTrialLockedID, contacts.Core{}, map[string]any{fixtures.CustomFieldOrDatedTrialEndsKey: "2027-03-20T09:00:00Z"})

	c.tickAt(id, at(2027, time.March, 20, 10, 5))

	assert.Equal(t, []time.Time{at(2027, time.March, 20, 10, 0)}, c.beganAt(id, fixtures.ContactOrDatedTrialLockedID))
	assert.Empty(t, c.skips(id, fixtures.ContactOrDatedTrialLockedID))
}

// After an outage of years each year's occurrence is decided `missed` once, and a tick that comes
// round again records none twice.
func TestEveryOccurrenceOfAnOutageIsMissedOnce(t *testing.T) {
	c := newDateCase(t, at(2027, time.March, 13, 12, 0))
	id := int64(fixtures.AutomationOrDatedBirthdayID)

	c.tickAt(id, at(2034, time.March, 15, 12, 0))
	c.tickAt(id, at(2034, time.March, 15, 12, 5))

	assert.Equal(t, slices.Repeat([]automationskippedentry.Reason{automationskippedentry.ReasonMissed}, 8), c.skips(id, fixtures.ContactOrDatedLocalID))
	assert.Empty(t, c.beganAt(id, fixtures.ContactOrDatedLocalID))
}

// A time zone change that moves an occurrence not yet reached to a moment already past, eastward,
// enrolls it by the late path and counts no `missed` (decision 12 of #1613): the Workspace's, for a
// Contact without a zone, as the Contact's own.
func TestAnOccurrenceAZoneChangeMovesIntoThePastEnrollsLate(t *testing.T) {
	c := newDateCase(t, at(2027, time.March, 13, 12, 0))
	id := int64(fixtures.AutomationOrDatedBirthdayID)
	c.tickAt(id, at(2027, time.March, 14, 5, 0))

	ws, err := c.dated.Workspace(t.Context())
	require.NoError(t, err)
	// test writes: the change of the Workspace's zone is the operation under test: it moves an occurrence into the past, which enrolls by the late path
	_, err = testhelper.Module[*workspaces.Module](c.env).SetTimezone(t.Context(), c.dated, new(ws.Revision), "Asia/Tokyo")
	require.NoError(t, err)
	// test writes: the change of the Contact's zone is the operation under test: it moves an occurrence into the past, which enrolls by the late path
	c.born(fixtures.ContactOrDatedLondonID, at(1990, time.March, 14, 0, 0), "Asia/Kolkata")
	c.tickAt(id, at(2027, time.March, 14, 5, 5))

	assert.Equal(t, []time.Time{at(2027, time.March, 14, 1, 0)}, c.beganAt(id, fixtures.ContactOrDatedLocalID), "10:00 in Tokyo")
	assert.Equal(t, []time.Time{at(2027, time.March, 14, 4, 30)}, c.beganAt(id, fixtures.ContactOrDatedLondonID), "10:00 in Kolkata")
	assert.Empty(t, c.skips(id, fixtures.ContactOrDatedLocalID))
	assert.Empty(t, c.skips(id, fixtures.ContactOrDatedLondonID))
}

// contactsRead records the id of every Contact a query of the Instance returns from now on.
func (c *dateCase) contactsRead() *[]int64 {
	c.t.Helper()
	read := new([]int64)
	c.env.Unscoped.Contact.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			v, err := next.Query(ctx, q)
			rows, _ := v.([]*ent.Contact)
			*read = append(*read, lo.Map(rows, func(r *ent.Contact, _ int) int64 { return r.ID })...)
			return v, err
		})
	}))
	return read
}

// The scheduler reads only the Contacts whose date falls in the band of its window: a birthday
// half a year away is never read, on the path of the occurrences reached and on the path of the
// dates set late, while today's enrolls.
func TestADateFarOutsideTheWindowIsNeverRead(t *testing.T) {
	c := newDateCase(t, at(2027, time.March, 13, 12, 0))
	id := int64(fixtures.AutomationOrDatedBirthdayID)
	read := c.contactsRead()

	c.tickAt(id, at(2027, time.March, 14, 10, 5))
	c.tickAt(id, at(2027, time.March, 14, 10, 6))

	assert.Contains(t, *read, int64(fixtures.ContactOrDatedLocalID))
	assert.NotContains(t, *read, int64(fixtures.ContactOrDatedFarID))
	assert.Equal(t, []time.Time{at(2027, time.March, 14, 10, 0)}, c.beganAt(id, fixtures.ContactOrDatedLocalID))
}

// Every writer of a Contact keeps the dates the scheduler finds it by: a Contact created with a
// birthday, one an Identify creates with it and one an Identify gives it are enrolled, and one whose
// birthday is cleared is not.
func TestADateEveryContactWriterSetsIsFound(t *testing.T) {
	c := newDateCase(t, at(2027, time.March, 13, 12, 0))
	ctx := t.Context()
	day := at(1990, time.March, 14, 0, 0)
	// test writes: the Contact's create under test: a birthday set on creation is found by the date scheduler
	created, err := c.contacts.Create(ctx, c.dated, contact.SourceAPI, contacts.CreateInput{Email: new("born@example.com"), Birthday: &day})
	require.NoError(t, err)
	// test writes: the Identify's create under test: a birthday set on creation is found by the date scheduler
	identified, err := c.contacts.Upsert(ctx, c.dated, contact.SourceAPI, contacts.UpsertInput{Email: new("identified@example.com"), Birthday: patch.Set(day)})
	require.NoError(t, err)
	// test writes: the Identify's update under test: a birthday it gives an existing Contact is found by the date scheduler
	enriched, err := c.contacts.Upsert(ctx, c.dated, contact.SourceAPI, contacts.UpsertInput{Email: new(fixtures.ContactOrDatedUndatedEmail), Birthday: patch.Set(day)})
	require.NoError(t, err)
	// test writes: the clearing of the birthday is the operation under test: a Contact whose birthday is cleared is not found
	c.write(ctx, fixtures.ContactOrDatedLocalID, contacts.Core{Birthday: patch.Clear[time.Time]()}, nil)
	id := int64(fixtures.AutomationOrDatedBirthdayID)

	c.tickAt(id, at(2027, time.March, 14, 10, 5))

	began := []time.Time{at(2027, time.March, 14, 10, 0)}
	assert.Equal(t, began, c.beganAt(id, created.ID), "created")
	assert.Equal(t, began, c.beganAt(id, identified.Contact.ID), "created by an Identify")
	assert.Equal(t, began, c.beganAt(id, enriched.Contact.ID), "given it by an Identify")
	assert.Equal(t, int64(fixtures.ContactOrDatedUndatedID), enriched.Contact.ID)
	assert.Empty(t, c.beganAt(id, fixtures.ContactOrDatedLocalID), "cleared")
}

// The report counts a date Trigger's occurrences as it counts any entry (ADR 0126): one tick that
// enrolls Carol, skips Bob as `active_enrollment` (last year's Enrollment still waits), finds
// Alice's occurrence 30 hours late and holds the locked Contact's send-locked date shows each, the
// Enrollment entered and each skip by its reason. Carol lives in Chicago, where her 2026 occurrence
// fell after the first tick, so she is enrolled by the second; no other birthday of OrDated falls in
// the period.
func TestTheReportCountsTheOccurrencesOfADateTriggerByOutcome(t *testing.T) {
	c := newDateCase(t, at(2026, time.September, 8, 12, 0))
	id := int64(fixtures.AutomationOrDatedBirthdaySeptemberID)
	c.tickAt(id, at(2026, time.September, 10, 10, 5))

	c.tickAt(id, at(2027, time.September, 10, 16, 0))
	report, err := c.module.ReportOf(t.Context(), c.dated, id, automations.ReportPeriod7Days)
	require.NoError(t, err)

	assert.Equal(t, 1, report.Results.Current.Entered)
	assert.Equal(t, 1, report.Results.Current.Contacts)
	assert.Equal(t, automations.SkippedCounts{ActiveEnrollment: 1, Missed: 1, SendLocked: 1}, report.Results.Current.Skipped)
}
