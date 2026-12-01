package jobs_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/eventreceipt"
	"github.com/getsphericon/sphericon/ent/rulefiring"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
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
	}
)

func pruneEvents(t *testing.T, env *testhelper.TestEnv, retention time.Duration) {
	t.Helper()
	w := jobs.NewPruneEventsWorker(eventretention.New(env.DB, rules.New(env.Cipher, env.Bus, nil, time.Now), retention, eventretention.Batch, time.Now))
	require.NoError(t, w.Work(t.Context(), job(jobs.PruneEventsArgs{})))
}

func presentEvents(t *testing.T, env *testhelper.TestEnv, ids []int64) int {
	t.Helper()
	return env.DB.Event.Query().Where(event.IDIn(ids...)).CountX(t.Context())
}

func TestPruneEventsDeletesAnalyticalPastWindowOnly(t *testing.T) {
	env := testhelper.Setup(t)

	pruneEvents(t, env, eventsRetention)

	assert.Zero(t, presentEvents(t, env, expiring), "analytical Events past the window are deleted")
	assert.Equal(t, 1, presentEvents(t, env, []int64{fixtures.EventRecentAnalyticalID}), "younger Events are kept")
}

func TestPruneEventsKeepsEvidentiaryRegardlessOfAge(t *testing.T) {
	env := testhelper.Setup(t)

	pruneEvents(t, env, eventsRetention)

	assert.Equal(t, len(evidentiary), presentEvents(t, env, evidentiary))
}

func TestPruneEventsDisabledByZeroRetention(t *testing.T) {
	env := testhelper.Setup(t)
	before := env.DB.Event.Query().CountX(t.Context())

	pruneEvents(t, env, 0)

	assert.Equal(t, before, env.DB.Event.Query().CountX(t.Context()))
}

func TestPruneEventsIsIdempotent(t *testing.T) {
	env := testhelper.Setup(t)

	pruneEvents(t, env, eventsRetention)
	after := env.DB.Event.Query().CountX(t.Context())
	pruneEvents(t, env, eventsRetention)

	assert.Equal(t, after, env.DB.Event.Query().CountX(t.Context()))
}

func TestPruneEventsDeletesInBoundedBatches(t *testing.T) {
	env := testhelper.Setup(t)

	// A batch of one forces several rounds; every expired row still goes.
	deleted, err := events.PruneEvents(t.Context(), env.DB, eventsRetention, 1, time.Now())

	require.NoError(t, err)
	assert.GreaterOrEqual(t, deleted, int64(len(expiring)))
	assert.Zero(t, presentEvents(t, env, expiring))
	assert.Equal(t, len(evidentiary), presentEvents(t, env, evidentiary))
}

func firingPresent(t *testing.T, env *testhelper.TestEnv, id int64) bool {
	t.Helper()
	return env.DB.RuleFiring.Query().Where(rulefiring.ID(id)).ExistX(t.Context())
}

// Firings expire with the analytical window (ADR 0019): the same job, the same cutoff.
func TestPruneEventsDeletesRuleFiringsPastTheWindowOnly(t *testing.T) {
	env := testhelper.Setup(t)

	pruneEvents(t, env, eventsRetention)

	assert.False(t, firingPresent(t, env, fixtures.RuleFiringExpiredID), "a Firing past the window is deleted")
	assert.True(t, firingPresent(t, env, fixtures.RuleFiringDoneID), "a younger Firing is kept")
}

func TestPruneEventsKeepsRuleFiringsWhenRetentionIsZero(t *testing.T) {
	env := testhelper.Setup(t)

	pruneEvents(t, env, 0)

	assert.True(t, firingPresent(t, env, fixtures.RuleFiringExpiredID))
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
			env := testhelper.Setup(t)

			pruneEvents(t, env, tc.retention)

			left := env.DB.EventReceipt.Query().
				Where(eventreceipt.IDIn(fixtures.EventReceiptOldID, fixtures.EventReceiptRecentID)).
				Order(eventreceipt.ByID()).IDsX(t.Context())
			assert.Equal(t, tc.left, left)
		})
	}
}
