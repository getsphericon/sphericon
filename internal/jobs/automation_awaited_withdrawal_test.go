package jobs_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages/engagement"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/automationstep"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/eventmatcher"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/trackingwithdrawal"
)

// A refusal of tracking reaches a kept Event too (ADR 0120, ADR 0136): an open or click a Wait for
// event kept as `awaited.<name>` is deleted with the Destination's other opens and clicks.

// The Triggers the Automations of these tests start on.
const (
	clickFlowTrigger    = "welcome.started"
	purchaseFlowTrigger = "trial.started"
)

// awaitedOf is a live Automation of Acme, started by trigger, whose Steps are steps, and the id of
// its Wait for event and of that Step's `arrived` path.
type awaitedOf struct {
	automationID  int64
	wait, arrived automationstep.ID
}

// publishedAwaiting makes an Automation of Acme started by trigger: the Steps before, a Wait for
// event of an hour under name for an Event of action, then an hour's wait and the Steps after, and
// publishes it.
func publishedAwaiting(t *testing.T, env *testhelper.TestEnv, trigger, name, action string, before, after []automationstep.Step) awaitedOf {
	t.Helper()
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	wait := automationstep.Step{ID: automationstep.NewID(), Payload: automationstep.WaitForEvent{
		Name: name, TimeoutSeconds: 3600, Awaits: automationstep.AwaitedEvent{Matchers: []eventmatcher.Matcher{{Action: action}}},
		Arrived: plainPath(automationstep.NewID()), TimedOut: plainPath(automationstep.NewID()),
	}}
	steps := lo.Flatten([][]automationstep.Step{before, {wait, {ID: automationstep.NewID(), Payload: automationstep.Wait{Seconds: 3600}}}, after})
	root := automationstep.Root(steps...)
	a, err := m.Create(ctx, s, automations.CreateInput{Name: "Awaiting " + name, Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: trigger}}, Steps: &root})
	require.NoError(t, err)
	_, err = m.Publish(ctx, s, a.ID, testhelper.AutomationRevisionIn(ctx, t, s, a.ID))
	require.NoError(t, err)
	return awaitedOf{automationID: a.ID, wait: wait.ID, arrived: wait.Payload.(automationstep.WaitForEvent).Arrived.ID}
}

// enrollOn enrolls the Contact of Acme on the Trigger's Event, occurred now on the clock, and
// returns its one Enrollment in the Automation.
func enrollOn(t *testing.T, env *testhelper.TestEnv, clock *testhelper.Clock, trigger string, automationID, contactID int64) int64 {
	t.Helper()
	err := testhelper.Module[*automations.StepExecution](env).OnEvent(t.Context(), env.DB.Scoped(fixtures.AcmeID),
		automations.OnEventInput{ContactID: contactID, Event: automations.Event{Action: trigger, OccurredAt: clock.Now()}})
	require.NoError(t, err)
	return enrollmentOf(t, env, automationID, contactID)
}

// clickAs records a person's click on a link of the message, and works the trigger job the click
// queues, which wakes a Wait for event that awaits it.
func clickAs(t *testing.T, env *testhelper.TestEnv, messageID int64) {
	t.Helper()
	link, err := env.Tracker.ClickURL(env.Tracked(t, messageID), "https://example.com/offer")
	require.NoError(t, err)
	hit := engagement.Hit{UserAgent: browserUA, Address: "192.0.2.10", MayRecord: func() bool { return true }}
	token := link[len(env.Tracker.Origin()+"/e/c/"):]
	_, err = testhelper.Module[*engagement.Recorder](env).Click(t.Context(), token, hit)
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{})
}

