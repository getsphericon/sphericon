package automations_test

import (
	"context"
	"sync"
	"testing"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/connectionlimiter"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/suppressionfact"
)

// slotWaiting is Acme on real connections with its Connection of one Channel limited to one message a
// second, so that the second of two Automation sends waits for its slot.
type slotWaiting struct {
	env          *testhelper.TestEnv
	s            *scoped.Scoped
	connectionID int64
	// during is what happens while the send waits for its slot.
	during func(context.Context) error
}

func newSlotWaiting(t *testing.T, ch channels.Channel) *slotWaiting {
	t.Helper()
	w := &slotWaiting{}
	// The clock stands, so the slot does not come free by itself while a slow machine runs the first send.
	clock := testhelper.NewClock(time.Now())
	w.env = testhelper.Setup(t, testhelper.Committed(), testhelper.WithClock(clock.Now), testhelper.WithSlotWait(func(ctx context.Context, _ time.Duration) error {
		return w.during(ctx)
	}))
	w.s = scoped.New(w.env.DB, fixtures.AcmeID)
	// The SMS Steps name their Integration; the email ones go through the default.
	named := map[channels.Channel]*int64{channels.SMS: new(int64(fixtures.IntegrationAcmeSmsID))}
	integ, err := integrations.NewRoutes().ForSend(t.Context(), w.s, ch, named[ch])
	require.NoError(t, err)
	require.NotNil(t, integ.ConnectionID)
	conn, err := w.s.Connection().Get(t.Context(), *integ.ConnectionID)
	require.NoError(t, err)
	w.connectionID = conn.ID
	// test writes: the limit is the start of the caller's scenario
	_, err = testhelper.Module[*integrations.Module](w.env).UpdateConnection(t.Context(), w.s, conn.ID,
		connections.UpdateInput{Name: conn.Name, MaxPerSecond: patch.FromPtr(new(1))})
	require.NoError(t, err)
	return w
}

// step runs the first Step of the Enrollment runID.
func (w *slotWaiting) step(t *testing.T, runID int64) error {
	t.Helper()
	// test writes: the send Step is the operation under test: each caller asserts what it sent
	return testhelper.Module[*automations.StepExecution](w.env).Step(t.Context(), w.s, runID, w.env.StepIDAt(t, runID, 0))
}

