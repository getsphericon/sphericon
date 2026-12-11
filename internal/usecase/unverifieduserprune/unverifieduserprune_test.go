package unverifieduserprune_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/unverifieduserprune"
)

const unverifiedRetention = 7 * 24 * time.Hour

func TestPruneUnverifiedDeletesInBoundedBatches(t *testing.T) {
	env := testhelper.Setup(t)
	// PasskeyUnverifiedUna is stale too: no Verified email, no Membership, registered on 2026-01-01.
	stale := []int64{fixtures.StaleUnverifiedUserID, fixtures.StaleUnverifiedBulkOneID, fixtures.StaleUnverifiedBulkTwoID, fixtures.PasskeyUnverifiedUnaID}

	// A batch of one forces several rounds; every stale row still goes.
	deleted, err := testhelper.Module[*unverifieduserprune.UseCase](env).Prune(t.Context(), unverifiedRetention, 1)

	require.NoError(t, err)
	assert.Equal(t, int64(4), deleted, "the four stale Users go, one batch at a time")
	remaining, err := env.DB.User.Query().Where(user.IDIn(stale...)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, remaining)
	fresh, err := env.DB.User.Query().Where(user.ID(fixtures.FreshUnverifiedUserID)).Exist(t.Context())
	require.NoError(t, err)
	assert.True(t, fresh, "younger than the window")
}
