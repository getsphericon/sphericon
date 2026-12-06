package eventretention_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/eventreceipt"
	"github.com/getsphericon/sphericon/ent/rulefiring"
	"github.com/getsphericon/sphericon/ent/withdrawaltombstone"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/eventretention"
)

const eventsRetention = 400 * 24 * time.Hour

var (
	// Fixture Events 500 days old that expire at the 400-day window.
	expiring = []int64{
		fixtures.EventOldAnalyticalID,
		fixtures.EventOldAnalyticalSentID,
		fixtures.EventOldAnalyticalSoftBounceID,
		fixtures.EventOldDeliveredID,
		fixtures.EventOldDelayedID,
		fixtures.EventOldDroppedID,
	}
	// Fixture Events 500 days old that are evidentiary and must stay.
	evidentiary = []int64{
		fixtures.EventOldConfirmedID,
		fixtures.EventOldSmsConfirmedID,
		fixtures.EventOldComplainedID,
		fixtures.EventOldUnsubscribedID,
		fixtures.EventOldHardBounceID,
		fixtures.EventOldSmsUnsubscribedID,
		fixtures.EventOldTelegramUnsubscribedID,
		fixtures.EventOldTelegramBoundID,
		fixtures.EventOldTelegramResubscribedID,
	}
)

// setupRetaining is the env of an Instance configured to keep Events for retention, with opts.
func setupRetaining(t *testing.T, retention time.Duration, opts ...testhelper.Option) *testhelper.TestEnv {
	t.Helper()
	return testhelper.Setup(t, append(opts, testhelper.WithConfig(func(c *config.Config) { c.EventsRetention = retention }))...)
}

// pruneEvents runs the Instance's Event retention once, and returns what it deleted.
func pruneEvents(t *testing.T, env *testhelper.TestEnv) eventretention.Pruned {
	t.Helper()
	p, err := testhelper.Module[*eventretention.UseCase](env).Prune(t.Context())
	require.NoError(t, err)
	return p
}

// presentEvents are the Events of ids still stored.
func presentEvents(t *testing.T, env *testhelper.TestEnv, ids []int64) []int64 {
	t.Helper()
	return env.DB.Event.Query().Where(event.IDIn(ids...)).IDsX(t.Context())
}

func TestPruneEventsDeletesAnalyticalPastWindowOnly(t *testing.T) {
	env := setupRetaining(t, eventsRetention)

	pruneEvents(t, env)

	expired := presentEvents(t, env, expiring)
	assert.Empty(t, expired, "analytical Events past the window are deleted")
	recent := presentEvents(t, env, []int64{fixtures.EventRecentAnalyticalID})
	assert.Equal(t, []int64{fixtures.EventRecentAnalyticalID}, recent, "younger Events are kept")
}

func TestPruneEventsKeepsEvidentiaryRegardlessOfAge(t *testing.T) {
	env := setupRetaining(t, eventsRetention)

	pruneEvents(t, env)

	kept := presentEvents(t, env, evidentiary)
	assert.ElementsMatch(t, evidentiary, kept)
}

func TestPruneEventsDisabledByZeroRetention(t *testing.T) {
	env := setupRetaining(t, 0)
	before := env.DB.Event.Query().IDsX(t.Context())

	pruneEvents(t, env)

	after := env.DB.Event.Query().IDsX(t.Context())
	assert.ElementsMatch(t, before, after)
}

func TestPruneEventsIsIdempotent(t *testing.T) {
	env := setupRetaining(t, eventsRetention)

	pruneEvents(t, env)
	afterFirst := env.DB.Event.Query().IDsX(t.Context())
	pruneEvents(t, env)

	afterSecond := env.DB.Event.Query().IDsX(t.Context())
	assert.ElementsMatch(t, afterFirst, afterSecond)
}

func TestPruneEventsDeletesInBoundedBatches(t *testing.T) {
	env := testhelper.Setup(t)

	// A batch of one forces several rounds; every expired row still goes.
	_, err := events.PruneEvents(t.Context(), env.DB, eventsRetention, 1, time.Now())

	require.NoError(t, err)
	expired := presentEvents(t, env, expiring)
	assert.Empty(t, expired)
	kept := presentEvents(t, env, evidentiary)
	assert.ElementsMatch(t, evidentiary, kept)
}

