package automations_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationsteprecord"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegramtest"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

// The kept Event (ADR 0136): a Wait for event that takes `arrived` on an Event keeps a copy of it,
// which the Steps after it bind as `awaited.<name>`, beside `event`, the triggering Event.

// awaitedAction is what the Automations of these tests await.
const awaitedAction = "order.created"

// awaitedFlow is a live Automation of the fixtures, on an env whose clock the test moves, whose first
// Step waits an hour for an order under the name `purchase`, both its paths empty, followed by the
// Steps its definition holds; trigger is the action it starts on. Its fixture Enrollment (runID, of
// contact) stands on the wait, the clock at the moment it reached it.
type awaitedFlow struct {
	env          *testhelper.TestEnv
	clock        *testhelper.Clock
	automationID int64
	trigger      string
	wait         automationstep.ID
	runID        int64
	contact      *ent.Contact
}

// awaitedEnv is an env whose clock the test moves.
func awaitedEnv(t *testing.T) (*testhelper.TestEnv, *testhelper.Clock) {
	t.Helper()
	clock := testhelper.NewClock(time.Now().UTC().Truncate(time.Second))
	return testhelper.Setup(t, testhelper.WithClock(clock.Now)), clock
}

// awaitFlow stands the fixture Enrollment runID, which stands on the Wait for event of its Automation,
// on an env of its own.
func awaitFlow(t *testing.T, runID int64) awaitedFlow {
	t.Helper()
	env, clock := awaitedEnv(t)
	return awaitFlowOn(t, env, clock, runID)
}

// awaitFlowOn stands the fixture Enrollment runID on env, whose clock is clock, which it moves to the
// moment the Enrollment reached the Step it stands on; the job of a wait is queued for its deadline,
// that of any other Step for now. An Enrollment of the Arrived... fixtures has had its Wait for event
// arrive on an order, and stands on the Step after it.
func awaitFlowOn(t *testing.T, env *testhelper.TestEnv, clock *testhelper.Clock, runID int64) awaitedFlow {
	t.Helper()
	run, record := standingOn(t, env, clock, runID)
	version := liveVersionOf(t, env, run.AutomationID)
	contact, err := env.Unscoped.Contact.Get(t.Context(), run.ContactID)
	require.NoError(t, err)
	if record.DueAt == nil {
		queueStepOf(t, env, run, record)
	} else {
		queueTimeout(t, env, run, record)
	}
	return awaitedFlow{
		env: env, clock: clock, automationID: run.AutomationID, trigger: version.TriggerAction, wait: version.Steps.Steps[0].ID,
		runID: runID, contact: contact,
	}
}

// order records the Contact's order of product, occurred now.
func (f awaitedFlow) order(t *testing.T, c *ent.Contact, product string) {
	t.Helper()
	// test writes: the order's arrival is the operation under test of its one caller: it completes an Enrollment whose Wait for event is its last Step, keeping no copy
	handStored(t, f.env, c.ID, awaitedAction, collected(c.ID, awaitedAction, f.clock.Now(), map[string]any{"product": product}))
}

// run drives the queued Steps on the env's clock until none is left, unfenced: the env's one
// connection holds the test's transaction.
func (f awaitedFlow) run(t *testing.T) {
	t.Helper()
	f.env.RunQueuedSteps(t, automations.NewStepExecution(f.env.Bus, testhelper.Module[*outboundmessages.Module](f.env), automations.NewStepEffects(testhelper.Module[*contacts.Module](f.env), testhelper.Module[*notifies.Module](f.env), nil), noFence, f.clock.Now))
}

// An email after the Wait for event prints the product of the order it arrived on. After
// `timed_out` it prints nothing for it, and `event` still prints the triggering Event.
func TestAnEmailAfterTheWaitPrintsTheAwaitedEvent(t *testing.T) {
	for name, c := range map[string]struct {
		runID  int64
		wait   time.Duration
		prints string
	}{
		"arrived":   {fixtures.AutomationRunArrivedThanksID, 0, "Thanks for [Lamp] of [order.created], since awaited_thanks_started on pro"},
		"timed out": {fixtures.AutomationRunAwaitedThanksID, waitTimeout, "Thanks for [] of [], since awaited_thanks_started on pro"},
	} {
		t.Run(name, func(t *testing.T) {
			f := awaitFlow(t, c.runID)
			contact := f.contact

			f.clock.Advance(c.wait)
			f.run(t)

			sent := f.env.CustomerMail.To(lo.FromPtr(contact.Email).String())
			subjects := lo.Map(sent, func(m messaging.EmailMessage, _ int) string { return m.Subject })
			require.Equal(t, []string{"Thanks"}, subjects)
			assert.Contains(t, sent[0].Text, c.prints)
		})
	}
}

