package broadcasts_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
)

// The progress tests read sending Broadcasts whose three recipients (Alice, Bob and Carol, or Alice,
// Carol and Liam of Relay) are pending, no scheduled job ahead, so the ETA falls back to the Integration's
// rate. Each Workspace and Broadcast holds the limits its test needs (fixtures/workspaces.yml: Relay and
// the Cap Workspaces), and the clock stands still at the fixtures' now, which their last scheduled
// times count from.

// detailOf is the Progress of the Broadcast of the Workspace, read at the fixtures' now.
func detailOf(t *testing.T, env *testhelper.TestEnv, workspaceID, broadcastID int64) broadcasts.Detail {
	t.Helper()
	ctx := t.Context()
	detail, err := testhelper.Module[*broadcasts.Module](env).Detail(ctx, env.DB.Scoped(workspaceID), env.Unscoped.Broadcast.GetX(ctx, broadcastID))
	require.NoError(t, err)
	return detail
}

// With no job scheduled ahead the ETA is the remaining recipients at the effective
// rate, and the effective rate includes the provider-discovered ceiling (ADR 0023). Relay's Broadcasts
// name the Integration with a manual limit of 2 per second, the provider's ceiling of 4, and a manual
// limit of 10 with a ceiling of 1.
func TestProgressETAFallsBackToTheEffectiveRate(t *testing.T) {
	cases := []struct {
		name      string
		broadcast int64
		want      time.Duration // for 3 pending
	}{
		{"manual only", fixtures.BroadcastBcRelayCeilManualID, 1500 * time.Millisecond},
		{"provider only", fixtures.BroadcastBcRelayCeilProviderID, 750 * time.Millisecond},
		{"provider lower than manual", fixtures.BroadcastBcRelayCeilBothID, 3 * time.Second},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			env := testhelper.SetupAtFixturesNow(t)

			p := detailOf(t, env, fixtures.BcRelayID, c.broadcast).Progress

			require.NotNil(t, p.EstimatedCompletion)
			assert.WithinDuration(t, env.FixturesNow().Add(c.want), *p.EstimatedCompletion, time.Millisecond)
		})
	}
}

// Without any ceiling there is nothing to pace by, so no ETA.
func TestProgressHasNoETAWithoutALimit(t *testing.T) {
	env := testhelper.Setup(t)

	p := detailOf(t, env, fixtures.BcRelayID, fixtures.BroadcastBcRelayPending3ID).Progress

	require.NotNil(t, p)
	assert.Equal(t, 3, p.Remaining)
	assert.Nil(t, p.EstimatedCompletion)
	assert.Empty(t, p.LimitedBy, "nothing limits it")
}

// A Broadcast whose Workspace has a Send cap says the Send cap is what slows it when its bucket holds
// fewer tokens than recipients remain, and estimates the rest at the Send cap per 24 hours: the
// first recipients go out at once (the bucket is full), the rest one per 24h/cap. Without a
// Provider limit the Send cap alone gives the estimate.
func TestProgressNamesTheSendCapAndEstimatesTheRecipientsBeyondItsTokens(t *testing.T) {
	cases := []struct {
		name        string
		workspaceID int64
		broadcastID int64
		want        time.Duration // for 3 pending, a full bucket
	}{
		{"two of three fit today", fixtures.BcCap2ID, fixtures.BroadcastBcCap2PlainID, 12 * time.Hour},
		{"one of three fits today", fixtures.BcCap1ID, fixtures.BroadcastBcCap1Pending3ID, 48 * time.Hour},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			env := testhelper.SetupAtFixturesNow(t)

			p := detailOf(t, env, c.workspaceID, c.broadcastID).Progress

			assert.Equal(t, deferralcause.SendCap, p.LimitedBy)
			require.NotNil(t, p.EstimatedCompletion)
			assert.WithinDuration(t, env.FixturesNow().Add(c.want), *p.EstimatedCompletion, time.Second)
		})
	}
}

