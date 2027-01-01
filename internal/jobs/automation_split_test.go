package jobs_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/datetrigger"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
)

// The Split of these tests and its paths. Its id is pinned: a Contact's draw at a Split is a hash
// of the Contact's id, the Split's id and the Enrollment's ordinal (computed apart from the code
// with shasum), and at this id Alice's first Enrollment draws 39, Bob's first 96 and Alice's
// second 91. Of a 50/50 Split, 0 to 49 take the first path, the variant, and 50 to 99 the second,
// the holdout.
var (
	pinnedSplitID = automationstep.MustParseID("5c1d0e2f-8a4b-4c3d-9e2f-000000000006")
	variantPathID = automationstep.MustParseID("5c1d0e2f-8a4b-4c3d-9e2f-000000000101")
	holdoutPathID = automationstep.MustParseID("5c1d0e2f-8a4b-4c3d-9e2f-000000000102")
)

// fiftyFifty is a Split of the pinned id whose first path, of weight 50, sends an email and whose
// second, of weight 50, is an empty holdout.
func fiftyFifty() automationstep.Step {
	return automationstep.Step{ID: pinnedSplitID, Payload: automationstep.Split{ConversionWindowDays: 7, Paths: []automationstep.SplitPath{
		{ID: variantPathID, Weight: 50, Steps: []automationstep.Step{
			automationstep.New(automationstep.Email{Subject: "Try this", Doc: paragraphDoc("A variant.")}),
		}},
		{ID: holdoutPathID, Weight: 50, Steps: []automationstep.Step{}},
	}}}
}

// enterSplitAt hands the Contact's trigger of each fixture Automation, occurred at, to the Automations
// of Acme.
func enterSplitAt(t *testing.T, env *testhelper.TestEnv, contactID int64, at time.Time, automationIDs ...int64) {
	t.Helper()
	for _, id := range automationIDs {
		in := automations.OnEventInput{ContactID: contactID, Event: automations.Event{Action: triggerOf(t, env, id), OccurredAt: at}}
		// test writes: the trigger Event, occurring at the given time, is the entry under test: each Split Automation must draw a path for the Contact on it
		occurrence := testhelper.PublishedAutomationOccurrence(t.Context(), t, env, fixtures.AcmeID, in)
		// test writes: apply the occurrence whose effect on Enrollment is asserted below.
		require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(t.Context(), scoped.New(env.DB, fixtures.AcmeID), occurrence))
	}
}

// sentBy is the subjects of the email the Enrollment sent.
func sentBy(t *testing.T, env *testhelper.TestEnv, runID int64) []string {
	t.Helper()
	msgs := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).AllX(t.Context())
	return lo.Map(msgs, func(m *ent.OutboundMessage, _ int) string { return lo.FromPtr(m.Subject) })
}

// A Split 50/50 with an empty path sends nothing to the holdout: Alice draws the variant and is sent
// its email, Bob draws the holdout and is sent nothing; both go on to the Step after the Split, and
// the Split's record keeps the path each took.
func TestASplitSendsNothingToItsHoldout(t *testing.T) {
	env := testhelper.Setup(t)
	auto := int64(fixtures.AutomationJbSplitHoldoutID)
	after := definitionOf(t, env, auto).Steps[1]
	alice := standingOn(t, env, auto, fixtures.ContactAliceID)
	bob := standingOn(t, env, auto, fixtures.ContactBobID)

	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(acceptingSender())))

	aliceSplit := recordOf(t, env, alice, pinnedSplitID)
	bobSplit := recordOf(t, env, bob, pinnedSplitID)
	assert.Equal(t, automationstep.OutcomePath, lo.FromPtr(bobSplit.Outcome))
	assert.Equal(t, variantPathID, tookPath(aliceSplit))
	assert.Equal(t, holdoutPathID, tookPath(bobSplit))
	assert.Nil(t, bobSplit.PathOutcomes, "a Split tests no Condition")
	aliceSent := sentBy(t, env, alice)
	assert.Equal(t, []string{"Try this"}, aliceSent)
	bobSent := sentBy(t, env, bob)
	assert.Empty(t, bobSent, "the holdout is sent nothing")
	aliceAfter := recordOf(t, env, alice, after.ID)
	assert.NotNil(t, aliceAfter.LeftAt)
	bobAfter := recordOf(t, env, bob, after.ID)
	assert.NotNil(t, bobAfter.LeftAt, "the holdout goes on to the Step after the Split")
	bobRun := env.Unscoped.AutomationRun.GetX(t.Context(), bob)
	assert.Equal(t, runstate.ProgressStateCompleted, bobRun.ProgressState)
}