// A text and a Telegram message after the Wait for event print the awaited order's product, as an
// email does, and `event` still prints the triggering Event.
func TestATextAndATelegramMessageAfterTheWaitPrintTheAwaitedEvent(t *testing.T) {
	t.Run("sms", func(t *testing.T) {
		env, clock := awaitedEnv(t)
		f := awaitFlowOn(t, env, clock, fixtures.AutomationRunAwaitedTextID)

		f.run(t)

		sent := env.SMS.Texts()
		bodies := lo.Map(sent, func(m testhelper.Text, _ int) string { return m.Body })
		assert.Equal(t, []string{"Thanks for Lamp, since awaited_text_started"}, bodies)
	})
	t.Run("telegram", func(t *testing.T) {
		env, clock := awaitedEnv(t)
		env.OrScenariosTelegram(t) // the fake Telegram of the bot Liam is bound to (BindingOrScenariosLiam)
		f := awaitFlowOn(t, env, clock, fixtures.AutomationRunAwaitedTelegramID)

		f.run(t)

		sends := env.Telegram.RequestsOf(telegramtest.SendMessage)
		texts := lo.Map(sends, func(r telegramtest.Request, _ int) string { return r.String("text") })
		assert.Equal(t, []string{"Thanks for Lamp, since awaited_telegram_started"}, texts)
	})
}

// capturedCall is a hook that answers 200 and keeps the body of the call it got.
type capturedCall struct{ body *string }

func (c capturedCall) Do(req *http.Request) (*http.Response, error) {
	b, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	*c.body = string(b)
	return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(""))}, nil
}

// An HTTP step after the Wait for event sends the awaited order's product in its body. After
// `timed_out` the property is empty, and `event` is still the triggering Event.
func TestAnHTTPStepAfterTheWaitSendsTheAwaitedEvent(t *testing.T) {
	for name, c := range map[string]struct {
		runID int64
		wait  time.Duration
		sends string
	}{
		"arrived":   {fixtures.AutomationRunArrivedHookID, 0, `{"product": "Lamp \"XL\"", "trigger": "awaited_hook_started"}`},
		"timed out": {fixtures.AutomationRunAwaitedHookID, waitTimeout, `{"product": "", "trigger": "awaited_hook_started"}`},
	} {
		t.Run(name, func(t *testing.T) {
			f := awaitFlow(t, c.runID)
			runID := f.runID
			f.clock.Advance(c.wait)
			f.run(t)
			var body string
			stepper := httpExecution(f.env, f.env.Cipher, f.clock.Now, capturedCall{body: &body})

			outcome := stepper.ExecuteHTTP(t.Context(), scoped.New(f.env.DB, fixtures.OrScenariosID), automations.ExecuteHTTPInput{
				RunID: runID, StepID: f.env.CurrentStepID(t, runID), Attempt: jobrun.Attempt{Number: 1, Limit: 3, CreatedAt: f.clock.Now()},
			})

			require.NoError(t, outcome.Err)
			assert.JSONEq(t, c.sends, body)
		})
	}
}

// orderLongNumber records an order whose product is a number a float64 has no room for, and runs the
// Steps that follow.
func (f awaitedFlow) orderLongNumber(t *testing.T) {
	t.Helper()
	// test writes: the order's arrival is the operation under test: its number is copied from it and bound by the Step after the wait
	handStored(t, f.env, f.contact.ID, awaitedAction, collected(f.contact.ID, awaitedAction, f.clock.Now(), map[string]any{"product": longNumber}))
	f.run(t)
}

const longNumber = json.Number("1234567890.123456789")

