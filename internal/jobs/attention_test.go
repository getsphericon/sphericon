package jobs_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/foxcpp/go-mockdns"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
)

func TestAttentionTickQueuesOnlySubscribingWorkspaces(t *testing.T) {
	env := testhelper.Setup(t)
	env.EnqueueJob(t, jobs.AttentionTickArgs{})
	env.PerformEnqueuedJobs(t, jobs.AttentionTickArgs{})
	queued := env.JobsOf(t, jobs.ObserveAttentionArgs{}.Kind())
	ids := make([]any, 0, len(queued))
	for _, j := range queued {
		ids = append(ids, j["workspaceId"])
	}
	require.ElementsMatch(t, []any{float64(fixtures.AcmeID), float64(fixtures.GlobexID)}, ids)
}

func TestAttentionReceiverSeesDomainLossAndRecovery(t *testing.T) {
	clock := testhelper.NewClock(time.Now().UTC().Truncate(time.Second))
	missing := dnstest.Resolver(t, nil)
	resolver := missing
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now), testhelper.WithTXTLookup(func(ctx context.Context, name string) ([]string, error) { return resolver.LookupTXT(ctx, name) }))
	ctx := t.Context()
	scope := env.DB.Scoped(fixtures.AcmeID)
	dom, err := scope.SendingDomain().Get(ctx, fixtures.SendingDomainLostID)
	require.NoError(t, err)
	present := dnstest.Resolver(t, map[string]mockdns.Zone{dom.DkimSelector + "._domainkey." + dom.Domain + ".": {TXT: []string{dom.DkimPublicKey}}})
	recheck := func() {
		t.Helper()
		require.NoError(t, testhelper.Module[*sendingdomains.Module](env).Recheck(ctx, scope, dom.ID))
	}
	resolver = present
	tick := attentionReceiver(t, env, recheck)
	require.Empty(t, tick())
	sourceStart := clock.Now()
	resolver = missing
	recheck()
	clock.Advance(time.Minute)
	opened := tick()
	require.Len(t, opened, 1)
	d := opened[0]
	require.Equal(t, events.NameAttentionOpened, d.Type)
	require.Equal(t, "sendingDomainVerificationLost", d.Data.Kind)
	require.Equal(t, "sendingDomain", d.Data.Object.Type)
	require.Equal(t, testhelper.ID(fixtures.SendingDomainLostID), d.Data.Object.ID)
	require.Equal(t, sourceStart, d.Data.StartedAt)
	require.Nil(t, d.Data.ResolvedAt)
	require.Empty(t, tick())
	resolver = present
	recheck()
	clock.Advance(time.Minute)
	resolved := tick()
	require.Len(t, resolved, 1)
	require.Equal(t, events.NameAttentionResolved, resolved[0].Type)
	require.NotEqual(t, d.ID, resolved[0].ID)
	require.Equal(t, d.Data.Object, resolved[0].Data.Object)
	require.Equal(t, sourceStart, resolved[0].Data.StartedAt)
	require.Equal(t, new(clock.Now()), resolved[0].Data.ResolvedAt)
}

func TestAttentionReceiverDatesDerivedHoldsFromFirstObservation(t *testing.T) {
	clock := testhelper.NewClock(time.Now().UTC().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	s := env.DB.Scoped(fixtures.AcmeID)
	ctx := t.Context()
	tick := attentionReceiver(t, env, nil)
	require.Empty(t, tick())
	setRelayEnabled := func(enabled bool) {
		t.Helper()
		id := int64(fixtures.IntegrationAcmeMailgunID)
		_, err := testhelper.Module[*integrations.Module](env).Update(ctx, s, id, integrations.UpdateInput{Revision: testhelper.IntegrationRevisionIn(ctx, t, s, id), Enabled: patch.Set(enabled)})
		require.NoError(t, err)
	}
	setRelayEnabled(false)
	// The send worker records the hold when its provider cannot send.
	err := env.SendBroadcastThrough(t, newMod(env, failingResolver(messaging.ErrNoProvider), clock.Now), fixtures.BroadcastDraftID)
	require.ErrorIs(t, err, testhelper.ErrBroadcastWaits)
	clock.Advance(time.Minute)
	firstObservation := clock.Now()
	check := func(name string, at *time.Time) {
		t.Helper()
		wanted := map[string]string{testhelper.ID(fixtures.BroadcastDraftID): "broadcastHeld", testhelper.ID(fixtures.AutomationJobsEmailsThenTagID): "automationCannotSend"}
		changes := tick()
		require.Len(t, changes, len(wanted))
		for _, d := range changes {
			require.Equal(t, name, d.Type)
			require.Equal(t, wanted[d.Data.Object.ID], d.Data.Kind)
			delete(wanted, d.Data.Object.ID)
			require.Equal(t, firstObservation, d.Data.StartedAt)
			require.Equal(t, at, d.Data.ResolvedAt)
		}
	}
	check(events.NameAttentionOpened, nil)
	require.Empty(t, tick())
	setRelayEnabled(true)
	require.NoError(t, env.DeliverQueuedBroadcastsThrough(t, newMod(env, resolvingTo(&fakeSender{}), clock.Now)))
	clock.Advance(time.Minute)
	check(events.NameAttentionResolved, new(clock.Now()))
}

func TestSendCapSpendingAndFailedBroadcastAgingAreSilentAtReceiver(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	clock.Set(env.FixturesNow().UTC().Truncate(time.Second))
	report := testhelper.Module[*needsattentionreport.UseCase](env)
	has := func(kind needsattentionreport.Kind) bool {
		t.Helper()
		items, err := report.Items(ctx, s)
		require.NoError(t, err)
		return slices.ContainsFunc(items, func(i needsattentionreport.Item) bool { return i.Kind == kind })
	}
	used, err := testhelper.Module[*providerlimit.Module](env).SentLast24h(ctx, s)
	require.NoError(t, err)
	env.DB.Workspace.UpdateOneID(fixtures.AcmeID).SetSendCap(used + 1).ExecX(ctx)
	require.NoError(t, s.Broadcast().UpdateOneID(fixtures.BroadcastFailedID).SetFailedAt(clock.Now().Add(-7*24*time.Hour+time.Minute)).Exec(ctx))
	tick := attentionReceiver(t, env, nil)
	require.False(t, has(needsattentionreport.KindSendCapSpent))
	require.True(t, has(needsattentionreport.KindBroadcastFailed))
	require.Empty(t, tick())
	result, err := env.OutboundModule().Send(ctx, s, outboundmessages.Request{
		Key: "attention-cap-spend", Destination: fixtures.ContactAliceEmail,
		Ref: outboundmessages.TransactionalRef{}, Content: outboundmessages.EmailContent{Subject: "Receipt", Body: "<p>Received</p>"},
	})
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, result.Outcome)
	require.True(t, has(needsattentionreport.KindSendCapSpent))
	require.Empty(t, tick())
	clock.Advance(2 * time.Minute)
	require.False(t, has(needsattentionreport.KindBroadcastFailed))
	require.Empty(t, tick())
}
