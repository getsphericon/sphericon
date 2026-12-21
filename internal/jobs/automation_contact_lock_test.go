package jobs_test

import (
	"sync"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/tag"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

// queuedOnTheContact runs the writers queued behind a transaction of the test's own that holds the
// Contact's row (TestEnv.QueueBehind), then releases the row. It returns each testhelper.Writer's error by
// its name.
func queuedOnTheContact(t *testing.T, e *realEnv, contactID int64, writers ...testhelper.Writer) map[string]error {
	t.Helper()
	ctx := t.Context()
	tx, err := e.client.Tx(ctx)
	require.NoError(t, err)
	release := sync.OnceFunc(func() { _ = tx.Rollback() })
	t.Cleanup(release) // a failed assertion must not leave the Contact locked
	_, err = contactlock.New().Lock(ctx, e.scoped.InTx(tx.Client(), nil), contactID)
	require.NoError(t, err)
	return e.env.QueueBehind(t, release, writers...)
}

// enrolledForTheExit returns Alice's fixture Enrollment in the Automation whose tag step an exit Event ends,
// and the writer of that exit Event.
func enrolledForTheExit(t *testing.T, e *realEnv) (int64, testhelper.Writer) {
	t.Helper()
	ctx := t.Context()
	runID := int64(fixtures.AutomationRunFenceTagWithExitAliceID)
	left := testhelper.PublishedAutomationOccurrence(ctx, t, e.env, fixtures.AcmeID, automations.OnEventInput{
		ContactID: fixtures.ContactAliceID,
		Event:     automations.Event{Action: "job_tag_exit_left", OccurredAt: time.Now()},
	})
	return runID, testhelper.Writer{Name: "exit", Run: func() error {
		// test writes: the exit Event is one of the two writers the deadlock test races against the tag step: both lock the Contact before the Enrollment
		return e.enrollments().OnEvent(ctx, e.scoped, left)
	}}
}

// A tag step and an exit Event of the same Contact both take the Contact's lock before they touch
// the Enrollment, so neither waits for the other in a cycle: both commit and the Enrollment exits.
// The Tag is applied when the step moved the Enrollment before the exit ended it, and never after
// the exit (#811).
func TestATagStepAndAnExitOfOneContactNeverDeadlock(t *testing.T) {
	for _, tc := range []struct {
		name       string
		queue      func(step, exit testhelper.Writer) []testhelper.Writer
		wantStep   int
		wantTagged bool
	}{
		{
			name:     "the exit queues first and wins",
			queue:    func(step, exit testhelper.Writer) []testhelper.Writer { return []testhelper.Writer{exit, step} },
			wantStep: 0, wantTagged: false,
		},
		{
			name:     "the step queues first and tags",
			queue:    func(step, exit testhelper.Writer) []testhelper.Writer { return []testhelper.Writer{step, exit} },
			wantStep: 1, wantTagged: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newRealEnv(t)
			ctx := t.Context()
			runID, exit := enrolledForTheExit(t, e)
			stepper := e.stepper(t, acceptingSender())
			first := e.env.StepIDAt(t, runID, 0)
			// test writes: the tag step is one of the two writers raced against the exit Event: the test asserts neither waits on the other in a cycle and the Tag lands only if the step moved first
			step := testhelper.Writer{Name: "step", Run: func() error { return stepper.Step(ctx, e.scoped, runID, first) }}

			errs := queuedOnTheContact(t, e, fixtures.ContactAliceID, tc.queue(step, exit)...)
			require.Equal(t, map[string]error{"step": nil, "exit": nil}, errs, "neither side is aborted")

			run, err := e.env.Unscoped.AutomationRun.Get(ctx, runID)
			require.NoError(t, err)
			tagged, err := e.env.Unscoped.Contact.Query().
				Where(contact.ID(fixtures.ContactAliceID)).
				QueryTags().Where(tag.Name("tag-race")).
				Exist(ctx)
			require.NoError(t, err)

			assert.Equal(t, runstate.ProgressStateExited, run.ProgressState)
			wantStep := e.env.StepIDAt(t, runID, tc.wantStep)
			assert.Equal(t, wantStep, lo.FromPtr(run.CurrentStepID))
			assert.Equal(t, tc.wantTagged, tagged)
		})
	}
}

// An Erasure deletes the Contact's Enrollments and then the Contact. It locks the Contact first, as
// an exit Event does, so the two never wait for each other in a cycle: whichever queued first runs
// whole, an exit after the Erasure finds no Contact left, and the Contact and its Enrollment are
// gone at the end (#811).
func TestAnErasureAndAnExitOfOneContactNeverDeadlock(t *testing.T) {
	for _, tc := range []struct {
		name  string
		queue func(erase, exit testhelper.Writer) []testhelper.Writer
	}{
		{name: "the exit queues first", queue: func(erase, exit testhelper.Writer) []testhelper.Writer { return []testhelper.Writer{exit, erase} }},
		{name: "the erasure queues first", queue: func(erase, exit testhelper.Writer) []testhelper.Writer { return []testhelper.Writer{erase, exit} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := newRealEnv(t)
			ctx := t.Context()
			runID, exit := enrolledForTheExit(t, e)
			erasing := testhelper.Module[*contacterasure.UseCase](e.env)
			erase := testhelper.Writer{Name: "erase", Run: func() error {
				// test writes: the Erasure is one of the two writers raced against the exit Event: the test asserts they never deadlock and the Contact and its Enrollment end up gone
				return erasing.Erase(ctx, e.scoped, contacterasure.Identifier{ContactID: fixtures.ContactAliceID}, contacterasure.Requester{Kind: contactevents.RequestedByAPIToken})
			}}

			errs := queuedOnTheContact(t, e, fixtures.ContactAliceID, tc.queue(erase, exit)...)
			require.Equal(t, map[string]error{"erase": nil, "exit": nil}, errs, "neither side is aborted")

			contactLeft, err := e.env.Unscoped.Contact.Query().Where(contact.ID(fixtures.ContactAliceID)).Exist(ctx)
			require.NoError(t, err)
			runLeft, err := e.env.Unscoped.AutomationRun.Query().Where(automationrun.ID(runID)).Exist(ctx)
			require.NoError(t, err)

			assert.False(t, contactLeft, "the Contact is erased")
			assert.False(t, runLeft, "its Enrollment is erased with it")
		})
	}
}