// An email after the Wait for event prints a number of the order with the digits it was sent with, in
// its text and in its markup.
func TestAnEmailAfterTheWaitPrintsTheDigitsOfAnAwaitedNumber(t *testing.T) {
	f := awaitFlow(t, fixtures.AutomationRunAwaitedThanksID)

	f.orderLongNumber(t)

	sent := f.env.CustomerMail.To(lo.FromPtr(f.contact.Email).String())
	require.NotEmpty(t, sent)
	assert.Contains(t, sent[0].Text, "Thanks for [1234567890.123456789]")
	assert.Contains(t, sent[0].HTML, "Thanks for [1234567890.123456789]")
}

// An HTTP step after the Wait for event sends a number of the order with the digits it was sent with.
func TestAnHTTPStepAfterTheWaitSendsTheDigitsOfAnAwaitedNumber(t *testing.T) {
	f := awaitFlow(t, fixtures.AutomationRunAwaitedHookID)
	f.orderLongNumber(t)
	var body string
	stepper := httpExecution(f.env, f.env.Cipher, f.clock.Now, capturedCall{body: &body})

	outcome := stepper.ExecuteHTTP(t.Context(), scoped.New(f.env.DB, fixtures.OrScenariosID), automations.ExecuteHTTPInput{
		RunID: f.runID, StepID: f.env.CurrentStepID(t, f.runID), Attempt: jobrun.Attempt{Number: 1, Limit: 3, CreatedAt: f.clock.Now()},
	})

	require.NoError(t, outcome.Err)
	assert.JSONEq(t, `{"product": "1234567890.123456789", "trigger": "awaited_hook_started"}`, body)
}

// The timeout's job, finding orders that occurred within the window but were recorded late, takes
// `arrived` on the first to occur and keeps it, whichever was recorded first.
func TestTheTimeoutKeepsTheFirstEventToOccur(t *testing.T) {
	f := awaitFlow(t, fixtures.AutomationRunAwaitedThanksID)
	contact := f.contact
	deadline := f.clock.Now().Add(waitTimeout)

	f.clock.Set(deadline.Add(5 * time.Minute))
	// Recorded, their trigger jobs not yet run: the later one first.
	for _, order := range []struct {
		product string
		at      time.Time
	}{{"Second", deadline.Add(-time.Minute)}, {"First", deadline.Add(-30 * time.Minute)}} {
		// test writes: the late-recorded orders are the Events the timeout's job finds, the operation under test
		require.NoError(t, f.env.Bus.Publish(t.Context(), collected(contact.ID, awaitedAction, order.at, map[string]any{"product": order.product})))
	}
	f.run(t)

	sent := f.env.CustomerMail.To(lo.FromPtr(contact.Email).String())
	subjects := lo.Map(sent, func(m messaging.EmailMessage, _ int) string { return m.Subject })
	require.Equal(t, []string{"Thanks"}, subjects)
	assert.Contains(t, sent[0].Text, "Thanks for [First] of [order.created]")
}

// keptOf is the copy the Enrollment's record of the Wait for event keeps, its action nil when it
// keeps none, and the path the record says it took.
func (f awaitedFlow) keptOf(t *testing.T, runID int64) (action *string, path automationstep.ID) {
	t.Helper()
	wait, err := f.env.Unscoped.AutomationStepRecord.Query().
		Where(automationsteprecord.RunID(runID), automationsteprecord.StepID(f.wait)).
		Only(t.Context())
	require.NoError(t, err, "one record of the Wait for event")
	return wait.AwaitedAction, lo.FromPtr(wait.PathID)
}

// arrivedPath is the id of the Wait for event's `arrived` path.
func (f awaitedFlow) arrivedPath(t *testing.T) automationstep.ID {
	t.Helper()
	live, err := testhelper.Module[*automations.Module](f.env).Get(t.Context(), scoped.New(f.env.DB, fixtures.OrScenariosID), f.automationID)
	require.NoError(t, err)
	version, _ := versioneddefinition.LiveAndDraft(live)
	return version.Steps.Steps[0].Payload.(automationstep.WaitForEvent).Arrived.ID
}

