package broadcasts_test

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/hook"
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
func limitOf(t *testing.T, env *testhelper.TestEnv, s *ent.Scoped, ch channels.Channel, perSecond int) {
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
	s := env.DB.Scoped(fixtures.PacerID)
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

// A send claims under a lock of its Broadcast's row, and its account is filled under the account's
// lock. A Recipient back in the backlog while its job claims is locked by the fill, which the claim
// then waits for, so the fill must wait for nothing of the claim's: else one of the two is aborted.
func TestAFillBesideAClaimDoesNotDeadlock(t *testing.T) {
	d := newDeliveryWith(t, time.Now, fixtures.DispatchID, fixtures.BroadcastDispatchACID, outboundmessages.Config{}, testhelper.Committed())
	limitOf(t, d.env, d.s, channels.Email, 10)
	alice := d.recipient(fixtures.ContactDispatchAliceID)
	// test writes: no operation puts a Recipient back while its job claims; the order of the locks is what is tested
	d.env.Unscoped.BroadcastRecipient.UpdateOneID(alice).SetQueueAt(time.Now().Add(-time.Minute)).ExecX(t.Context())
	claiming, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	d.env.Unscoped.OutboundMessage.Use(func(next ent.Mutator) ent.Mutator {
		return hook.OutboundMessageFunc(func(ctx context.Context, m *ent.OutboundMessageMutation) (ent.Value, error) {
			if m.Op().Is(ent.OpCreate) {
				once.Do(func() { close(claiming); <-release })
			}
			return next.Mutate(ctx, m)
		})
	})
	sendErr, filled := make(chan error, 1), make(chan struct{})
	var fillErr error
	go func() { sendErr <- d.del.SendRecipient(t.Context(), d.s, alice) }()
	<-claiming

	go func() {
		defer close(filled)
		fillErr = d.del.Fill(t.Context(), d.s, d.broadcastID)
	}()

	// The fill either ends at once or waits for the claim; the claim goes on once it is one of the two.
	require.Eventually(t, func() bool {
		select {
		case <-filled:
			return true
		default:
		}
		waiting, err := testhelper.LockWaiters(t.Context(), d.env.SQLDB)
		return err == nil && waiting > 0
	}, 20*time.Second, 10*time.Millisecond)
	close(release)
	require.NoError(t, <-sendErr)
	<-filled
	require.NoError(t, fillErr)
}