func firingPresent(t *testing.T, env *testhelper.TestEnv, id int64) bool {
	t.Helper()
	return env.DB.RuleFiring.Query().Where(rulefiring.ID(id)).ExistX(t.Context())
}

// Firings expire with the analytical window (ADR 0019): the same use case, the same cutoff.
func TestPruneEventsDeletesRuleFiringsPastTheWindowOnly(t *testing.T) {
	env := setupRetaining(t, eventsRetention)

	pruneEvents(t, env)

	expired := firingPresent(t, env, fixtures.RuleFiringExpiredID)
	assert.False(t, expired, "a Firing past the window is deleted")
	done := firingPresent(t, env, fixtures.RuleFiringDoneID)
	assert.True(t, done, "a younger Firing is kept")
}

func TestPruneEventsKeepsRuleFiringsWhenRetentionIsZero(t *testing.T) {
	env := setupRetaining(t, 0)

	pruneEvents(t, env)

	expired := firingPresent(t, env, fixtures.RuleFiringExpiredID)
	assert.True(t, expired)
}

// A receipt of an external fact ends with the Event retention window (ADR 0114): the fixture one
// 500 days old is deleted, the recent one kept, and a zero retention keeps both.
func TestPruneEventsDeletesReceiptsPastTheWindow(t *testing.T) {
	for name, tc := range map[string]struct {
		retention time.Duration
		left      []int64
	}{
		"past the window": {eventsRetention, []int64{fixtures.EventReceiptRecentID}},
		"disabled":        {0, []int64{fixtures.EventReceiptOldID, fixtures.EventReceiptRecentID}},
	} {
		t.Run(name, func(t *testing.T) {
			env := setupRetaining(t, tc.retention)

			pruneEvents(t, env)

			left := env.DB.EventReceipt.Query().
				Where(eventreceipt.IDIn(fixtures.EventReceiptOldID, fixtures.EventReceiptRecentID)).
				Order(eventreceipt.ByID()).IDsX(t.Context())
			assert.Equal(t, tc.left, left)
		})
	}
}

// tombstoneWorkspaces is the Workspace of every withdrawal tombstone still stored, in id order.
func tombstoneWorkspaces(t *testing.T, env *testhelper.TestEnv) []int64 {
	t.Helper()
	tombstones := env.DB.WithdrawalTombstone.Query().Order(withdrawaltombstone.ByID()).AllX(t.Context())
	return lo.Map(tombstones, func(w *ent.WithdrawalTombstone, _ int) int64 { return w.WorkspaceID })
}

// A run whose Event delete fails stops there, so a withdrawal tombstone never goes before the
// Events of its age (ADR 0120): while the Event delete fails, the fixtures' two-day-old tombstones stay
// though a one-day window has them due, and the next run, which succeeds, deletes them.
func TestARunWhoseEventPruneFailsKeepsTheTombstones(t *testing.T) {
	env := setupRetaining(t, 24*time.Hour)
	down := errors.New("events down")
	failing := true
	env.DB.Event.Use(failingDeletes(down, &failing))
	retention := testhelper.Module[*eventretention.UseCase](env)

	_, err := retention.Prune(t.Context())
	require.ErrorIs(t, err, down)
	kept := tombstoneWorkspaces(t, env)
	assert.Equal(t, []int64{fixtures.AcmeID, fixtures.GlobexID}, kept)

	failing = false
	_, err = retention.Prune(t.Context())
	require.NoError(t, err)
	left := tombstoneWorkspaces(t, env)
	assert.Empty(t, left)
}

// failingDeletes is an ent hook that fails every delete with err while *failing is true.
func failingDeletes(err error, failing *bool) ent.Hook {
	return func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			if *failing && m.Op().Is(ent.OpDelete|ent.OpDeleteOne) {
				return nil, err
			}
			return next.Mutate(ctx, m)
		})
	}
}