// With both a Provider limit and a Send cap, the later of the two estimates is reported and names
// its limit: the planner paces by the Provider limit (a recorded last scheduled time, or the rate),
// and the Send cap only wins once the recipients outgrow its bucket. The Cap Workspaces' Broadcasts
// were last scheduled an hour ago or an hour ahead, through an Integration of 1 per second or none.
func TestProgressReportsTheLaterOfTheProviderLimitAndTheSendCap(t *testing.T) {
	cases := []struct {
		name        string
		workspaceID int64
		broadcastID int64
		want        time.Duration // for 3 pending, a full bucket
		wantLimit   deferralcause.Cause
	}{
		{"the Send cap outlasts the rate (cap 2, 1 per second, scheduled an hour ago)", fixtures.BcCap2ID, fixtures.BroadcastBcCap2Slow1PastID, 12 * time.Hour, deferralcause.SendCap},
		{"the bucket holds every recipient (cap 100, 1 per second, scheduled an hour ago)", fixtures.BcCap100ID, fixtures.BroadcastBcCap100Slow1PastID, 3 * time.Second, deferralcause.ProviderLimit},
		{"the Send cap outlasts the schedule (cap 2, scheduled an hour ahead)", fixtures.BcCap2ID, fixtures.BroadcastBcCap2FutureID, 12 * time.Hour, deferralcause.SendCap},
		{"the schedule outlasts a Send cap with room (cap 3, scheduled an hour ahead)", fixtures.BcCap3ID, fixtures.BroadcastBcCap3FutureID, time.Hour, deferralcause.ProviderLimit},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			env := testhelper.SetupAtFixturesNow(t)

			p := detailOf(t, env, c.workspaceID, c.broadcastID).Progress

			assert.Equal(t, c.wantLimit, p.LimitedBy)
			require.NotNil(t, p.EstimatedCompletion)
			assert.WithinDuration(t, env.FixturesNow().Add(c.want), *p.EstimatedCompletion, time.Second)
		})
	}
}

// The estimate reads the Send cap's bucket as it stands (ADR 0067): a bucket other sends (the
// Transactional ones too) emptied just now pushes every remaining recipient a full 24h/cap further out.
// Cap2Spent's bucket was emptied at the fixtures' now.
func TestProgressCountsTheSendCapAlreadySpent(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)

	p := detailOf(t, env, fixtures.BcCap2SpentID, fixtures.BroadcastBcCap2SpentPending3ID).Progress

	assert.Equal(t, deferralcause.SendCap, p.LimitedBy)
	require.NotNil(t, p.EstimatedCompletion)
	assert.WithinDuration(t, env.FixturesNow().Add(36*time.Hour), *p.EstimatedCompletion, time.Minute)
}

// A self-hosted Instance has no Send cap: one stored on the Workspace (a restored dump) neither
// slows the estimate nor is named as a limit. Cap1 stores a Send cap of 1.
func TestProgressIgnoresAStoredSendCapOnSelfhosted(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))

	p := detailOf(t, env, fixtures.BcCap1ID, fixtures.BroadcastBcCap1Pending3ID).Progress

	assert.Empty(t, p.LimitedBy)
	assert.Nil(t, p.EstimatedCompletion)
}

// A Broadcast that is not sending has its figures but no Progress, and a sending one gets
// both from the same count.
func TestDetailHasProgressOnlyWhileSending(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	sent, err := testhelper.Module[*broadcasts.Module](env).Detail(ctx, env.DB.Scoped(fixtures.AcmeID), env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastSentID))
	require.NoError(t, err)
	assert.Nil(t, sent.Progress)
	assert.Equal(t, 11, sent.Stats.Sent)

	sending := detailOf(t, env, fixtures.BcRelayID, fixtures.BroadcastBcRelayPending3ID)
	require.NotNil(t, sending.Progress)
	assert.Equal(t, sending.Stats.Pending, sending.Progress.Remaining)
	assert.Equal(t, sending.Stats.Processed(), sending.Progress.Processed)
}
