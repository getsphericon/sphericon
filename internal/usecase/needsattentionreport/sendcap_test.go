package needsattentionreport_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
)

// withSendCap is the test env with Capton's Send cap set to perDay messages per 24 hours, its bucket
// full, and its two Broadcasts, each to the same three Contacts, placed to start in 2 and 3 hours
// from now (the fixtures' own times are as of when the template database was loaded).
func withSendCap(t *testing.T, perDay int) *testhelper.TestEnv {
	t.Helper()
	env := testhelper.Setup(t)
	env.DB.Workspace.UpdateOneID(fixtures.CaptonID).SetSendCap(perDay).ExecX(t.Context())
	capton := env.DB.Scoped(fixtures.CaptonID)
	now := time.Now()
	require.NoError(t, capton.Broadcast().UpdateOneID(fixtures.BroadcastCaptonSoonerID).SetScheduledAt(now.Add(2*time.Hour)).Exec(t.Context()))
	require.NoError(t, capton.Broadcast().UpdateOneID(fixtures.BroadcastCaptonLaterID).SetScheduledAt(now.Add(3*time.Hour)).Exec(t.Context()))
	return env
}

// startOf is when the Capton Broadcast id is scheduled to start.
func startOf(t *testing.T, env *testhelper.TestEnv, id int64) time.Time {
	t.Helper()
	b, err := env.DB.Scoped(fixtures.CaptonID).Broadcast().Get(t.Context(), id)
	require.NoError(t, err)
	return *b.ScheduledAt
}

// An audience of 3 under a Send cap of 2: the full bucket lets 2 out at the start, and the third
// waits for half of the bucket to refill, 12 hours at 2 per 24 hours.
func TestAScheduledBroadcastLargerThanTheSendCapIsAnItemWithItsFinish(t *testing.T) {
	env := withSendCap(t, 2)
	finish := startOf(t, env, fixtures.BroadcastCaptonSoonerID).Add(12 * time.Hour)

	items := itemsOf(t, env, fixtures.CaptonID)

	item, ok := itemAbout(items, needsattentionreport.KindScheduledBroadcastOverSendCap, fixtures.BroadcastCaptonSoonerID)
	require.True(t, ok)
	assert.Equal(t, needsattentionreport.SeverityDegraded, item.Severity)
	assert.Equal(t, fixtures.BroadcastCaptonSoonerName, item.Subject.Name)
	assert.Equal(t, 3, item.Count, "the estimated audience")
	require.NotNil(t, item.EstimatedCompletionAt)
	assert.True(t, finish.Equal(*item.EstimatedCompletionAt), "expected to finish at %v, got %v", finish, *item.EstimatedCompletionAt)
}

// How the Broadcasts are paced against the Send cap is the broadcasts module's to test
// (ScheduledOverSendCap); without a Send cap none is judged at all.
func TestWithoutASendCapNoScheduledBroadcastIsAnItem(t *testing.T) {
	env := testhelper.Setup(t)

	items := itemsOf(t, env, fixtures.CaptonID)

	assert.Empty(t, items)
}
