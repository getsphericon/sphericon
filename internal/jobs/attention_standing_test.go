package jobs_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

type attentionDelivery struct {
	ID   string `json:"id"`
	Type string `json:"type"`
	Data struct {
		Kind   string `json:"kind"`
		Object struct {
			Type string `json:"type"`
			ID   string `json:"id"`
		} `json:"object"`
		StartedAt  time.Time  `json:"startedAt"`
		ResolvedAt *time.Time `json:"resolvedAt"`
	} `json:"data"`
}

// deliveryFor selects the receiver's event and checks that the entire tick belongs to that object.
func deliveryFor(t *testing.T, deliveries []attentionDelivery, eventName, kind, objectID string) attentionDelivery {
	t.Helper()
	type identity struct{ eventName, kind, objectID string }
	identities := make([]identity, 0, len(deliveries))
	for _, delivery := range deliveries {
		identities = append(identities, identity{delivery.Type, delivery.Data.Kind, delivery.Data.Object.ID})
	}
	require.Equal(t, []identity{{eventName, kind, objectID}}, identities)
	return deliveries[0]
}

// Subscribe afresh and return the deliveries the receiver gets on each tick.
func attentionReceiver(t *testing.T, env *testhelper.TestEnv, beforeSubscribe func()) func() []attentionDelivery {
	t.Helper()
	return attentionReceiverOf(t, env, fixtures.AcmeID, fixtures.WebhookCodebasicsID, beforeSubscribe)
}

// attentionReceiverOf is attentionReceiver for the fixture webhook endpoint of another Workspace.
func attentionReceiverOf(t *testing.T, env *testhelper.TestEnv, workspaceID, endpointID int64, beforeSubscribe func()) func() []attentionDelivery {
	t.Helper()
	ctx := t.Context()
	s := env.DB.Scoped(workspaceID)
	mod := testhelper.Module[*webhookendpoints.Module](env)
	// test writes: subscribing the fixture endpoint afresh is what each caller asserts (a hold already open at the subscription is not
	// delivered as news; an item present when the endpoint subscribes is its baseline), and Acme's shared endpoint lists only `resolved`.
	subscribe := func(names []string) {
		// test writes: re-subscribing the endpoint to the given event types is what each caller asserts: an item present at subscription is only the baseline, and Acme's shared endpoint lists `resolved` alone
		_, err := mod.Update(ctx, s, endpointID, webhookendpoints.UpdateInput{Revision: new(testhelper.WebhookRevisionIn(ctx, t, s, endpointID)), EventTypes: patch.Set(names)})
		require.NoError(t, err)
	}
	subscribe(nil)
	if beforeSubscribe != nil {
		beforeSubscribe()
	}
	subscribe([]string{events.NameAttentionOpened, events.NameAttentionResolved})
	return attentionObserver(t, env, endpointID)
}

// attentionObserver returns the deliveries the receiver of a fixture endpoint that is already subscribed to the Needs attention
// changes gets on each tick: nothing subscribes it afresh, so the observer's stored set stays as the fixtures left it.
func attentionObserver(t *testing.T, env *testhelper.TestEnv, endpointID int64) func() []attentionDelivery {
	t.Helper()
	rcv := newWebhookReceiver(t)
	worker := deliverWebhookWorker(env, toReceiver(rcv.srv.URL, webhook.NewClientAllowing(2*time.Second, rcv.allow)), time.Now)
	return func() []attentionDelivery {
		t.Helper()
		prior := len(env.QueuedDeliveries(t))
		start := len(rcv.received())
		env.EnqueueJob(t, jobs.AttentionTickArgs{})
		env.PerformEnqueuedJobs(t, jobs.AttentionTickArgs{}, jobs.ObserveAttentionArgs{}, jobs.WebhookEventArgs{})
		for _, d := range env.QueuedDeliveries(t)[prior:] {
			if d.EndpointID == endpointID {
				require.NoError(t, worker.Work(t.Context(), job(d)))
			}
		}
		bodies := rcv.received()[start:]
		out := make([]attentionDelivery, 0, len(bodies))
		for _, body := range bodies {
			var delivery attentionDelivery
			require.NoError(t, json.Unmarshal([]byte(body), &delivery))
			out = append(out, delivery)
		}
		return out
	}
}

// suspendWorkspace and unsuspendWorkspace move a Workspace through the production suspension, as Staff do (ADR 0007).
// A caller uses them only where the transition is what it asserts (a freeze landing between two steps of a send, an
// episode opening and closing) and says so on the call; a test that only needs a Workspace to be suspended starts from a
// suspended fixture Workspace (Thawing, DmSuspended, OrRelayFrozen, JtHeld) instead.
func suspendWorkspace(t *testing.T, env *testhelper.TestEnv, id int64) {
	t.Helper()
	// test writes: the system suspension is the transition each caller asserts: the Workspace's attention items open when it lands and close with Unsuspend
	_, err := testhelper.Module[*suspension.Suspender](env).Suspend(t.Context(), id, suspension.SuspendInput{By: suspension.System, Reason: "test"})
	require.NoError(t, err)
}

func unsuspendWorkspace(t *testing.T, env *testhelper.TestEnv, id int64) {
	t.Helper()
	// test writes: lifting the suspension is the transition the caller asserts: the episode and its attention item close with it
	_, err := testhelper.Module[*suspension.Suspender](env).Unsuspend(t.Context(), id, suspension.System)
	require.NoError(t, err)
}

