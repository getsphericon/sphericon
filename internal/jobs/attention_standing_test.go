package jobs_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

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

// Subscribe afresh and return the deliveries the receiver gets on each tick.
func attentionReceiver(t *testing.T, env *testhelper.TestEnv, beforeSubscribe func()) func() []attentionDelivery {
	t.Helper()
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	mod := testhelper.Module[*webhookendpoints.Module](env)
	subscribe := func(names []string) {
		_, err := mod.Update(ctx, s, fixtures.WebhookCodebasicsID, webhookendpoints.UpdateInput{Revision: testhelper.WebhookRevisionIn(ctx, t, s, fixtures.WebhookCodebasicsID), EventTypes: patch.Set(names)})
		require.NoError(t, err)
	}
	subscribe(nil)
	if beforeSubscribe != nil {
		beforeSubscribe()
	}
	subscribe([]string{events.NameAttentionOpened, events.NameAttentionResolved})
	rcv := newWebhookReceiver(t)
	require.NoError(t, s.WebhookEndpoint().UpdateOneID(fixtures.WebhookCodebasicsID).SetURL(rcv.srv.URL).Exec(ctx))
	worker := jobs.NewDeliverWebhookWorker(env.DB, env.Cipher, webhook.NewClientAllowing(2*time.Second, rcv.allow), time.Now, lowestDraw, env.Bus)
	return func() []attentionDelivery {
		t.Helper()
		prior := len(env.QueuedDeliveries(t))
		start := len(rcv.received())
		env.EnqueueJob(t, jobs.AttentionTickArgs{})
		env.PerformEnqueuedJobs(t, jobs.AttentionTickArgs{}, jobs.ObserveAttentionArgs{}, jobs.WebhookEventArgs{})
		for _, d := range env.QueuedDeliveries(t)[prior:] {
			if d.EndpointID == fixtures.WebhookCodebasicsID {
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

func TestSuspendedWorkspaceDeliversItsStanding(t *testing.T) {
	env := testhelper.Setup(t)
	tick := attentionReceiver(t, env, nil)
	require.Empty(t, tick())
	start := env.FixturesNow().UTC().Truncate(time.Second)
	env.SuspendWorkspace(t.Context(), fixtures.AcmeID, start)
	deliveries := tick()
	require.Len(t, deliveries, 1)
	d := deliveries[0]
	require.Equal(t, events.NameAttentionOpened, d.Type)
	require.Equal(t, "workspaceSuspended", d.Data.Kind)
	require.Equal(t, "workspace", d.Data.Object.Type)
	require.Equal(t, string(fixtures.AcmePublicID), d.Data.Object.ID)
	require.True(t, start.Equal(d.Data.StartedAt))
	require.Nil(t, d.Data.ResolvedAt)
	env.UnsuspendWorkspace(t.Context(), fixtures.AcmeID)
	deliveries = tick()
	require.Len(t, deliveries, 1)
	d = deliveries[0]
	require.Equal(t, events.NameAttentionResolved, d.Type)
	require.Equal(t, "workspaceSuspended", d.Data.Kind)
	require.True(t, start.Equal(d.Data.StartedAt))
	require.NotNil(t, d.Data.ResolvedAt)
}

func TestOverlappingStaffHoldsDeliverOneEpisodeWhileSuspended(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	now := env.FixturesNow()
	tick := attentionReceiver(t, env, func() { env.SuspendWorkspace(ctx, fixtures.AcmeID, now) })
	require.Empty(t, tick(), "subscription begins during suspension")

	s := env.DB.Scoped(fixtures.AcmeID)
	for _, id := range []int64{fixtures.HoldAcmeLapsedID, fixtures.HoldAcmeSecondLapsedID} {
		env.ExtendHold(ctx, fixtures.AcmeID, id, now.Add(time.Hour))
	}
	deliveries := tick()
	require.Len(t, deliveries, 1)
	opened := deliveries[0]
	require.Equal(t, events.NameAttentionOpened, opened.Type)
	require.Equal(t, "staffHold", opened.Data.Kind)
	require.Equal(t, "workspace", opened.Data.Object.Type)
	require.Equal(t, string(fixtures.AcmePublicID), opened.Data.Object.ID)
	require.True(t, now.UTC().Truncate(time.Second).AddDate(0, 0, -3).Equal(opened.Data.StartedAt), "the older hold began the episode")
	require.Nil(t, opened.Data.ResolvedAt)

	h := testhelper.Module[*holds.Holds](env)
	_, err := h.Clear(ctx, s, fixtures.HoldAcmeSecondLapsedKey)
	require.NoError(t, err)
	require.Empty(t, tick(), "the later hold still applies")
	_, err = h.Clear(ctx, s, fixtures.HoldAcmeLapsedKey)
	require.NoError(t, err)
	deliveries = tick()
	require.Len(t, deliveries, 1)
	resolved := deliveries[0]
	require.Equal(t, events.NameAttentionResolved, resolved.Type)
	require.Equal(t, "staffHold", resolved.Data.Kind)
	require.True(t, opened.Data.StartedAt.Equal(resolved.Data.StartedAt))
	require.NotNil(t, resolved.Data.ResolvedAt)
}

func TestRenewingAnExpiredStaffHoldDeliversANewOpening(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	tick := attentionReceiver(t, env, nil)
	require.Empty(t, tick())
	renew := func() {
		_, err := testhelper.Module[*holds.Holds](env).Set(t.Context(), env.DB.Scoped(fixtures.AcmeID), holds.SetInput{
			Key: fixtures.HoldAcmeLapsedKey, SetBy: "service-a", Hold: holds.Input{ReasonCode: "review", Message: "Review pending", ExpiresAt: clock.Now().Add(time.Hour)},
		})
		require.NoError(t, err)
	}
	firstStart := clock.Now().Truncate(time.Microsecond)
	renew()
	clock.Advance(20 * time.Minute)
	renew() // Extending the active hold before the observation preserves its start.
	first := tick()
	require.Len(t, first, 1)
	require.True(t, firstStart.Equal(first[0].Data.StartedAt))
	clock.Advance(2 * time.Hour)
	resolved := tick()
	require.Len(t, resolved, 1)
	require.Equal(t, events.NameAttentionResolved, resolved[0].Type)
	renew()
	second := tick()
	require.Len(t, second, 1)
	require.Equal(t, events.NameAttentionOpened, second[0].Type)
	require.NotEqual(t, first[0].ID, second[0].ID)
	require.True(t, clock.Now().Truncate(time.Microsecond).Equal(second[0].Data.StartedAt))
}