// The path is a draw of the Contact, the Split and the Enrollment's ordinal, with no random state:
// the same Enrollment lands on the same path wherever the Split runs for it (here, a second
// Automation holding the same Split), and a new Enrollment of the Contact draws again. Alice's first
// Enrollment takes the variant in both Automations; her second takes the holdout.
func TestASplitDrawsOncePerEnrollmentAndAgainForANewOne(t *testing.T) {
	env := testhelper.Setup(t)
	auto, twin := int64(fixtures.AutomationJbSplitFiftyFiftyID), int64(fixtures.AutomationJbSplitTwinID)
	// Its Steps hold no wait: they run on the wall clock, so the first Enrollment ends before the
	// second begins.
	stepper := stepperAt(env, newMod(env, resolvingTo(acceptingSender())), time.Now)
	// test writes: Alice's two entries are the operation under test: each Enrollment draws on its own ordinal, and the second draws again.
	enterSplitAt(t, env, fixtures.ContactAliceID, time.Now().Add(-2*time.Hour), auto, twin)
	env.RunQueuedSteps(t, stepper)

	// test writes: Alice's second entry, a new Enrollment of ordinal 2, is the operation under test (see the first above).
	enterSplitAt(t, env, fixtures.ContactAliceID, time.Now(), auto, twin)
	env.RunQueuedSteps(t, stepper)

	runs := byOrdinalOf(t, env, auto, fixtures.ContactAliceID)
	twinRuns := byOrdinalOf(t, env, twin, fixtures.ContactAliceID)
	ordinalsOf := func(rs []*ent.AutomationRun) []int {
		return lo.Map(rs, func(r *ent.AutomationRun, _ int) int { return r.Ordinal })
	}
	require.Equal(t, []int{1, 2}, ordinalsOf(runs))
	require.Equal(t, []int{1, 2}, ordinalsOf(twinRuns))
	first := tookPath(recordOf(t, env, runs[0].ID, pinnedSplitID))
	twinFirst := tookPath(recordOf(t, env, twinRuns[0].ID, pinnedSplitID))
	second := tookPath(recordOf(t, env, runs[1].ID, pinnedSplitID))
	assert.Equal(t, variantPathID, first)
	assert.Equal(t, first, twinFirst, "the same Enrollment's draw lands on the same path")
	assert.Equal(t, holdoutPathID, second, "a new Enrollment draws again")
	firstSent := sentBy(t, env, runs[0].ID)
	assert.Equal(t, []string{"Try this"}, firstSent)
	secondSent := sentBy(t, env, runs[1].ID)
	assert.Empty(t, secondSent)
}

// A date-triggered Split case (ADR 0126): an Instance whose clock the test moves, Gwen of JeDated
// (born on 14 March 1990, with no zone: UTC like her Workspace), and the Step execution that runs her
// Steps on that clock. Her id is what the draws below are computed for.
type datedSplit struct {
	t       *testing.T
	env     *testhelper.TestEnv
	clock   *testhelper.Clock
	stepper *automations.StepExecution
}

func newDatedSplit(t *testing.T, at time.Time) *datedSplit {
	t.Helper()
	clock := testhelper.NewClock(at)
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	stepper := stepperAt(env, newMod(env, resolvingTo(acceptingSender())), clock.Now)
	return &datedSplit{t: t, env: env, clock: clock, stepper: stepper}
}

// publish makes an Automation of JeDated on the date with the root path's Steps and publishes it at the
// clock's now.
func (c *datedSplit) publish(d datetrigger.Date, steps ...automationstep.Step) int64 {
	c.t.Helper()
	ctx := c.t.Context()
	dated := scoped.New(c.env.DB, fixtures.JeDatedID)
	m := testhelper.Module[*automations.Module](c.env)
	root := automationstep.Root(steps...)
	// test writes: the moment a date-triggered Automation is published decides which occurrences it enrolls for (ADR 0126), and the one test
	// that calls this publishes a twin after the first Enrollments: the publication is the operation under test.
	created, err := m.Create(ctx, dated, automations.CreateInput{Name: "Birthday split", PublicName: new("Birthday messages"), Trigger: automations.DateTrigger{Date: d}, Steps: &root})
	require.NoError(c.t, err)
	// test writes: publishing a date-triggered Automation at the clock's now is the operation under test: its moment decides which occurrences it enrolls for (ADR 0126)
	_, err = m.Publish(ctx, dated, created.ID, testhelper.AutomationRevisionIn(ctx, c.t, dated, created.ID))
	require.NoError(c.t, err)
	return created.ID
}

