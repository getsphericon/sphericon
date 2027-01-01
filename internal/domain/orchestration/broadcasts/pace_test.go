package broadcasts_test

import (
	"context"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// limitOf sets the Provider limit per second of the Connection the Workspace's sends of ch go
// through.
func limitOf(t *testing.T, env *testhelper.TestEnv, s *scoped.Scoped, ch channels.Channel, perSecond int) {
	t.Helper()
	integ, err := integrations.NewRoutes().ForSend(t.Context(), s, ch, nil)
	require.NoError(t, err)
	require.NotNil(t, integ.ConnectionID)
	conn, err := s.Connection().Get(t.Context(), *integ.ConnectionID)
	require.NoError(t, err)
	// test writes: the limit is the start of the caller's scenario
	_, err = testhelper.Module[*integrations.Module](env).UpdateConnection(t.Context(), s, conn.ID,
		connections.UpdateInput{Name: conn.Name, MaxPerSecond: patch.FromPtr(&perSecond)})
	require.NoError(t, err)
}

// A Cancel that lands while a send waits for its slot under the Provider limit (ADR 0409): the
// message does not go out, no claim is left, and its slot is given back.
func TestCancelStopsASendThatWaitsForItsSlot(t *testing.T) {
	// The database keeps microseconds: a finer clock leaves a fraction of a token.
	now := time.Now().Truncate(time.Microsecond)
	clock := func() time.Time { return now }
	var during func()
	d := newDeliveryWith(t, clock, fixtures.DispatchID, fixtures.BroadcastDispatchACID, outboundmessages.Config{
		Wait: func(context.Context, time.Duration) error { during(); return nil },
	})
	limitOf(t, d.env, d.s, channels.Email, 1)
	alice := d.recipient(fixtures.ContactDispatchAliceID)
	carol := d.recipient(fixtures.ContactDispatchCarolID)
	require.NoError(t, d.del.SendRecipient(t.Context(), d.s, alice))
	during = func() {
		_, err := d.cancel(d.broadcastID)
		require.NoError(t, err)
	}

	require.NoError(t, d.del.SendRecipient(t.Context(), d.s, carol))

	assert.Equal(t, []string{fixtures.ContactDispatchAliceEmail}, d.box.recipients())
	assert.Empty(t, d.messages(carol))
	assert.Equal(t, sendstate.Cancelled, d.status(d.broadcastID))
	assert.Equal(t, broadcasts.Stats{Recipients: 2, Sent: 1, Cancelled: 1}, d.stats())
	limiter, err := d.s.ConnectionLimiter().Query().Only(t.Context())
	require.NoError(t, err)
	assert.InDelta(t, 0, *limiter.SecondTokens, 1e-9, "the slot is free again")
}

// SMS reserves inside the transaction that records the hand-over, so it takes its slot before it and
// waits with no transaction open (ADR 0409).
func TestAnSMSWaitsForItsSlotWithNoTransactionOpen(t *testing.T) {
	var env *testhelper.TestEnv
	var open []int
	env = testhelper.Setup(t, testhelper.Committed(), testhelper.WithSlotWait(func(ctx context.Context, _ time.Duration) error {
		n, err := testhelper.OpenTransactions(ctx, env.SQLDB)
		open = append(open, n)
		return err
	}))
	s := scoped.New(env.DB, fixtures.PacerID)
	limitOf(t, env, s, channels.SMS, 1)
	del := testhelper.Module[*broadcasts.Delivery](env)
	bea := env.RecipientOf(t.Context(), fixtures.BroadcastPacerSmsHelloID, fixtures.ContactPacerBeaID)
	cyd := env.RecipientOf(t.Context(), fixtures.BroadcastPacerSmsHelloID, fixtures.ContactPacerCydID)
	require.NoError(t, del.SendRecipient(t.Context(), s, bea))

	require.NoError(t, del.SendRecipient(t.Context(), s, cyd))

	assert.Equal(t, []int{0}, open)
	reached := lo.Map(env.SMS.Texts(), func(text testhelper.Text, _ int) string { return text.To })
	assert.Equal(t, []string{"+16175559101", "+16175559102"}, reached)
}
