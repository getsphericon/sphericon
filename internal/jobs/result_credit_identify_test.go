package jobs_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/resultcredit"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Result credit of an Event made before its person was known (ADR 0404): Identify stitches the
// Visitor's Events onto the Contact and the credit of each is looked for then, as of the Event's
// own time.
//
// Acme's Alice was sent a tracked Broadcast email (fixtures).

const aliceEmail = "alice@example.com"

// aliceClicks follows, in a person's browser, a tracked link of the Broadcast email Alice was sent.
func aliceClicks(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	clicksOn(t, env, fixtures.OutboundMessageTrackingSampleID, browserUA)
}

// clicksOn follows the link of the message to dest.test with the userAgent.
func clicksOn(t *testing.T, env *testhelper.TestEnv, messageID int64, userAgent string) {
	t.Helper()
	link, err := env.Tracker.ClickURL(env.Tracked(t, messageID), "https://dest.test/x")
	require.NoError(t, err)
	_, token, _ := strings.Cut(link, "/e/c/")
	resp := follow(t, env, paths.ClickEndpoint.Link(token).String(), userAgent)
	require.Equal(t, http.StatusFound, resp.Code)
}

// anonymously records an Event of Acme's Visitor, of the tracker or of the Event source sourceID.
func anonymously(t *testing.T, env *testhelper.TestEnv, visitorID string, sourceID int64, action string) {
	t.Helper()
	publishEvent(t, env, &events.CollectedEvent{WorkspaceID: fixtures.AcmeID, VisitorID: visitorID, EventSourceID: sourceID, Action: action})
}

// identifyAs binds the Visitor to Alice as the Identify of an Event source does.
func identifyAs(t *testing.T, env *testhelper.TestEnv, ref visitors.Ref) {
	t.Helper()
	identifyContact(t, env, ref, fixtures.ContactAliceID)
}

func identifyContact(t *testing.T, env *testhelper.TestEnv, ref visitors.Ref, contactID int64) {
	t.Helper()
	require.NoError(t, env.Bus.WithinScopedTx(t.Context(), scoped.New(env.DB, fixtures.AcmeID), func(ts *scoped.Scoped) error {
		// test writes: the bind of an Event source's Visitor is the Identify whose credit is asserted
		_, err := testhelper.Module[*visitors.Module](env).BindIn(t.Context(), ts, visitors.BindInput{Visitor: ref, ContactID: contactID})
		return err
	}))
}

// aliceFigure is the figure of the Result in the report of the email Alice was sent.
func aliceFigure(t *testing.T, env *testhelper.TestEnv, id siteapi.EntityID) siteapi.WorkspaceResultNamedFigure {
	t.Helper()
	res, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteEmailBroadcastsGet(t.Context(), siteapi.SiteEmailBroadcastsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: testhelper.EID[siteapi.EntityID](fixtures.BroadcastSentUntrackedID),
	})
	require.NoError(t, err)
	figure, ok := lo.Find(res.Stats.Results, func(f siteapi.WorkspaceResultNamedFigure) bool { return f.ResultID == id })
	require.True(t, ok)
	return figure
}

// assertAliceCount asserts the count of the Result in the report of the email Alice was sent.
func assertAliceCount(t *testing.T, env *testhelper.TestEnv, id siteapi.EntityID, want int, msg ...any) {
	t.Helper()
	got := aliceFigure(t, env, id)
	assert.EqualValues(t, want, got.Count, msg...)
}

func TestATrackerVisitorsEventIsCreditedOnceTheyAreIdentified(t *testing.T) {
	env := testhelper.Setup(t)
	id := addResultFor(t, env, fixtures.OwnerJohnEmail, fixtures.AcmeID, "Trial started", trialStarted)
	aliceClicks(t, env)
	anonymously(t, env, "device-trial", 0, trialStarted)
	env.PerformEnqueuedJobs(t, jobs.ResultCreditEventArgs{})

	// test writes: the Identify whose late credit is under test
	env.IdentifyVisitor(t, "device-trial", aliceEmail)

	assertAliceCount(t, env, id, 0, "Identify waits for no credit")
	env.PerformEnqueuedJobs(t, visitors.EventsStitchedArgs{})
	assertAliceCount(t, env, id, 1)

	// test writes: the repeated Identify, which must credit nothing twice
	env.IdentifyVisitor(t, "device-trial", aliceEmail)
	env.RetryJobs(t, visitors.EventsStitchedArgs{})
	env.PerformEnqueuedJobs(t, visitors.EventsStitchedArgs{})

	assertAliceCount(t, env, id, 1, "an Event is credited once")
}

// The default turned to no tracking between the Event and the Identify: the credit is of the Event's
// time, so it is counted and out of the rate, the same before and after a run over the past.
func TestAnEventBeforeTheDefaultTurnedOffKeepsItsCountOnceItsPersonIsIdentified(t *testing.T) {
	env := testhelper.Setup(t)
	live := addResultFor(t, env, fixtures.OwnerJohnEmail, fixtures.AcmeID, "Trial started", trialStarted)
	recount(t, env)
	aliceClicks(t, env)
	anonymously(t, env, "device-withdrawn", 0, trialStarted)
	// test writes: the default turned to no tracking is what comes between the Event and its credit
	env.TurnTrackingDefaultOff(t, fixtures.OwnerJohnEmail, fixtures.AcmeID)

	// test writes: the Identify whose late credit is under test
	env.IdentifyVisitor(t, "device-withdrawn", aliceEmail)
	env.PerformEnqueuedJobs(t, visitors.EventsStitchedArgs{})

	assertAliceCount(t, env, live, 1)
	recounted := addResultFor(t, env, fixtures.OwnerJohnEmail, fixtures.AcmeID, "Trial started, recounted", trialStarted)
	recount(t, env)
	before, after := aliceFigure(t, env, live), aliceFigure(t, env, recounted)
	assert.Equal(t, before.Count, after.Count)
	assert.Zero(t, before.Rate)
	assert.Zero(t, after.Rate)
}

