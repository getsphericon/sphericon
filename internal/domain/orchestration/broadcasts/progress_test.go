package broadcasts_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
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
	detail, err := testhelper.Module[*broadcasts.Module](env).Detail(ctx, scoped.New(env.DB, workspaceID), env.Unscoped.Broadcast.GetX(ctx, broadcastID))
	require.NoError(t, err)
	return detail
}

// daysOn is the moment the messages sent at the fixtures' now come back for the nth time: a Send cap lets
// a day's messages out, and the next ones when all of their hour is a day old (ADR 0406).
func daysOn(env *testhelper.TestEnv, n int) time.Time {
	return env.FixturesNow().Truncate(time.Hour).Add(time.Duration(n) * 25 * time.Hour)
}

// With no job scheduled ahead the ETA is the remaining recipients at the effective
// rate, and the effective rate includes the provider-discovered ceiling (ADR 0023). Relay's Broadcasts
// name the Integration with a manual limit of 2 per second, the provider's ceiling of 4, and a manual
// limit of 10 with a ceiling of 1. The first has another sending Broadcast through it, with two Recipients
// left, which count too.
func TestProgressETAFallsBackToTheEffectiveRate(t *testing.T) {
	cases := []struct {
		name      string
		broadcast int64
		want      time.Duration // for 3 pending
	}{
		{"manual only", fixtures.BroadcastBcRelayCeilManualID, 2500 * time.Millisecond},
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

// A Broadcast whose Workspace has a Send cap says the Send cap is what slows it when it lets out fewer
// messages than are left, and estimates the rest a day's messages at a time. What the Workspace's other
// sending Broadcasts have left counts too: BcCap2's three have three Recipients each, nine under a Send
// cap of 2. Without a Provider limit the Send cap alone gives the estimate.
func TestProgressNamesTheSendCapAndEstimatesTheRecipientsBeyondIt(t *testing.T) {
	cases := []struct {
		name        string
		workspaceID int64
		broadcastID int64
		days        int
	}{
		{"nine at two a day", fixtures.BcCap2ID, fixtures.BroadcastBcCap2PlainID, 4},
		{"three at one a day", fixtures.BcCap1ID, fixtures.BroadcastBcCap1Pending3ID, 2},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			env := testhelper.SetupAtFixturesNow(t)

			p := detailOf(t, env, c.workspaceID, c.broadcastID).Progress

			assert.Equal(t, broadcasts.LimitSendCap, p.LimitedBy)
			require.NotNil(t, p.EstimatedCompletion)
			assert.WithinDuration(t, daysOn(env, c.days), *p.EstimatedCompletion, time.Second)
			assert.Nil(t, p.ResumesAt, "there is room for the next one now")
		})
	}
}

// With both a Provider limit and a Send cap, the estimate names the one that decides: the Provider
// limit's rate (or a recorded last scheduled time) while the Send cap has room for the recipients, the
// Send cap once they outgrow it. The Cap Workspaces' Broadcasts
// were last scheduled an hour ago or an hour ahead, through an Integration of 1 per second or none.
func TestProgressReportsTheLaterOfTheProviderLimitAndTheSendCap(t *testing.T) {
	in := func(d time.Duration) func(*testhelper.TestEnv) time.Time {
		return func(env *testhelper.TestEnv) time.Time { return env.FixturesNow().Add(d) }
	}
	after4Days := func(env *testhelper.TestEnv) time.Time { return daysOn(env, 4) }
	cases := []struct {
		name        string
		workspaceID int64
		broadcastID int64
		want        func(env *testhelper.TestEnv) time.Time
		wantLimit   broadcasts.Limit
	}{
		{"the Send cap outlasts the rate (cap 2, 1 per second, scheduled an hour ago)", fixtures.BcCap2ID, fixtures.BroadcastBcCap2Slow1PastID, after4Days, broadcasts.LimitSendCap},
		{"the Send cap has room for every recipient (cap 100, 1 per second, scheduled an hour ago)", fixtures.BcCap100ID, fixtures.BroadcastBcCap100Slow1PastID, in(3 * time.Second), broadcasts.LimitProviderLimit},
		{"the Send cap outlasts the schedule (cap 2, scheduled an hour ahead)", fixtures.BcCap2ID, fixtures.BroadcastBcCap2FutureID, after4Days, broadcasts.LimitSendCap},
		{"the schedule outlasts a Send cap with room (cap 3, scheduled an hour ahead)", fixtures.BcCap3ID, fixtures.BroadcastBcCap3FutureID, in(time.Hour), broadcasts.LimitProviderLimit},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			env := testhelper.SetupAtFixturesNow(t)

			p := detailOf(t, env, c.workspaceID, c.broadcastID).Progress

			assert.Equal(t, c.wantLimit, p.LimitedBy)
			require.NotNil(t, p.EstimatedCompletion)
			assert.WithinDuration(t, c.want(env), *p.EstimatedCompletion, 2*time.Second)
		})
	}
}

// A Broadcast whose Workspace has spent the Send cap waits: it stays sending with no Hold, says about when
// it goes on, and the estimate counts what was spent (the Transactional sends too). Cap2Spent's was
// spent at the fixtures' now.
func TestProgressSaysWhenSendingGoesOnUnderASpentSendCap(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t)

	detail := detailOf(t, env, fixtures.BcCap2SpentID, fixtures.BroadcastBcCap2SpentPending3ID)
	report, err := testhelper.Module[*broadcasts.Views](env).Report(t.Context(), scoped.New(env.DB, fixtures.BcCap2SpentID), fixtures.BroadcastBcCap2SpentPending3ID)
	require.NoError(t, err)

	p := detail.Progress
	assert.Equal(t, broadcasts.LimitSendCap, p.LimitedBy)
	require.NotNil(t, p.ResumesAt)
	assert.WithinDuration(t, daysOn(env, 1), *p.ResumesAt, time.Second)
	assert.Equal(t, p.ResumesAt, report.ResumesAt)
	assert.Equal(t, sendstate.Sending, report.SendState)
	assert.Nil(t, report.HoldReason)
	require.NotNil(t, p.EstimatedCompletion)
	assert.WithinDuration(t, daysOn(env, 2), *p.EstimatedCompletion, time.Second)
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

	sent, err := testhelper.Module[*broadcasts.Module](env).Detail(ctx, scoped.New(env.DB, fixtures.AcmeID), env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastSentID))
	require.NoError(t, err)
	assert.Nil(t, sent.Progress)
	assert.Equal(t, 11, sent.Stats.Sent)

	sending := detailOf(t, env, fixtures.BcRelayID, fixtures.BroadcastBcRelayPending3ID)
	require.NotNil(t, sending.Progress)
	assert.Equal(t, sending.Stats.Pending, sending.Progress.Remaining)
	assert.Equal(t, sending.Stats.Processed(), sending.Progress.Processed)
}
