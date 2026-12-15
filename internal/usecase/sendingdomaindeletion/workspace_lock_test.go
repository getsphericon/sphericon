package sendingdomaindeletion_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/sendingdomaindeletion"
)

// Deleting a Sending domain and scheduling a draft that sends from an address on it take the
// Workspace's lock (ADR 0099), so the delete queued behind the schedule reads the armed Broadcast
// and is refused naming it: the domain is never deleted under a Broadcast the check found a draft.
func TestAScheduleQueuedFirstRefusesTheDeleteOfTheDomainItSendsFrom(t *testing.T) {
	ctx := t.Context()
	env := testhelper.Setup(t, testhelper.Committed())
	s := env.DB.Scoped(fixtures.SendRaceID)
	sends := testhelper.Module[*broadcasts.Module](env)
	domains := testhelper.Module[*sendingdomains.Module](env)
	deletion := testhelper.Module[*sendingdomaindeletion.UseCase](env)
	schedule := testhelper.Writer{Name: "schedule", Run: func() error {
		// test writes: the Broadcast schedule queued first is the write under test: it must refuse the domain deletion
		_, err := sends.Schedule(ctx, s, fixtures.BroadcastSendRaceDraftID, broadcasts.ScheduleInput{Revision: testhelper.BroadcastRevisionIn(ctx, t, s, fixtures.BroadcastSendRaceDraftID), Schedule: broadcasts.Moment{At: time.Now().Add(time.Hour)}})
		return err
	}}
	remove := testhelper.Writer{Name: "delete", Run: func() error { return deletion.Delete(ctx, s, fixtures.SendingDomainSendRaceID) }}

	errs := env.QueueBehindWorkspaceLock(t, s, schedule, remove)

	require.NoError(t, errs["schedule"])
	b, err := sends.Get(ctx, s, fixtures.BroadcastSendRaceDraftID)
	require.NoError(t, err)
	var used *liveuse.Error
	require.ErrorAs(t, errs["delete"], &used)
	assert.Equal(t, []liveuse.User{{Kind: liveuse.Broadcast, ID: b.ID, Name: b.Name}}, used.Users)
	kept, err := domains.Get(ctx, s, fixtures.SendingDomainSendRaceID)
	require.NoError(t, err)
	assert.Nil(t, kept.Domain.DiscardedAt, "the domain the Broadcast sends from is kept")
}
