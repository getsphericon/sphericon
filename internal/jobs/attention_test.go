package jobs_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/foxcpp/go-mockdns"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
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
	// Acme, Globex and Paced name an attention event in an endpoint's filter; Initech's endpoints select every
	// event by an empty filter, which is not a subscription.
	require.Contains(t, ids, float64(fixtures.AcmeID))
	require.Contains(t, ids, float64(fixtures.GlobexID))
	require.Contains(t, ids, float64(fixtures.PacedID))
	require.NotContains(t, ids, float64(fixtures.InitechID))
}

func TestAttentionReceiverSeesDomainLossAndRecovery(t *testing.T) {
	clock := testhelper.NewClock(time.Now().UTC().Truncate(time.Second))
	missing := dnstest.Resolver(t, nil)
	resolver := missing
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now), testhelper.WithTXTLookup(func(ctx context.Context, name string) ([]string, error) { return resolver.LookupTXT(ctx, name) }))
	ctx := t.Context()
	scope := scoped.New(env.DB, fixtures.JtAttnDomainID)
	dom, err := scope.SendingDomain().Get(ctx, fixtures.SendingDomainJtAttnDomainID)
	require.NoError(t, err)
	present := dnstest.Resolver(t, map[string]mockdns.Zone{dom.DkimSelector + "._domainkey." + dom.Domain + ".": {TXT: []string{dom.DkimPublicKey}}})
	recheck := func() {
		t.Helper()
		// test writes: re-checking the Sending domain while its record is missing, then present, is the operation under test: it opens and resolves the item.
		require.NoError(t, testhelper.Module[*sendingdomains.Module](env).Recheck(ctx, scope, dom.ID))
	}
	tick := attentionObserver(t, env, fixtures.WebhookJtAttnDomainID)
	require.Empty(t, tick(), "the verified domain is the baseline")
	sourceStart := clock.Now()
	resolver = missing
	recheck()
	clock.Advance(time.Minute)
	opened := tick()
	objectID := testhelper.ID(fixtures.SendingDomainJtAttnDomainID)
	d := deliveryFor(t, opened, orchestrationevents.NameAttentionOpened, "sendingDomainVerificationLost", objectID)
	require.Equal(t, "sendingDomain", d.Data.Object.Type)
	require.Equal(t, sourceStart, d.Data.StartedAt)
	require.Nil(t, d.Data.ResolvedAt)
	require.Empty(t, tick())
	resolver = present
	recheck()
	clock.Advance(time.Minute)
	resolved := tick()
	resolution := deliveryFor(t, resolved, orchestrationevents.NameAttentionResolved, "sendingDomainVerificationLost", objectID)
	require.NotEqual(t, d.ID, resolution.ID)
	require.Equal(t, d.Data.Object, resolution.Data.Object)
	require.Equal(t, sourceStart, resolution.Data.StartedAt)
	require.Equal(t, new(clock.Now()), resolution.Data.ResolvedAt)
}

// Fixtures: JtAttnHeld's only email Integration is disabled, its sending Broadcast is held for it and its active
// Automation cannot send; its endpoint observed it a day ago, before either item, so the first observation here
// finds both.
func TestAttentionReceiverDatesDerivedHoldsFromFirstObservation(t *testing.T) {
	clock := testhelper.NewClock(time.Now().UTC().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	s := scoped.New(env.DB, fixtures.JtAttnHeldID)
	ctx := t.Context()
	tick := attentionObserver(t, env, fixtures.WebhookJtAttnHeldID)
	clock.Advance(time.Minute)
	firstObservation := clock.Now()
	type change struct{ eventName, kind, objectID string }
	check := func(name string, at *time.Time) {
		t.Helper()
		changes := tick()
		got := lo.Map(changes, func(d attentionDelivery, _ int) change { return change{d.Type, d.Data.Kind, d.Data.Object.ID} })
		require.ElementsMatch(t, []change{
			{name, "broadcastHeld", testhelper.ID(fixtures.BroadcastJtAttnHeldID)},
			{name, "automationCannotSend", testhelper.ID(fixtures.AutomationJtAttnHeldEmailID)},
		}, got)
		for _, d := range changes {
			require.Equal(t, firstObservation, d.Data.StartedAt)
			require.Equal(t, at, d.Data.ResolvedAt)
		}
	}
	check(orchestrationevents.NameAttentionOpened, nil)
	require.Empty(t, tick())
	id := int64(fixtures.IntegrationJtAttnHeldRelayID)
	// test writes: enabling the relay Integration is the transition under test: the held Broadcast then goes out through it and both attention items resolve
	_, err := testhelper.Module[*integrations.Module](env).Update(ctx, s, id, integrations.UpdateInput{Revision: new(testhelper.IntegrationRevisionIn(ctx, t, s, id)), Enabled: patch.Set(true)})
	require.NoError(t, err)
	// test writes: the held Broadcast going out once the relay is enabled is the transition under test: its hold item resolves with the send
	err = env.SendBroadcastThrough(t, newMod(env, resolvingTo(acceptingSender())), fixtures.BroadcastJtAttnHeldID)
	require.NoError(t, err)
	clock.Advance(time.Minute)
	check(orchestrationevents.NameAttentionResolved, new(clock.Now()))
}

func TestSendCapSpendingAndFailedBroadcastAgingAreSilentAtReceiver(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.CappedID)
	clock.Set(env.FixturesNow().UTC().Truncate(time.Second))
	report := testhelper.Module[*needsattentionreport.UseCase](env)
	has := func(kind needsattentionreport.Kind) bool {
		t.Helper()
		items, err := report.Items(ctx, s)
		require.NoError(t, err)
		return slices.ContainsFunc(items, func(i needsattentionreport.Item) bool { return i.Kind == kind })
	}
	// Capped holds a Send cap of one, nothing sent, and a Broadcast that failed an hour short of a week ago.
	tick := attentionObserver(t, env, fixtures.WebhookCappedAttentionID)
	require.False(t, has(needsattentionreport.KindSendCapSpent))
	require.True(t, has(needsattentionreport.KindBroadcastFailed))
	require.Empty(t, tick())
	// test writes: the Send taking the last place of the cap is the operation under test: spending it must stay silent at the receiver.
	result, err := testhelper.Module[*outboundmessages.Module](env).Send(ctx, s, outboundmessages.Request{
		Key: "attention-cap-spend", Destination: fixtures.ContactCappedDanEmail,
		Ref: outboundmessages.TransactionalRef{}, Content: outboundmessages.EmailContent{Subject: "Receipt", Body: "<p>Received</p>"},
	})
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, result.Outcome)
	require.True(t, has(needsattentionreport.KindSendCapSpent))
	require.Empty(t, tick())
	clock.Advance(2 * time.Hour)
	require.False(t, has(needsattentionreport.KindBroadcastFailed))
	require.Empty(t, tick())
}
