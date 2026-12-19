package broadcastsunchecked_test

import (
	"context"
	"testing"

	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts/broadcastsunchecked"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// cancelFor runs CancelPending for a Contact the way Erasure does, in its purging transaction.
func cancelFor(t *testing.T, env *testhelper.TestEnv, contactID int64) error {
	t.Helper()
	return env.CancelPendingFor(t, contactID, broadcastsunchecked.New(testhelper.Module[*broadcasts.Module](env), env.Bus).CancelPending)
}

func recipientGone(env *testhelper.TestEnv, id int64) bool {
	_, err := env.Unscoped.BroadcastRecipient.Get(context.Background(), id)
	return ent.IsNotFound(err)
}

func TestCancelPendingRemovesTheContactsUnsentRecipientsAndTheirJobs(t *testing.T) {
	env := testhelper.Setup(t)
	for _, id := range []int64{
		fixtures.BroadcastRecipientErasablePendingID, fixtures.BroadcastRecipientBystanderPendingID,
		fixtures.BroadcastRecipientErasableSoloID,
	} {
		env.EnqueueJob(t, jobs.SendRecipientArgs{WorkspaceID: fixtures.InitechID, RecipientID: id, BroadcastID: 1})
	}

	err := cancelFor(t, env, fixtures.ContactErasableID)
	require.NoError(t, err)

	assert.True(t, recipientGone(env, fixtures.BroadcastRecipientErasablePendingID))
	assert.True(t, recipientGone(env, fixtures.BroadcastRecipientErasableSoloID))
	assert.False(t, recipientGone(env, fixtures.BroadcastRecipientBystanderPendingID), "another Contact's recipient stays")
	left := env.JobsOf(t, jobkind.SendRecipient.Kind)
	leftRecipients := lo.Map(left, func(args map[string]any, _ int) any { return args["recipient_id"] })
	assert.Equal(t, []any{float64(fixtures.BroadcastRecipientBystanderPendingID)}, leftRecipients)
}

func TestCancelPendingKeepsARecipientWhoseSendEnded(t *testing.T) {
	env := testhelper.Setup(t)

	err := cancelFor(t, env, fixtures.ContactErasableID)
	require.NoError(t, err)

	assert.False(t, recipientGone(env, fixtures.BroadcastRecipientErasableID),
		"a recipient whose send ended stays as an anonymous record")
}

func TestCancelPendingSettlesABroadcastLeftWithNothingPending(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	err := cancelFor(t, env, fixtures.ContactErasableID)
	require.NoError(t, err)

	solo := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastInitechSendingSoloID)
	assert.Equal(t, sendstate.SendStateSent, solo.SendState)
	shared := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastInitechSendingID)
	assert.Equal(t, sendstate.SendStateSending, shared.SendState, "a pending recipient keeps the Broadcast sending")
}
