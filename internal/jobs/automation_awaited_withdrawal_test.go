package jobs_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages/engagement"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/trackingwithdrawal"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A refusal of tracking reaches a kept Event too (ADR 0120, ADR 0136): an open or click a Wait for
// event kept as `awaited.<name>` is deleted with the Destination's other opens and clicks.

// awaitedOf is a live fixture Automation of JcTrack and the id of its Wait for event and of that Step's
// `arrived` path.
type awaitedOf struct {
	automationID  int64
	wait, arrived automationstep.ID
}

// awaitedIn reads the Wait for event at the index of the root path of the fixture Automation.
func awaitedIn(t *testing.T, env *testhelper.TestEnv, automationID int64, at int) awaitedOf {
	t.Helper()
	wait := definitionOf(t, env, automationID).Steps[at]
	return awaitedOf{automationID: automationID, wait: wait.ID, arrived: waitForEventOf(t, wait).Arrived.ID}
}

// clickAs records a person's click on a link of the message, and works the trigger job the click
// queues, which wakes a Wait for event that awaits it.
func clickAs(t *testing.T, env *testhelper.TestEnv, messageID int64) {
	t.Helper()
	recordClick(t, env, messageID)
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
}

// recordClick records a person's click on a link of the message, and leaves the jobs it queues.
func recordClick(t *testing.T, env *testhelper.TestEnv, messageID int64) {
	t.Helper()
	link, err := env.Tracker.ClickURL(env.Tracked(t, messageID), "https://example.com/offer")
	require.NoError(t, err)
	hit := engagement.Hit{UserAgent: browserUA, Address: "192.0.2.10", MayRecord: func() bool { return true }}
	token := link[len(paths.ClickEndpoint.Link("").On(origin.Origin(env.Tracker.Origin()))):]
	_, err = testhelper.Module[*engagement.Recorder](env).Click(t.Context(), token, hit)
	require.NoError(t, err)
}

// orderAs records the Contact's order, occurred now on the clock, and works the trigger job it
// queues.
func orderAs(t *testing.T, env *testhelper.TestEnv, clock *testhelper.Clock, contactID int64) {
	t.Helper()
	ev := &events.CollectedEvent{WorkspaceID: fixtures.JcTrackID, ContactID: contactID, Action: "order.created", Properties: map[string]any{"product": "Lamp"}, OccurredAt: clock.Now()}
	require.NoError(t, env.Bus.Publish(t.Context(), ev))
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
}

// keptBy is what the Enrollment's record of the Wait for event says: the action of the Event it
// keeps a copy of ("" for none) and the path it took.
func keptBy(t *testing.T, env *testhelper.TestEnv, runID int64, wait automationstep.ID) (string, automationstep.ID) {
	t.Helper()
	rec := recordOf(t, env, runID, wait)
	return lo.FromPtr(rec.AwaitedAction), tookPath(rec)
}

// thanksSent are the thanks messages sent.
func thanksSent(fs *mailbox) []messaging.EmailMessage {
	return lo.Filter(fs.sent(), func(m messaging.EmailMessage, _ int) bool { return m.Subject == "Thanks" })
}

