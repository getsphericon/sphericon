package trackingwithdrawal_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/trackingwithdrawal"
)

// The withdrawal by a default turned to dont_track (ADR 0120) goes in batches: a run that stops at
// its budget says so and where, and the next run continues after the last message it reached.
// Globex has two tracked messages without a grant: its usage Broadcast's (the lower id) and its
// Automation's captured send.
func TestTheWithdrawalByTheDefaultContinuesAfterTheLastMessageItReached(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	u := testhelper.Module[*trackingwithdrawal.UseCase](env)
	s := env.DB.Scoped(fixtures.GlobexID)
	now := time.Now()

	first, err := u.WithdrawUngranted(ctx, s, trackingwithdrawal.Ungranted{Before: now, Limit: 1, Batches: 1})
	require.NoError(t, err)
	usage, captured := trackedOf(t, s, fixtures.OutboundMessageGlobexUsageID), trackedOf(t, s, fixtures.OutboundMessageGlobexAutomationCapturedID)
	rest, err := u.WithdrawUngranted(ctx, s, trackingwithdrawal.Ungranted{Before: now, After: first.Last, Limit: 1, Batches: 100})
	require.NoError(t, err)
	capturedAfterRest := trackedOf(t, s, fixtures.OutboundMessageGlobexAutomationCapturedID)

	assert.Equal(t, trackingwithdrawal.Progress{Last: fixtures.OutboundMessageGlobexUsageID, More: true}, first,
		"one batch of one message stops at the usage message and says more are left")
	assert.False(t, usage, "the first run withdrew the usage message")
	assert.True(t, captured, "the first run kept to its budget")
	assert.Equal(t, trackingwithdrawal.Progress{Last: fixtures.OutboundMessageGlobexAutomationCapturedID, More: false}, rest)
	assert.False(t, capturedAfterRest, "the next run withdrew the rest")
}

// trackedOf is whether the Outbound message is still tracked.
func trackedOf(t *testing.T, s *ent.Scoped, id int64) bool {
	t.Helper()
	msg, err := s.OutboundMessage().Get(t.Context(), id)
	require.NoError(t, err)
	return outboundmessages.IsTracked(msg)
}
