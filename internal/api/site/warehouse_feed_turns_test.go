package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// An account takes two calls at once. A table that finds no place stays due, so the page says that it is being loaded,
// and it is called as soon as one of them ends.
func TestWarehouseFeedLoadWaitsForAPlaceAmongTheCallsOfItsAccount(t *testing.T) {
	env := newFeedEnv(t)
	tables := env.feedTables(t, fixtures.WarehouseFeedFeedlabNewID)
	before := env.feedTable(t, tables[2].ID)
	var third error
	env.warehouse.during = func() {
		env.warehouse.during = func() {
			// test writes: the call that finds no place is the rule, and the two under way are what takes the places
			third = env.load(t.Context(), tables[2].ID).Err
		}
		second := env.load(t.Context(), tables[1].ID)
		require.NoError(t, second.Err)
	}

	first := env.load(t.Context(), tables[0].ID)

	require.NoError(t, first.Err)
	require.ErrorIs(t, third, providerexecutor.ErrSaturated)
	waiting := env.feedTable(t, tables[2].ID)
	assert.Equal(t, warehousefeedstate.LoadFirst, waiting.LoadState)
	assert.Equal(t, before.NextLoadAt, waiting.NextLoadAt)
	assert.Nil(t, waiting.LeaseEndsAt)
	queued := env.feedLoadsQueued(t)
	assert.Contains(t, queued, tables[2].ID, "told by the call that ended")
}
