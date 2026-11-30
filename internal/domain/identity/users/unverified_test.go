package users_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const unverifiedRetention = 7 * 24 * time.Hour

func TestPruneUnverifiedDeletesInBoundedBatches(t *testing.T) {
	env := testhelper.Setup(t)
	stale := []int64{fixtures.StaleUnverifiedUserID, fixtures.StaleUnverifiedBulkOneID, fixtures.StaleUnverifiedBulkTwoID}

	// A batch of one forces several rounds; every stale row still goes.
	deleted, err := testhelper.Module[*users.Module](env).PruneUnverified(t.Context(), unverifiedRetention, 1)

	require.NoError(t, err)
	assert.GreaterOrEqual(t, deleted, int64(3), "at least the stale Users go, one batch at a time")
	remaining, err := env.DB.User.Query().Where(user.IDIn(stale...)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, remaining)
	assert.True(t, env.DB.User.Query().Where(user.ID(fixtures.FreshUnverifiedUserID)).ExistX(t.Context()), "younger than the window")
}