// tickAt moves the clock to the moment, works the date scheduler's tick and the decisions it queues,
// then every Step they queued.
func (c *datedSplit) tickAt(now time.Time) {
	c.t.Helper()
	c.clock.Set(now)
	c.env.EnqueueJob(c.t, jobs.DateTickArgs{})
	c.env.PerformEnqueuedJobs(c.t, jobs.DateTickArgs{}, jobs.DecideOccurrencesArgs{})
	c.env.RunQueuedSteps(c.t, c.stepper)
}

// pathsOf is the path Gwen's Enrollments in the Automation took at the Split, the first first.
func (c *datedSplit) pathsOf(automationID int64, splitID automationstep.ID) []automationstep.ID {
	c.t.Helper()
	runs := byOrdinalOf(c.t, c.env, automationID, fixtures.ContactJeDatedGwenID)
	return lo.Map(runs, func(r *ent.AutomationRun, _ int) automationstep.ID {
		return tookPath(recordOf(c.t, c.env, r.ID, splitID))
	})
}

// yearlyBirthday is a yearly date Trigger on the birthday, at 10:00.
func yearlyBirthday() datetrigger.Date {
	return datetrigger.Date{Field: datetrigger.Field{Kind: datetrigger.Birthday}, Recurrence: localcalendar.Yearly, LocalTime: "10:00"}
}

// A Split in a yearly date-triggered Automation draws on the anniversary year in place of the
// ordinal (ADR 0126): at the pinned Split Gwen draws 64 for 2030, the holdout, and 31 for 2031, the
// variant, where her first and second Enrollments' ordinals would draw 7 and 32 (shasum, apart from
// the code). A twin Automation published after her 2030 birthday enrolls her first in 2031, at
// ordinal 1, and its draw for the same year lands on the same path.
func TestASplitInADateTriggeredAutomationDrawsAgainEachYear(t *testing.T) {
	c := newDatedSplit(t, time.Date(2030, time.March, 1, 12, 0, 0, 0, time.UTC))
	auto := int64(fixtures.AutomationJeDatedYearlySplitID) // live since 1 March 2030
	c.tickAt(time.Date(2030, time.March, 14, 10, 1, 0, 0, time.UTC))
	c.clock.Set(time.Date(2030, time.June, 1, 12, 0, 0, 0, time.UTC))
	twin := c.publish(yearlyBirthday(), fiftyFifty())

	c.tickAt(time.Date(2031, time.March, 14, 10, 1, 0, 0, time.UTC))

	paths := c.pathsOf(auto, pinnedSplitID)
	twinPaths := c.pathsOf(twin, pinnedSplitID)
	assert.Equal(t, []automationstep.ID{holdoutPathID, variantPathID}, paths, "2030 holds her out, 2031 draws her again")
	assert.Equal(t, []automationstep.ID{variantPathID}, twinPaths, "the same Contact and year draw the same path")
}

// A Split in a once date-triggered Automation draws on the Enrollment's ordinal (ADR 0126): Gwen's
// one Enrollment, on her `trial_ends_at` (AutomationJeDatedOnceSplit, whose Split's id is the one
// at which her draw for the ordinal 1 is 6, the variant, and for the once mark 0 would be 79,
// the holdout (shasum)), takes the ordinal 1 and draws the variant.
func TestASplitInAOnceDateTriggeredAutomationDrawsOnTheOrdinal(t *testing.T) {
	c := newDatedSplit(t, time.Date(2030, time.March, 1, 12, 0, 0, 0, time.UTC))
	split := definitionOf(t, c.env, fixtures.AutomationJeDatedOnceSplitID).Steps[0]

	c.tickAt(time.Date(2030, time.March, 14, 10, 1, 0, 0, time.UTC))

	paths := c.pathsOf(fixtures.AutomationJeDatedOnceSplitID, split.ID)
	assert.Equal(t, []automationstep.ID{variantPathID}, paths)
}