// orderAs records the Contact's order, occurred now on the clock, and works the trigger job it
// queues.
func orderAs(t *testing.T, env *testhelper.TestEnv, clock *testhelper.Clock, contactID int64) {
	t.Helper()
	ev := &events.CollectedEvent{WorkspaceID: fixtures.AcmeID, ContactID: contactID, Action: "order.created", Properties: map[string]any{"product": "Lamp"}, OccurredAt: clock.Now()}
	require.NoError(t, env.Publisher().Publish(t.Context(), ev))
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
func thanksSent(fs *fakeSender) []messaging.EmailMessage {
	return lo.Filter(fs.sent, func(m messaging.EmailMessage, _ int) bool { return m.Subject == "Thanks" })
}

// Alice and Bob each click their welcome email, and a Wait for event keeps each click; Alice also
// orders, and another Wait for event keeps the order. Alice's refusal of tracking deletes the copy
// of her click and nothing else: her path stays `arrived`, the thanks after the wait prints nothing
// for it, her order's copy and Bob's click's copy stay. A second run of the reach-back changes
// nothing more.
func TestARefusalOfTrackingDeletesTheKeptCopyOfTheDestinationsClick(t *testing.T) {
	env, clock := waitUntilEnv(t, time.Now().UTC().Truncate(time.Second))
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	fs := &fakeSender{}
	stepper := stepperAt(env, newMod(env, resolvingTo(fs)), clock.Now)
	welcome := welcomeEmail()
	thanks := automationstep.Step{ID: automationstep.NewID(), Payload: automationstep.Email{Subject: "Thanks", Doc: paragraphDoc("Clicked [{{ awaited.click.action }}]")}}
	clicks := publishedAwaiting(t, env, clickFlowTrigger, "click", systemevent.EmailClicked, []automationstep.Step{welcome}, []automationstep.Step{thanks})
	purchases := publishedAwaiting(t, env, purchaseFlowTrigger, "purchase", "order.created", nil, nil)
	alice := enrollOn(t, env, clock, clickFlowTrigger, clicks.automationID, fixtures.ContactAliceID)
	bob := enrollOn(t, env, clock, clickFlowTrigger, clicks.automationID, fixtures.ContactBobID)
	stepped := env.RunNextStep(t, stepper)
	require.True(t, stepped, "Alice's welcome is sent")
	stepped = env.RunNextStep(t, stepper)
	require.True(t, stepped, "Bob's welcome is sent")
	alicesOrder := enrollOn(t, env, clock, purchaseFlowTrigger, purchases.automationID, fixtures.ContactAliceID)

	alicesWelcome := sentMessageOf(t, env, alice, welcome.ID)
	bobsWelcome := sentMessageOf(t, env, bob, welcome.ID)
	clickAs(t, env, alicesWelcome)
	clickAs(t, env, bobsWelcome)
	orderAs(t, env, clock, fixtures.ContactAliceID)
	keptClick, path := keptBy(t, env, alice, clicks.wait)
	require.Equal(t, systemevent.EmailClicked, keptClick, "the click is kept")
	require.Equal(t, clicks.arrived, path)

	refuseTracking(t, env)

	aliceClick, alicePath := keptBy(t, env, alice, clicks.wait)
	bobClick, _ := keptBy(t, env, bob, clicks.wait)
	aliceOrder, _ := keptBy(t, env, alicesOrder, purchases.wait)
	assert.Empty(t, aliceClick, "the copy of Alice's click is deleted")
	assert.Equal(t, clicks.arrived, alicePath, "the path taken stays")
	assert.Equal(t, systemevent.EmailClicked, bobClick, "Bob's click is another Destination's")
	assert.Equal(t, "order.created", aliceOrder, "an order is no open or click")

	err := testhelper.Module[*trackingwithdrawal.UseCase](env).Withdraw(ctx, s, trackingwithdrawal.Refusal{Channel: channels.Email, Destination: fixtures.ContactAliceEmail})
	require.NoError(t, err)

	againAlice, againPath := keptBy(t, env, alice, clicks.wait)
	againBob, _ := keptBy(t, env, bob, clicks.wait)
	againOrder, _ := keptBy(t, env, alicesOrder, purchases.wait)
	assert.Equal(t, []any{"", clicks.arrived, systemevent.EmailClicked, "order.created"}, []any{againAlice, againPath, againBob, againOrder}, "a second run changes nothing more")

	clock.Advance(2 * time.Hour)
	env.RunQueuedSteps(t, stepper)

	thanksMails := thanksSent(fs)
	thanked := lo.Map(thanksMails, func(m messaging.EmailMessage, _ int) string { return m.To })
	require.ElementsMatch(t, []string{fixtures.ContactAliceEmail, fixtures.ContactBobEmail}, thanked)
	byAddress := lo.KeyBy(thanksMails, func(m messaging.EmailMessage) string { return m.To })
	alicesThanks := byAddress[fixtures.ContactAliceEmail].Text
	bobsThanks := byAddress[fixtures.ContactBobEmail].Text
	assert.Contains(t, alicesThanks, "Clicked []", "a later Step reads the name as absent")
	assert.Contains(t, bobsThanks, "Clicked [email.clicked]")
}

// moveAddress gives the Acme Contact the address, as its Owner does in the app.
func moveAddress(t *testing.T, env *testhelper.TestEnv, contactID int64, address string) {
	t.Helper()
	ctx := t.Context()
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	body := testhelper.SiteContactEdit(ctx, t, john, fixtures.AcmeID, contactID, func(in *siteapi.SiteUpdateContactInput) {
		in.Email = address
	})
	_, err := john.SiteContactsUpdate(ctx, body, siteapi.SiteContactsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](contactID)})
	require.NoError(t, err)
}

