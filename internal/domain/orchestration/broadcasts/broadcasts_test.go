package broadcasts_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// sendKind is the kind of the Broadcast send job.
var sendKind = broadcasts.SendArgs{}.Kind()

// failingQueue is a job queue that cannot take the job: it fails the insert, and first runs
// onInsert (a request that dies together with its queue cancels its context there).
type failingQueue struct {
	events.JobQueue // only the inserts are called

	err      error
	onInsert func()
}

func (q failingQueue) InsertTx(context.Context, *sql.Tx, river.JobArgs, *river.InsertOpts) (*rivertype.JobInsertResult, error) {
	if q.onInsert != nil {
		q.onInsert()
	}
	return nil, q.err
}

func (q failingQueue) InsertManyTx(context.Context, *sql.Tx, []river.InsertManyParams) ([]*rivertype.JobInsertResult, error) {
	if q.onInsert != nil {
		q.onInsert()
	}
	return nil, q.err
}

func (q failingQueue) JobRetryTx(context.Context, *sql.Tx, int64) (*rivertype.JobRow, error) {
	return nil, q.err
}

func TestSendLeavesTheBroadcastADraftWhenTheJobCannotBeQueued(t *testing.T) {
	env := testhelper.Setup(t)
	boom := errors.New("queue down")
	env.Bus.UseJobs(failingQueue{err: boom})

	_, err := testhelper.Module[*broadcasts.Module](env).Send(t.Context(), scoped.New(env.DB, fixtures.AcmeID), fixtures.BroadcastDraftID, testhelper.BroadcastRevisionIn(t.Context(), t, scoped.New(env.DB, fixtures.AcmeID), fixtures.BroadcastDraftID))

	require.ErrorIs(t, err, boom)
	assert.Equal(t, sendstate.Draft, env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastDraftID).SendState)
}

// The claim and the job are one transaction, so a request that dies with its queue cannot
// strand the Broadcast in sending: nothing was committed to roll back by hand.
func TestSendLeavesTheBroadcastADraftWhenTheQueueAndTheRequestFailTogether(t *testing.T) {
	env := testhelper.Setup(t)
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	env.Bus.UseJobs(failingQueue{err: errors.New("queue is down"), onInsert: cancel})

	_, err := testhelper.Module[*broadcasts.Module](env).Send(ctx, scoped.New(env.DB, fixtures.AcmeID), fixtures.BroadcastDraftID, testhelper.BroadcastRevisionIn(ctx, t, scoped.New(env.DB, fixtures.AcmeID), fixtures.BroadcastDraftID))

	require.ErrorContains(t, err, "queue is down")
	got := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastDraftID)
	assert.Equal(t, sendstate.Draft, got.SendState, "a Broadcast whose job was never queued must not stay claimed")
}

func TestScheduleLeavesTheBroadcastADraftWithNoTimeWhenTheJobCannotBeQueued(t *testing.T) {
	env := testhelper.Setup(t)
	boom := errors.New("queue down")
	env.Bus.UseJobs(failingQueue{err: boom})

	_, err := testhelper.Module[*broadcasts.Module](env).Schedule(t.Context(), scoped.New(env.DB, fixtures.AcmeID), fixtures.BroadcastDraftID, broadcasts.ScheduleInput{Revision: testhelper.BroadcastRevisionIn(t.Context(), t, scoped.New(env.DB, fixtures.AcmeID), fixtures.BroadcastDraftID), Schedule: broadcasts.Moment{At: time.Now().Add(time.Hour)}})

	require.ErrorIs(t, err, boom)
	got := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastDraftID)
	assert.Equal(t, sendstate.Draft, got.SendState)
	assert.Nil(t, got.ScheduledAt)
}

// The table names why a status refuses a claim or an unschedule (ADR 0208), never a bare refusal:
// an archived Broadcast is archived whatever its status; one past draft and scheduled is not
// sendable whatever revision it names; a claimable one changed since its revision was read is a
// revision changed; one not scheduled has no schedule to clear.
func TestTheTableNamesWhyAStatusRefusesAMove(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*broadcasts.Module](env)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	revision := func(id int64) int64 { return testhelper.BroadcastRevisionIn(t.Context(), t, acme, id) }
	send := func(id, revision int64) error {
		_, err := m.Send(t.Context(), acme, id, revision)
		return err
	}
	schedule := func(id, revision int64) error {
		_, err := m.Schedule(t.Context(), acme, id, broadcasts.ScheduleInput{Revision: revision, Schedule: broadcasts.Moment{At: time.Now().Add(time.Hour)}})
		return err
	}
	unschedule := func(id int64) error {
		_, err := m.Unschedule(t.Context(), acme, id)
		return err
	}
	past := []int64{fixtures.BroadcastSendingID, fixtures.BroadcastSentID, fixtures.BroadcastFailedID, fixtures.BroadcastCancelledID}

	for _, id := range past {
		require.ErrorIs(t, send(id, revision(id)+1), broadcasts.ErrNotSendable, "broadcast %d", id)
		require.ErrorIs(t, schedule(id, revision(id)+1), broadcasts.ErrNotSendable, "broadcast %d", id)
		require.ErrorIs(t, unschedule(id), broadcasts.ErrNotScheduled, "broadcast %d", id)
	}
	require.ErrorIs(t, send(fixtures.BroadcastArchivedID, revision(fixtures.BroadcastArchivedID)), broadcasts.ErrArchived)
	require.ErrorIs(t, schedule(fixtures.BroadcastArchivedID, revision(fixtures.BroadcastArchivedID)), broadcasts.ErrArchived)
	require.ErrorIs(t, send(fixtures.BroadcastDraftID, revision(fixtures.BroadcastDraftID)+1), broadcasts.ErrRevisionChanged)
	require.ErrorIs(t, schedule(fixtures.BroadcastScheduledID, revision(fixtures.BroadcastScheduledID)+1), broadcasts.ErrRevisionChanged)
	assert.Equal(t, sendstate.Draft, env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastDraftID).SendState)
	assert.Equal(t, sendstate.Scheduled, env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastScheduledID).SendState)
}
