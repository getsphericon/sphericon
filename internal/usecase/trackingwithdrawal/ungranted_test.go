package trackingwithdrawal_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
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
	s := scoped.New(env.DB, fixtures.GlobexID)
	now := time.Now()

	first, err := u.WithdrawUngranted(ctx, s, trackingwithdrawal.Ungranted{Before: now, Limit: 1, Batches: 1})
	require.NoError(t, err)
	usage, captured := stillTracked(t, s, fixtures.OutboundMessageGlobexUsageID), stillTracked(t, s, fixtures.OutboundMessageGlobexAutomationCapturedID)
	rest, err := u.WithdrawUngranted(ctx, s, trackingwithdrawal.Ungranted{Before: now, After: first.Last, Limit: 1, Batches: 100})
	require.NoError(t, err)
	capturedAfterRest := stillTracked(t, s, fixtures.OutboundMessageGlobexAutomationCapturedID)

	assert.Equal(t, trackingwithdrawal.Progress{Last: fixtures.OutboundMessageGlobexUsageID, More: true}, first,
		"one batch of one message stops at the usage message and says more are left")
	assert.False(t, usage, "the first run withdrew the usage message")
	assert.True(t, captured, "the first run kept to its budget")
	assert.Equal(t, trackingwithdrawal.Progress{Last: fixtures.OutboundMessageGlobexAutomationCapturedID, More: false}, rest)
	assert.False(t, capturedAfterRest, "the next run withdrew the rest")
}

// stillTracked is whether the Outbound message is still tracked.
func stillTracked(t *testing.T, s *scoped.Scoped, id int64) bool {
	t.Helper()
	msg, err := s.OutboundMessage().Get(t.Context(), id)
	require.NoError(t, err)
	return outboundmessages.IsTracked(msg)
}

// A run starts after the cursor it is given: Globex's usage message, the lower id, is left tracked
// when the run starts after it, and the captured send after it is withdrawn.
func TestTheWithdrawalByTheDefaultStartsAfterItsCursor(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	u := testhelper.Module[*trackingwithdrawal.UseCase](env)
	s := scoped.New(env.DB, fixtures.GlobexID)

	progress, err := u.WithdrawUngranted(ctx, s, trackingwithdrawal.Ungranted{
		Before: time.Now(), After: fixtures.OutboundMessageGlobexUsageID, Limit: 10, Batches: 1,
	})
	require.NoError(t, err)
	usage := stillTracked(t, s, fixtures.OutboundMessageGlobexUsageID)
	captured := stillTracked(t, s, fixtures.OutboundMessageGlobexAutomationCapturedID)

	assert.Equal(t, trackingwithdrawal.Progress{Last: fixtures.OutboundMessageGlobexAutomationCapturedID, More: false}, progress)
	assert.True(t, usage, "the message before the cursor is not reached")
	assert.False(t, captured, "the message after the cursor is withdrawn")
}
