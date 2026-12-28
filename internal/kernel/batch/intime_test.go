package batch_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/batch"
)

// The time of a batch's items being up does not cut off a COMMIT, which ends with the request's own.
func TestAnItemsCommitOutlastsTheTimeOfTheItems(t *testing.T) {
	ends := time.Now().Add(time.Hour)
	request, cancel := context.WithDeadline(t.Context(), ends)
	defer cancel()
	items, endItems := batch.Deadline(request)
	endItems()

	commit, done := batch.Commit(items)
	defer done()

	require.NoError(t, commit.Err())
	deadline, _ := commit.Deadline()
	assert.Equal(t, ends, deadline)
}

// A job's context has no time kept for an answer, so its transactions end with it.
func TestTheCommitOfAnItemNoClientWaitsForEndsWithItsContext(t *testing.T) {
	job, end := context.WithCancel(t.Context())
	commit, done := batch.Commit(job)
	defer done()

	end()

	require.ErrorIs(t, commit.Err(), context.Canceled)
}
