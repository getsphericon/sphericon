package outboundmessagesunchecked_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages/outboundmessagesunchecked"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func withdrawals(env *testhelper.TestEnv) *outboundmessagesunchecked.Module {
	return outboundmessagesunchecked.New(testhelper.Module[*outboundmessages.Module](env), time.Now)
}

// The withdrawal by a default turned to dont_track (ADR 0120) reaches only the messages created up to the moment the default was turned.
func TestTheWithdrawalByTheDefaultLeavesTheMessagesCreatedAfterTheTurn(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.GlobexID)
	turned := time.Now().Add(-2 * time.Hour) // before the usage message was created (outbound_messages.yml)

	_, err := withdrawals(env).WithdrawUngrantedIn(ctx, s, outboundmessagesunchecked.UngrantedPage{Before: turned, Limit: 100})
	require.NoError(t, err)

	msg, err := s.OutboundMessage().Get(ctx, fixtures.OutboundMessageGlobexUsageID)
	require.NoError(t, err)
	assert.True(t, outboundmessages.IsTracked(msg))
}

// The withdrawal leaves a message no render decided yet to its render, which reads the default it
// finds then.
func TestTheWithdrawalByTheDefaultLeavesAMessageNotRenderedYet(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.GlobexID)

	_, err := withdrawals(env).WithdrawUngrantedIn(ctx, s, outboundmessagesunchecked.UngrantedPage{Before: time.Now(), Limit: 100})
	require.NoError(t, err)

	pending, err := s.OutboundMessage().Get(ctx, fixtures.OutboundMessageGlobexID)
	require.NoError(t, err)
	assert.Nil(t, pending.TrackingWithdrawnAt)
}
