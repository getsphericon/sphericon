package integrationdeletion_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/integrationdeletion"
)

// Deleting an Integration and scheduling a draft that sends through it take the Workspace's lock
// (ADR 0099), so the second waits for the first and then reads what it committed: the Integration
// is never deleted under a Broadcast that the check found a draft and that is armed meanwhile.
func TestADeleteOfAnIntegrationQueuedFirstRefusesTheScheduleThroughIt(t *testing.T) {
	r := newIntegrationRace(t)

	errs := r.env.QueueBehindWorkspaceLock(t, r.scope, r.remove, r.schedule)

	require.NoError(t, errs["delete"])
	require.ErrorIs(t, errs["schedule"], outboundmessages.ErrRouteHeld)
	b := r.broadcast(t)
	assert.Equal(t, broadcast.SendStateDraft, b.SendState)
}

func TestAScheduleQueuedFirstRefusesTheDeleteOfTheIntegrationItSendsThrough(t *testing.T) {
	r := newIntegrationRace(t)

	errs := r.env.QueueBehindWorkspaceLock(t, r.scope, r.schedule, r.remove)

	require.NoError(t, errs["schedule"])
	b := r.broadcast(t)
	var used *liveuse.Error
	require.ErrorAs(t, errs["delete"], &used)
	assert.Equal(t, []liveuse.User{{Kind: liveuse.Broadcast, ID: b.ID, Name: b.Name}}, used.Users)
	assert.Equal(t, broadcast.SendStateScheduled, b.SendState)
}

// integrationRace is a draft Broadcast that sends through an Integration, with a writer that
// deletes the Integration and one that schedules the Broadcast, on a database of its own.
type integrationRace struct {
	env   *testhelper.TestEnv
	scope *ent.Scoped

	sends            *broadcasts.Module
	remove, schedule testhelper.Writer
}

func newIntegrationRace(t *testing.T) integrationRace {
	t.Helper()
	ctx := t.Context()
	env := testhelper.Setup(t, testhelper.Committed())
	s := env.DB.Scoped(fixtures.AcmeID)
	sends := testhelper.Module[*broadcasts.Module](env)
	deletion := testhelper.Module[*integrationdeletion.UseCase](env)

	// test writes: the Broadcast update is the write under test: it must wait for the Workspace lock
	_, err := sends.UpdateOn(ctx, s, broadcasts.OnChannel{Channel: channels.Email, ID: fixtures.BroadcastDraftID}, broadcasts.UpdateInput{Revision: new(testhelper.BroadcastRevisionIn(ctx, t, s, fixtures.BroadcastDraftID)), IntegrationID: patch.Set[int64](fixtures.IntegrationAcmeGenericAID)})
	require.NoError(t, err)
	return integrationRace{
		env:   env,
		scope: s,
		sends: sends,
		remove: testhelper.Writer{Name: "delete", Run: func() error {
			return deletion.Delete(ctx, s, fixtures.IntegrationAcmeGenericAID)
		}},
		schedule: testhelper.Writer{Name: "schedule", Run: func() error {
			// test writes: the Broadcast schedule is the write under test: it must wait for the Workspace lock
			_, err := sends.Schedule(ctx, s, fixtures.BroadcastDraftID, broadcasts.ScheduleInput{Revision: testhelper.BroadcastRevisionIn(ctx, t, s, fixtures.BroadcastDraftID), ScheduledAt: time.Now().Add(time.Hour)})
			return err
		}},
	}
}

func (r integrationRace) broadcast(t *testing.T) *ent.Broadcast {
	t.Helper()
	b, err := r.sends.Get(t.Context(), r.scope, fixtures.BroadcastDraftID)
	require.NoError(t, err)
	return b
}

// Promoting an Integration to its Channel's default moves Live use (ADR 0108), so it takes the
// Workspace's lock: a promotion queued behind the Integration's deletion waits for it, then finds
// the Integration gone, and the Channel keeps the default it had.
func TestAPromotionQueueBehindTheDeleteOfItsIntegrationLeavesTheChannelItsDefault(t *testing.T) {
	ctx := t.Context()
	env := testhelper.Setup(t, testhelper.Committed())
	s := env.DB.Scoped(fixtures.AcmeID)
	integs := testhelper.Module[*integrations.Module](env)
	deletion := testhelper.Module[*integrationdeletion.UseCase](env)

	errs := env.QueueBehindWorkspaceLock(t, s,
		testhelper.Writer{Name: "delete", Run: func() error {
			return deletion.Delete(ctx, s, fixtures.IntegrationAcmeSesID)
		}},
		testhelper.Writer{Name: "promote", Run: func() error {
			// test writes: the Integration update is the write under test: its promotion must queue behind the deletion
			_, err := integs.Update(ctx, s, fixtures.IntegrationAcmeSesID, integrations.UpdateInput{Revision: new(testhelper.IntegrationRevisionIn(ctx, t, s, fixtures.IntegrationAcmeSesID)), IsDefault: patch.Set(true)})
			return err
		}},
	)

	require.NoError(t, errs["delete"])
	require.ErrorIs(t, errs["promote"], integrations.ErrNotFound)
	deleted, err := integs.Get(ctx, s, fixtures.IntegrationAcmeSesID)
	require.NoError(t, err)
	assert.NotNil(t, deleted.DiscardedAt)
	assert.False(t, deleted.IsDefault)
	kept, err := integs.Get(ctx, s, fixtures.IntegrationAcmeDefaultID)
	require.NoError(t, err)
	assert.True(t, kept.IsDefault)
}