// Alice and Bob each click their welcome email, and a Wait for event keeps each click; Alice also
// orders, and another Wait for event keeps the order. Alice's refusal of tracking deletes the copy
// of her click and nothing else: her path stays `arrived`, the thanks after the wait prints nothing
// for it, her order's copy and Bob's click's copy stay. A second run of the reach-back changes
// nothing more.
func TestARefusalOfTrackingDeletesTheKeptCopyOfTheDestinationsClick(t *testing.T) {
	env, clock := waitUntilEnv(t, time.Now())
	// The deadline of the fixture Wait for the order is an hour after FixturesNow: on the wall clock a
	// test reached later in the run would record the order past it.
	clock.Set(env.FixturesNow())
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.JcTrackID)
	fs := newMailbox()
	stepper := stepperAt(env, newMod(env, resolvingTo(fs.sender)), clock.Now)
	welcome := definitionOf(t, env, fixtures.AutomationJbAwaitClickThanksID).Steps[0]
	clicks := awaitedIn(t, env, fixtures.AutomationJbAwaitClickThanksID, 1)
	purchases := awaitedIn(t, env, fixtures.AutomationJbAwaitPurchaseID, 0)
	alice := standingOn(t, env, clicks.automationID, fixtures.ContactJcTrackAliceID)
	bob := standingOn(t, env, clicks.automationID, fixtures.ContactJcTrackBobID)
	// test writes: the welcomes sent through the production step, the clicks on them and the order are the history the Waits keep a copy of: the copies the
	// refusal deletes must be the ones the production paths wrote, which carry the destination and the message the click came from
	stepped := env.RunNextStep(t, stepper)
	require.True(t, stepped, "Alice's welcome is sent")
	stepped = env.RunNextStep(t, stepper)
	require.True(t, stepped, "Bob's welcome is sent")
	alicesOrder := standingOn(t, env, purchases.automationID, fixtures.ContactJcTrackAliceID)

	alicesWelcome := sentMessageOf(t, env, alice, welcome.ID)
	bobsWelcome := sentMessageOf(t, env, bob, welcome.ID)
	clickAs(t, env, alicesWelcome)
	clickAs(t, env, bobsWelcome)
	orderAs(t, env, clock, fixtures.ContactJcTrackAliceID)
	keptClick, path := keptBy(t, env, alice, clicks.wait)
	require.Equal(t, systemevent.MessageClicked, keptClick, "the click is kept")
	require.Equal(t, clicks.arrived, path)

	// test writes: the refusal of tracking after the click is kept, and its reach-back, are the change under test.
	refuseTracking(t, env, fixtures.JcTrackID, fixtures.ContactJcTrackAliceEmail)

	aliceClick, alicePath := keptBy(t, env, alice, clicks.wait)
	bobClick, _ := keptBy(t, env, bob, clicks.wait)
	aliceOrder, _ := keptBy(t, env, alicesOrder, purchases.wait)
	assert.Empty(t, aliceClick, "the copy of Alice's click is deleted")
	assert.Equal(t, clicks.arrived, alicePath, "the path taken stays")
	assert.Equal(t, systemevent.MessageClicked, bobClick, "Bob's click is another Destination's")
	assert.Equal(t, "order.created", aliceOrder, "an order is no open or click")

	// test writes: Alice's refusal of tracking is the operation under test: the test asserts it deletes only the kept copy of her click and leaves her path, Bob's click and her order alone
	err := testhelper.Module[*trackingwithdrawal.UseCase](env).Withdraw(ctx, s, trackingwithdrawal.Refusal{Channel: channels.Email, Destination: fixtures.ContactJcTrackAliceEmail})
	require.NoError(t, err)

	againAlice, againPath := keptBy(t, env, alice, clicks.wait)
	againBob, _ := keptBy(t, env, bob, clicks.wait)
	againOrder, _ := keptBy(t, env, alicesOrder, purchases.wait)
	assert.Equal(t, []any{"", clicks.arrived, systemevent.MessageClicked, "order.created"}, []any{againAlice, againPath, againBob, againOrder}, "a second run changes nothing more")

	clock.Advance(2 * time.Hour)
	env.RunQueuedSteps(t, stepper)

	thanksMails := thanksSent(fs)
	thanked := lo.Map(thanksMails, func(m messaging.EmailMessage, _ int) string { return m.To })
	require.ElementsMatch(t, []string{fixtures.ContactJcTrackAliceEmail, fixtures.ContactJcTrackBobEmail}, thanked)
	byAddress := lo.KeyBy(thanksMails, func(m messaging.EmailMessage) string { return m.To })
	alicesThanks := byAddress[fixtures.ContactJcTrackAliceEmail].Text
	bobsThanks := byAddress[fixtures.ContactJcTrackBobEmail].Text
	assert.Contains(t, alicesThanks, "Clicked []", "a later Step reads the name as absent")
	assert.Contains(t, bobsThanks, "Clicked [message.clicked]")
}

// Alice clicked her welcome email and a Wait for event kept the click; she then moved to another
// address, and Bob took her old one and refused its tracking (AutomationRunJlWithdrawalAlice). An
// Erasure of Bob before that refusal's reach-back runs does the reach-back's work itself (ADR 0120):
// it deletes the click of Alice's earlier message to the address, and with it the copy her
// Enrollment kept (ADR 0136), whose path stays.
func TestAnErasureBeforeTheReachBackDeletesTheKeptCopyOfTheAddressesClick(t *testing.T) {
	env := testhelper.Setup(t)
	alice := int64(fixtures.AutomationRunJlWithdrawalAliceID)
	clicks := awaitedIn(t, env, fixtures.AutomationJlAwaitClickID, 1)
	keptClick, keptPath := keptBy(t, env, alice, clicks.wait)
	require.Equal(t, systemevent.MessageClicked, keptClick, "the click is kept")
	require.Equal(t, clicks.arrived, keptPath)

	// test writes: Bob's Erasure before the reach-back of the refusal of his address's tracking is the operation under test: the Erasure does the reach-back's work itself.
	err := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.JlWithdrawalID, apitokens.ScopeContactsErase)).ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{ContactID: testhelper.EID[externalapi.EntityID](fixtures.ContactJlWithdrawalBobID)})
	require.NoError(t, err)

	aliceClick, alicePath := keptBy(t, env, alice, clicks.wait)
	assert.Empty(t, aliceClick, "the copy of the click of the address is deleted")
	assert.Equal(t, clicks.arrived, alicePath, "the path taken stays")
}