func TestSuspendedWorkspaceDeliversItsStanding(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)
	tick := attentionObserver(t, env, fixtures.WebhookJcAttentionID)
	require.Empty(t, tick())
	start := env.FixturesNow()
	suspendWorkspace(t, env, fixtures.JcAttentionID) // the suspension opening and lifting an attention episode is what the test checks
	deliveries := tick()
	d := deliveryFor(t, deliveries, events.NameAttentionOpened, "workspaceSuspended", testhelper.ID(fixtures.JcAttentionID))
	require.Equal(t, "workspace", d.Data.Object.Type)
	require.Equal(t, testhelper.ID(fixtures.JcAttentionID), d.Data.Object.ID)
	require.True(t, start.UTC().Truncate(time.Microsecond).Equal(d.Data.StartedAt), "the episode began at the suspension")
	require.Nil(t, d.Data.ResolvedAt)
	unsuspendWorkspace(t, env, fixtures.JcAttentionID) // lifting it closes the episode: the transition is what the test checks
	deliveries = tick()
	d = deliveryFor(t, deliveries, events.NameAttentionResolved, "workspaceSuspended", testhelper.ID(fixtures.JcAttentionID))
	require.True(t, start.UTC().Truncate(time.Microsecond).Equal(d.Data.StartedAt), "the episode keeps the moment it began")
	require.NotNil(t, d.Data.ResolvedAt)
}

func TestOverlappingStaffHoldsDeliverOneEpisodeWhileSuspended(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	ctx := t.Context()
	now := env.FixturesNow()
	tick := attentionReceiverOf(t, env, fixtures.ThawingID, fixtures.WebhookThawingID, nil)
	require.Empty(t, tick(), "subscription begins during suspension")

	s := env.DB.Scoped(fixtures.ThawingID)
	// The fixture holds apply inside their window: the clock moves there between two observations.
	clock.Set(now.Add(-testhelper.StaffHoldWindowAgo))
	deliveries := tick()
	opened := deliveryFor(t, deliveries, events.NameAttentionOpened, "staffHold", testhelper.ID(fixtures.ThawingID))
	require.Equal(t, "workspace", opened.Data.Object.Type)
	require.Equal(t, testhelper.ID(fixtures.ThawingID), opened.Data.Object.ID)
	require.True(t, now.UTC().Truncate(time.Second).AddDate(0, 0, -3).Equal(opened.Data.StartedAt), "the older hold began the episode")
	require.Nil(t, opened.Data.ResolvedAt)

	h := testhelper.Module[*holds.Holds](env)
	// test writes: clearing the later hold, then the older one, and the episode staying open until the last is what the test asserts.
	_, err := h.Clear(ctx, s, holds.ClearInput{Key: fixtures.HoldThawingSecondKey})
	require.NoError(t, err)
	require.Empty(t, tick(), "the later hold still applies")
	// test writes: clearing the older hold after the later one is the transition under test: the episode stays open until the last hold is cleared
	_, err = h.Clear(ctx, s, holds.ClearInput{Key: fixtures.HoldThawingFirstKey})
	require.NoError(t, err)
	deliveries = tick()
	resolved := deliveryFor(t, deliveries, events.NameAttentionResolved, "staffHold", testhelper.ID(fixtures.ThawingID))
	require.True(t, opened.Data.StartedAt.Equal(resolved.Data.StartedAt))
	require.NotNil(t, resolved.Data.ResolvedAt)
}

func TestRenewingAnExpiredStaffHoldDeliversANewOpening(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	tick := attentionReceiver(t, env, nil)
	require.Empty(t, tick())
	renew := func() {
		// test writes: renewing a lapsed hold, and extending an active one, is the operation under test: it opens a new episode, or keeps the start.
		_, err := testhelper.Module[*holds.Holds](env).Set(t.Context(), env.DB.Scoped(fixtures.AcmeID), holds.SetInput{
			Key: fixtures.HoldAcmeLapsedKey, SetBy: "service-a", Hold: holds.Input{ReasonCode: "review", Message: "Review pending", ExpiresAt: clock.Now().Add(time.Hour)},
		})
		require.NoError(t, err)
	}
	firstStart := clock.Now().Truncate(time.Microsecond)
	renew()
	clock.Advance(20 * time.Minute)
	renew() // Extending the active hold before the observation preserves its start.
	firstTick := tick()
	first := deliveryFor(t, firstTick, events.NameAttentionOpened, "staffHold", testhelper.ID(fixtures.AcmeID))
	require.True(t, firstStart.Equal(first.Data.StartedAt))
	clock.Advance(2 * time.Hour)
	resolutionTick := tick()
	deliveryFor(t, resolutionTick, events.NameAttentionResolved, "staffHold", testhelper.ID(fixtures.AcmeID))
	renew()
	secondTick := tick()
	second := deliveryFor(t, secondTick, events.NameAttentionOpened, "staffHold", testhelper.ID(fixtures.AcmeID))
	require.NotEqual(t, first.ID, second.ID)
	require.True(t, clock.Now().Truncate(time.Microsecond).Equal(second.Data.StartedAt))
}