// callHook makes the call of the HTTP step the Enrollment stands on, the hook answering status.
func (f awaitedFlow) callHook(t *testing.T, runID int64, status int) {
	t.Helper()
	stepper := httpExecution(f.env, f.env.Cipher, f.clock.Now, httpResponse{status: status})
	// test writes: ExecuteHTTP is the operation under test: every caller asserts the awaited answer the step keeps or retries on
	outcome := stepper.ExecuteHTTP(t.Context(), scoped.New(f.env.DB, fixtures.OrScenariosID), automations.ExecuteHTTPInput{
		RunID: runID, StepID: f.env.CurrentStepID(t, runID), Attempt: jobrun.Attempt{Number: 1, Limit: 3, CreatedAt: f.clock.Now()},
	})
	require.NoError(t, outcome.Err)
}

// The copy is kept while the Enrollment runs and cleared in the move that ends it, whatever its
// end: the path the record says it took stays.
func TestTheKeptEventIsClearedWhenTheEnrollmentEnds(t *testing.T) {
	const cancelled, upgraded = "subscription.cancelled", "plan.upgraded"
	for name, c := range map[string]struct {
		runID int64
		end   func(t *testing.T, f awaitedFlow, c *ent.Contact, runID int64)
		ends  runstate.ProgressState
	}{
		"an exit event": {fixtures.AutomationRunArrivedEndingExitID, func(t *testing.T, f awaitedFlow, c *ent.Contact, _ int64) {
			t.Helper()
			// test writes: the exit Event's arrival is what ends the Enrollment, the operation under test
			handStored(t, f.env, c.ID, cancelled, collected(c.ID, cancelled, f.clock.Now(), nil))
		}, runstate.ProgressStateExited},
		"the goal event": {fixtures.AutomationRunArrivedEndingGoalID, func(t *testing.T, f awaitedFlow, c *ent.Contact, _ int64) {
			t.Helper()
			// test writes: the goal Event's arrival is what ends the Enrollment, the operation under test
			handStored(t, f.env, c.ID, upgraded, collected(c.ID, upgraded, f.clock.Now(), nil))
		}, runstate.ProgressStateGoalReached},
		"a refused call": {fixtures.AutomationRunArrivedEndingRefusedID, func(t *testing.T, f awaitedFlow, _ *ent.Contact, runID int64) {
			t.Helper()
			f.clock.Advance(2 * time.Hour)
			f.run(t)
			f.callHook(t, runID, http.StatusNotFound)
		}, runstate.ProgressStateFailed},
		"the last step done": {fixtures.AutomationRunArrivedEndingDoneID, func(t *testing.T, f awaitedFlow, _ *ent.Contact, runID int64) {
			t.Helper()
			f.clock.Advance(2 * time.Hour)
			f.run(t)
			f.callHook(t, runID, http.StatusOK)
		}, runstate.ProgressStateCompleted},
	} {
		t.Run(name, func(t *testing.T) {
			env, clock := awaitedEnv(t)
			f := awaitFlowOn(t, env, clock, c.runID)
			contact, runID := f.contact, f.runID
			whileRunning, _ := f.keptOf(t, runID)

			c.end(t, f, contact, runID)

			status := statusOf(t, env, runID)
			assert.Equal(t, c.ends, status)
			afterTheEnd, path := f.keptOf(t, runID)
			assert.Equal(t, awaitedAction, lo.FromPtr(whileRunning), "kept while it runs")
			assert.Nil(t, afterTheEnd, "cleared when it ends")
			arrivedPath := f.arrivedPath(t)
			assert.Equal(t, arrivedPath, path, "the path taken stays")
		})
	}
}

// A Wait for event that is the Enrollment's last Step completes it as it arrives, and keeps no
// copy: nothing comes after it to read one.
func TestAWaitForEventThatCompletesTheEnrollmentKeepsNoCopy(t *testing.T) {
	f := awaitFlow(t, fixtures.AutomationRunAwaitedBareID)
	contact, runID := f.contact, f.runID

	f.clock.Advance(time.Minute)
	f.order(t, contact, "Lamp")

	status := statusOf(t, f.env, runID)
	assert.Equal(t, runstate.ProgressStateCompleted, status)
	kept, path := f.keptOf(t, runID)
	assert.Nil(t, kept)
	arrivedPath := f.arrivedPath(t)
	assert.Equal(t, arrivedPath, path)
}