// Alice clicks her welcome email and a Wait for event keeps the click; she then moves to another
// address, and Bob takes her old one and refuses its tracking. An Erasure of Bob before that
// refusal's reach-back runs does the reach-back's work itself (ADR 0120): it deletes the click of
// Alice's earlier message to the address, and with it the copy her Enrollment kept (ADR 0136),
// whose path stays.
func TestAnErasureBeforeTheReachBackDeletesTheKeptCopyOfTheAddressesClick(t *testing.T) {
	env, clock := waitUntilEnv(t, time.Now().UTC().Truncate(time.Second))
	fs := &fakeSender{}
	stepper := stepperAt(env, newMod(env, resolvingTo(fs)), clock.Now)
	welcome := welcomeEmail()
	clicks := publishedAwaiting(t, env, clickFlowTrigger, "click", systemevent.EmailClicked, []automationstep.Step{welcome}, nil)
	alice := enrollOn(t, env, clock, clickFlowTrigger, clicks.automationID, fixtures.ContactAliceID)
	stepped := env.RunNextStep(t, stepper)
	require.True(t, stepped, "Alice's welcome is sent")
	clickAs(t, env, sentMessageOf(t, env, alice, welcome.ID))
	keptClick, _ := keptBy(t, env, alice, clicks.wait)
	require.Equal(t, systemevent.EmailClicked, keptClick, "the click is kept")
	moveAddress(t, env, fixtures.ContactAliceID, "alice.moved@example.com")
	moveAddress(t, env, fixtures.ContactBobID, fixtures.ContactAliceEmail)
	_, err := testhelper.Module[*engagementtracking.Module](env).Record(t.Context(), env.DB.Scoped(fixtures.AcmeID), engagementtracking.RecordInput{
		Channel: channels.Email, Destination: fixtures.ContactAliceEmail, State: engagementtracking.Denied, Provenance: engagementtracking.Manual,
	})
	require.NoError(t, err)

	_, err = env.ExternalScoped(t, apitokens.ScopeContactsErase).ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{ID: testhelper.EID[externalapi.EntityId](fixtures.ContactBobID)})
	require.NoError(t, err)

	aliceClick, alicePath := keptBy(t, env, alice, clicks.wait)
	assert.Empty(t, aliceClick, "the copy of the click of the address is deleted")
	assert.Equal(t, clicks.arrived, alicePath, "the path taken stays")
}
