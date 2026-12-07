package eventretention_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/withdrawaltombstone"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A withdrawn message's tombstone (ADR 0120) ends with Event retention (ADR 0019), by the same
// cutoff as the Events that could name it.

const day = 24 * time.Hour

func TestAWithdrawnMessagesTombstoneEndsWithEventRetention(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := setupRetaining(t, 3*day, testhelper.WithClock(clock.Now))

	inside := pruneEvents(t, env)
	afterInside := tombstonedMessages(t, env)
	clock.Advance(2 * day)
	past := pruneEvents(t, env)
	afterPast := tombstonedMessages(t, env)

	assert.Zero(t, inside.Tombstones, "the fixtures' tombstones, two days old, are younger than the window")
	assert.Equal(t, []int64{990001, 990002}, afterInside)
	assert.EqualValues(t, 2, past.Tombstones)
	assert.Empty(t, afterPast, "the tombstones end with the Events of their age")
}

// tombstonedMessages is the Outbound message of every withdrawal tombstone still stored.
func tombstonedMessages(t *testing.T, env *testhelper.TestEnv) []int64 {
	t.Helper()
	tombstones := env.DB.WithdrawalTombstone.Query().Order(withdrawaltombstone.ByID()).AllX(t.Context())
	return lo.Map(tombstones, func(w *ent.WithdrawalTombstone, _ int) int64 { return w.OutboundMessageID })
}