// left is the delivery states of the Outbound messages of the Enrollment runID.
func (w *slotWaiting) left(t *testing.T, runID int64) []deliverystate.State {
	t.Helper()
	messages, err := w.env.Unscoped.OutboundMessage.Query().Where(outboundmessage.AutomationRunID(runID)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(messages, func(m *ent.OutboundMessage, _ int) deliverystate.State { return m.DeliveryState })
}

// held is what a send holds while it waits for its slot.
type held struct {
	transactions int
	runRow       error
}

// holds reads what stands open now: the transactions that run nothing, and whether an exit of the
// Enrollment runID would have to wait for its row.
func (w *slotWaiting) holds(ctx context.Context, runID int64) (held, error) {
	open, err := testhelper.OpenTransactions(ctx, w.env.SQLDB)
	if err != nil {
		return held{}, err
	}
	tx, err := w.env.DB.Tx(ctx)
	if err != nil {
		return held{}, err
	}
	defer func() { _ = tx.Rollback() }()
	_, lockErr := testhelper.UnscopedOf(tx.Client()).AutomationRun.Query().Where(automationrun.ID(runID)).
		ForUpdate(entsql.WithLockAction(entsql.NoWait)).IDs(ctx)
	return held{transactions: open, runRow: lockErr}, nil
}

func mailedTo(env *testhelper.TestEnv) []string {
	return lo.Map(env.CustomerMail.Messages(), func(m messaging.EmailMessage, _ int) string { return m.To })
}

func textedTo(env *testhelper.TestEnv) []string {
	return lo.Map(env.SMS.Texts(), func(text testhelper.Text, _ int) string { return text.To })
}

// An Automation send waits for its slot with no transaction open and its Enrollment's row free, on
// either Channel (ADR 0409).
func TestAnAutomationSendWaitsForItsSlotHoldingNothing(t *testing.T) {
	cases := []struct {
		channel       channels.Channel
		first, second int64
		reached       func(*testhelper.TestEnv) []string
		want          []string
	}{
		{channel: channels.Email, first: fixtures.AutomationRunJobsPendingID, second: fixtures.AutomationRunFenceWelcomeAliceID,
			reached: mailedTo, want: []string{"carol@example.com", fixtures.ContactAliceEmail}},
		{channel: channels.SMS, first: fixtures.AutomationRunJobsSMSHelloConfirmedID, second: fixtures.AutomationRunJobsSMSHelloAgainConfirmedID,
			reached: textedTo, want: []string{"+13125557504", "+13125557504"}},
	}
	for _, c := range cases {
		t.Run(string(c.channel), func(t *testing.T) {
			w := newSlotWaiting(t, c.channel)
			var seen []held
			w.during = func(ctx context.Context) error {
				h, err := w.holds(ctx, c.second)
				seen = append(seen, h)
				return err
			}
			first := w.step(t, c.first)
			require.NoError(t, first)

			second := w.step(t, c.second)
			require.NoError(t, second)

			assert.Equal(t, []held{{}}, seen)
			reached := c.reached(w.env)
			assert.ElementsMatch(t, c.want, reached)
		})
	}
}

// An exit that lands while a send waits for its slot does not wait for it, and nothing is sent: no
// message is left and the slot is given back.
func TestAnExitDuringTheWaitStopsTheSend(t *testing.T) {
	w := newSlotWaiting(t, channels.SMS)
	runID := int64(fixtures.AutomationRunJobsSMSHelloAgainConfirmedID)
	run := w.env.Unscoped.AutomationRun.GetX(t.Context(), runID)
	w.during = func(ctx context.Context) error {
		ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		// test writes: the exit arriving during the wait is the operation under test
		_, err := w.env.ExitEnrollment(ctx, w.s, run.AutomationID, run.ContactID)
		return err
	}
	first := w.step(t, fixtures.AutomationRunJobsSMSHelloConfirmedID)
	require.NoError(t, first)

	second := w.step(t, runID)
	require.NoError(t, second)

	texted := textedTo(w.env)
	assert.Equal(t, []string{"+13125557504"}, texted)
	left := w.left(t, runID)
	assert.Empty(t, left)
	limiter, err := w.s.ConnectionLimiter().Query().Where(connectionlimiter.ConnectionID(w.connectionID)).Only(t.Context())
	require.NoError(t, err)
	assert.GreaterOrEqual(t, *limiter.SecondTokens, 0.0, "the slot is free again")
	ended := w.env.Unscoped.AutomationRun.GetX(t.Context(), runID).ProgressState
	assert.Equal(t, runstate.ProgressStateExited, ended)
}

// A message an earlier attempt left pending is not deleted by an exit during the retry's wait: it is
// recorded Failed, as one an exit overtook before the wait is.
func TestAnExitDuringTheWaitOfARetryFailsItsMessage(t *testing.T) {
	w := newSlotWaiting(t, channels.Email)
	runID := int64(fixtures.AutomationRunJobsEmailsThenTagRetryingID)
	run := w.env.Unscoped.AutomationRun.GetX(t.Context(), runID)
	w.during = func(ctx context.Context) error {
		// test writes: the exit arriving during the wait is the operation under test
		_, err := w.env.ExitEnrollment(ctx, w.s, run.AutomationID, run.ContactID)
		return err
	}
	first := w.step(t, fixtures.AutomationRunJobsPendingID)
	require.NoError(t, first)

	second := w.step(t, runID)
	require.NoError(t, second)

	left := w.left(t, runID)
	assert.Equal(t, []deliverystate.State{deliverystate.Failed}, left)
}

// A Suppression recorded while a send waits for its slot skips the message once the Enrollment's row
// is held again, and the Enrollment goes on (ADR 0409).
func TestASuppressionDuringTheWaitSkipsTheSendAndTheEnrollmentGoesOn(t *testing.T) {
	cases := []struct {
		channel       channels.Channel
		first, second int64
		dest          string
		reached       func(*testhelper.TestEnv) []string
		want          []string
	}{
		{channel: channels.Email, first: fixtures.AutomationRunJobsPendingID, second: fixtures.AutomationRunFenceWelcomeAliceID,
			dest: fixtures.ContactAliceEmail, reached: mailedTo, want: []string{"carol@example.com"}},
		{channel: channels.SMS, first: fixtures.AutomationRunJobsSMSHelloConfirmedID, second: fixtures.AutomationRunJobsSMSHelloAgainConfirmedID,
			dest: "+13125557504", reached: textedTo, want: []string{"+13125557504"}},
	}
	for _, c := range cases {
		t.Run(string(c.channel), func(t *testing.T) {
			w := newSlotWaiting(t, c.channel)
			w.during = func(ctx context.Context) error {
				// test writes: the Suppression arriving during the wait is the operation under test
				return testhelper.Module[*suppressions.Module](w.env).Add(ctx, w.s, suppressions.Entry{Channel: c.channel, Destination: c.dest, Reason: suppressionfact.Manual})
			}
			first := w.step(t, c.first)
			require.NoError(t, first)
			before := w.env.Unscoped.AutomationRun.GetX(t.Context(), c.second)

			second := w.step(t, c.second)
			require.NoError(t, second)

			reached := c.reached(w.env)
			assert.Equal(t, c.want, reached)
			left := w.left(t, c.second)
			assert.Equal(t, []deliverystate.State{deliverystate.Skipped}, left)
			after := w.env.Unscoped.AutomationRun.GetX(t.Context(), c.second)
			assert.NotEqual(t, []any{before.CurrentStepID, before.ProgressState}, []any{after.CurrentStepID, after.ProgressState}, "the Enrollment moved past the Step")
			assert.NotEqual(t, runstate.ProgressStateExited, after.ProgressState)
		})
	}
}

// A send that waits for its slot takes no worker of a Step that sends nothing: with one worker in each
// queue the tag Step of another Enrollment runs beside the wait. An exit of the waiting Enrollment goes
// through at once, and nothing is sent.
func TestAStepThatSendsNothingRunsBesideASendThatWaits(t *testing.T) {
	w := newSlotWaiting(t, channels.Email)
	waiting := w.env.Unscoped.AutomationRun.GetX(t.Context(), fixtures.AutomationRunFenceWelcomeAliceID)
	tagging := w.env.Unscoped.AutomationRun.GetX(t.Context(), fixtures.AutomationRunJobsSystemTagAliceID)
	waits, released := make(chan struct{}), make(chan struct{})
	release := sync.OnceFunc(func() { close(released) })
	w.during = func(ctx context.Context) error {
		close(waits)
		<-released
		return ctx.Err()
	}
	first := w.step(t, fixtures.AutomationRunJobsPendingID)
	require.NoError(t, first)
	w.env.EnqueueJob(t, automations.RunStepArgs{WorkspaceID: waiting.WorkspaceID, RunID: waiting.ID, StepID: *waiting.CurrentStepID, Sends: true})
	w.env.StartWorkers(t, map[string]river.QueueConfig{automations.QueueSends: {MaxWorkers: 1}, river.QueueDefault: {MaxWorkers: 1}})
	t.Cleanup(release) // before the workers stop, which wait for the send
	testhelper.Receive(t, waits, "the send never waited for its slot")

	w.env.EnqueueJob(t, automations.RunStepArgs{WorkspaceID: tagging.WorkspaceID, RunID: tagging.ID, StepID: *tagging.CurrentStepID})
	require.Eventually(t, func() bool {
		run := w.env.Unscoped.AutomationRun.GetX(t.Context(), tagging.ID)
		return run.ProgressState == runstate.ProgressStateCompleted
	}, 20*time.Second, 20*time.Millisecond, "the tag Step runs while the send waits")
	// test writes: the exit arriving during the wait is the operation under test
	exited, err := w.env.ExitEnrollment(t.Context(), w.s, waiting.AutomationID, waiting.ContactID)
	require.NoError(t, err)
	release()

	assert.True(t, exited)
	require.Eventually(t, func() bool {
		rows := w.env.JobRowsOf(t, automations.RunStepArgs{}.Kind())
		return lo.EveryBy(rows, func(j *rivertype.JobRow) bool { return j.State == rivertype.JobStateCompleted })
	}, 20*time.Second, 20*time.Millisecond, "the send's job ends")
	mailed := mailedTo(w.env)
	assert.Equal(t, []string{"carol@example.com"}, mailed)
	left := w.left(t, waiting.ID)
	assert.Empty(t, left)
}