// A refusal of tracking may delete the Event a Wait for event arrives on between the read that
// finds it and the move that keeps its copy (ADR 0120, ADR 0136): the move then keeps no copy of an
// Event that is gone, at the wake as at the timeout. The path stays `arrived`, as it would had the
// move committed first and the refusal cleared its copy after, and a later Step reads the name as
// absent.
func TestAnArrivalWhoseEventIsDeletedBeforeTheMoveKeepsNoCopy(t *testing.T) {
	for name, arrive := range map[string]func(t *testing.T, f awaitedFlow, c *ent.Contact, runID int64){
		"at the wake": func(t *testing.T, f awaitedFlow, c *ent.Contact, _ int64) {
			t.Helper()
			f.clock.Advance(time.Minute)
			// test writes: the arrival of the awaited Event, which the refusal then deletes, is the operation under test
			require.NoError(t, f.env.Bus.Publish(t.Context(), collected(c.ID, awaitedAction, f.clock.Now(), map[string]any{"product": "Lamp"})))
			stored := storedFor(t, f.env, c.ID, awaitedAction)
			require.Equal(t, []int64{c.ID}, lo.Map(stored, func(e *ent.Event, _ int) int64 { return lo.FromPtr(e.ContactID) }), "one Event is stored for the Contact")
			deleteOnceRead(f.env, c.ID, awaitedAction)
			in := automations.OnEventInput{ContactID: c.ID, Event: automations.Event{Action: awaitedAction, SourceID: *stored[0].SourceID, OccurredAt: stored[0].OccurredAt}}
			require.NoError(t, testhelper.Module[*automations.StepExecution](f.env).OnEvent(t.Context(), scoped.New(f.env.DB, fixtures.OrScenariosID), in))
		},
		"at the timeout": func(t *testing.T, f awaitedFlow, c *ent.Contact, runID int64) {
			t.Helper()
			f.clock.Advance(waitTimeout + 5*time.Minute)
			// Recorded within the window, its trigger job not yet run.
			// test writes: the Event recorded within the window, which the refusal then deletes, is what the timeout reads, the operation under test
			require.NoError(t, f.env.Bus.Publish(t.Context(), collected(c.ID, awaitedAction, f.clock.Now().Add(-30*time.Minute), map[string]any{"product": "Lamp"})))
			deleteOnceRead(f.env, c.ID, awaitedAction)
			require.NoError(t, testhelper.Module[*automations.StepExecution](f.env).Step(t.Context(), scoped.New(f.env.DB, fixtures.OrScenariosID), runID, f.wait))
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := awaitFlow(t, fixtures.AutomationRunAwaitedHourAfterID)
			contact, runID := f.contact, f.runID

			arrive(t, f, contact, runID)

			kept, path := f.keptOf(t, runID)
			assert.Nil(t, kept, "no copy of an Event that is gone")
			arrivedPath := f.arrivedPath(t)
			assert.Equal(t, arrivedPath, path, "the path taken stays")
			stored := storedFor(t, f.env, contact.ID, awaitedAction)
			assert.Empty(t, stored, "the refusal deleted the Event")
		})
	}
}

// storedFor is the Events of the action stored for the Contact: the fixtures hold others of the action for other Contacts.
func storedFor(t *testing.T, env *testhelper.TestEnv, contactID int64, action string) []*ent.Event {
	t.Helper()
	return lo.Filter(env.StoredEvents(t, action), func(e *ent.Event, _ int) bool { return lo.FromPtr(e.ContactID) == contactID })
}

// deleteOnceRead deletes the first stored Event of the Contact and action a read of the env's client returns,
// right after that read, as a refusal of tracking that commits between a read of an Event and a
// write that depends on it does.
func deleteOnceRead(env *testhelper.TestEnv, contactID int64, action string) {
	done := false
	env.Unscoped.Event.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			v, err := next.Query(ctx, q)
			rows, _ := v.([]*ent.Event)
			read, ok := lo.Find(rows, func(e *ent.Event) bool { return e.Action == action && lo.FromPtr(e.ContactID) == contactID })
			if err != nil || done || !ok {
				return v, err
			}
			done = true
			// test writes: the refusal of tracking's delete that commits between the read of the Event and the move is the race under test
			return v, env.Unscoped.Event.DeleteOneID(read.ID).Exec(ctx)
		})
	}))
}