// The window is counted back from the Event, so a click made after it earns nothing.
func TestAClickAfterTheAnonymousEventDoesNotEarnIt(t *testing.T) {
	env := testhelper.Setup(t)
	id := addResultFor(t, env, fixtures.OwnerJohnEmail, fixtures.AcmeID, "Trial started", trialStarted)
	anonymously(t, env, "device-early", 0, trialStarted)
	aliceClicks(t, env)

	// test writes: the Identify after which the early Event must stay uncredited
	env.IdentifyVisitor(t, "device-early", aliceEmail)
	env.PerformEnqueuedJobs(t, visitors.EventsStitchedArgs{})

	assertAliceCount(t, env, id, 0)
}

// The same anonymousId of an Event source is another Visitor than the tracker's.
func TestAnEventSourcesVisitorIsCreditedOnceItIsIdentified(t *testing.T) {
	env := testhelper.Setup(t)
	id := addResultFor(t, env, fixtures.OwnerJohnEmail, fixtures.AcmeID, "Trial started", trialStarted)
	source := int64(fixtures.EventSourceAcmeRudderStackID)
	aliceClicks(t, env)
	anonymously(t, env, "anon-trial", source, trialStarted)
	anonymously(t, env, "anon-trial", 0, trialStarted)

	identifyAs(t, env, visitors.Ref{EventSourceID: &source, VisitorID: "anon-trial"})
	env.PerformEnqueuedJobs(t, visitors.EventsStitchedArgs{})

	assertAliceCount(t, env, id, 1)
}

// A history of any length is credited, by jobs that each take a part of it.
func TestALongHistoryIsCreditedInParts(t *testing.T) {
	env := testhelper.Setup(t)
	id := addResultFor(t, env, fixtures.OwnerJohnEmail, fixtures.AcmeID, "Trial started", trialStarted)
	aliceClicks(t, env)
	const many = 201
	for i := range many {
		// Another action between them is read past.
		anonymously(t, env, "device-long", 0, lo.Ternary(i == 0, "Page Read", trialStarted))
	}
	anonymously(t, env, "device-long", 0, trialStarted)

	// test writes: the Identify of a long history, whose jobs are under test
	env.IdentifyVisitor(t, "device-long", aliceEmail)

	queued := env.JobsOf(t, visitors.EventsStitchedArgs{}.Kind())
	asked := lo.Map(queued, func(args map[string]any, _ int) any { return args["contactId"] })
	assert.Equal(t, []any{float64(fixtures.ContactAliceID)}, asked, "Identify queues one job for %d Events", many)
	env.PerformEnqueuedJobs(t, visitors.EventsStitchedArgs{})
	assertAliceCount(t, env, id, many)
}

// A purchase made before the person was known stays a guest's: its Order takes no credit, and
// nothing of it is credited to a Result (ADR 0404).
func TestAGuestsOrderStaysUncreditedOnceTheyAreIdentified(t *testing.T) {
	env := testhelper.Setup(t)
	source := int64(fixtures.EventSourceAcmeRudderStackID)
	payment := addResultFor(t, env, fixtures.OwnerJohnEmail, fixtures.AcmeID, "Payment", orders.ActionCompleted)
	aliceClicks(t, env)
	publishEvent(t, env, &events.CollectedEvent{
		WorkspaceID: fixtures.AcmeID, VisitorID: "guest-buyer", EventSourceID: source, Action: orders.ActionCompleted,
		Properties: map[string]any{"order_id": "GUEST-1", "total": 20.0, "currency": "USD"},
	})
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	identifyAs(t, env, visitors.Ref{EventSourceID: &source, VisitorID: "guest-buyer"})
	// A second Order, whose orders job runs after the Identify.
	publishEvent(t, env, &events.CollectedEvent{
		WorkspaceID: fixtures.AcmeID, VisitorID: "guest-late", EventSourceID: source, Action: orders.ActionCompleted,
		Properties: map[string]any{"order_id": "GUEST-2", "total": 20.0, "currency": "USD"},
	})
	identifyAs(t, env, visitors.Ref{EventSourceID: &source, VisitorID: "guest-late"})
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	env.PerformEnqueuedJobs(t, visitors.EventsStitchedArgs{})
	env.PerformEnqueuedJobs(t, jobs.ResultCreditEventArgs{})
	figure := aliceFigure(t, env, payment)
	assert.EqualValues(t, 0, figure.Count)

	o, err := scoped.New(env.DB, fixtures.AcmeID).Order().Query().Where(order.OrderID("GUEST-1")).Only(t.Context())
	require.NoError(t, err)
	assert.EqualValues(t, fixtures.ContactAliceID, lo.FromPtr(o.ContactID))
	assert.Nil(t, o.CreditedMessageID)
	// No report reads an Order Event's credits by themselves, so the rows are read.
	credited, err := scoped.New(env.DB, fixtures.AcmeID).ResultCredit().Query().Where(resultcredit.ContactID(fixtures.ContactAliceID)).All(t.Context())
	require.NoError(t, err)
	assert.Empty(t, credited)
}
