package businesseventdeliveries

import (
	"context"
	"time"

	"github.com/riverqueue/river"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/storeorderevent"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/storeorderprocessing"
)

const orderEventAttempts = 5

// ProcessStoreOrderArgs queues the processing of one kept store order delivery.
type ProcessStoreOrderArgs struct {
	jobkind.Workspace

	EventID int64 `json:"event_id"`
}

func (ProcessStoreOrderArgs) Kind() string { return "store_order_event_process" }

func (ProcessStoreOrderArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: orderEventAttempts}
}

// QueueWaitingIn queues the deliveries a paused Connection kept, in order of receipt, in the transaction that
// resumes it.
func QueueWaitingIn(ctx context.Context, s *ent.Scoped, q events.Enqueuer, id int64) error {
	ids, err := waiting(s, id).Order(ent.Asc(storeorderevent.FieldID)).IDs(ctx)
	if err != nil {
		return err
	}
	for _, eventID := range ids {
		if err := q.Enqueue(ctx, ProcessStoreOrderArgs{WorkspaceID: s.WorkspaceID(), EventID: eventID}, nil); err != nil {
			return err
		}
	}
	return nil
}

// CountWaiting counts the deliveries a paused Connection keeps for its resume.
func CountWaiting(ctx context.Context, s *ent.Scoped, id int64) (int, error) {
	return waiting(s, id).Count(ctx)
}

// waiting are the Connection's deliveries not processed yet.
func waiting(s *ent.Scoped, id int64) *ent.StoreOrderEventQuery {
	return s.StoreOrderEvent().Query().
		Where(storeorderevent.ConnectionID(id), storeorderevent.ProcessingStateEQ(storeorderprocessing.Pending))
}

// Unsettled are the Connections of ids that need a Member: a delivery of theirs failed, or is a Conflict nobody
// acknowledged.
func Unsettled(ctx context.Context, s *ent.Scoped, ids []int64) ([]int64, error) {
	var unsettled []int64
	err := s.StoreOrderEvent().Query().Where(
		storeorderevent.ConnectionIDIn(ids...),
		storeorderevent.Or(
			storeorderevent.ProcessingStateEQ(storeorderprocessing.Failed),
			storeorderevent.And(storeorderevent.ProcessingStateEQ(storeorderprocessing.Conflict), storeorderevent.ConflictAcknowledgedAtIsNil()),
		),
	).GroupBy(storeorderevent.FieldConnectionID).Scan(ctx, &unsettled)
	return unsettled, err
}

// LastReceived reads when each Connection's newest delivery arrived, by the index over its keys, never aggregating the
// store's history (ADR 0324): a store has few Connections, and each costs one row.
func LastReceived(ctx context.Context, s *ent.Scoped, ids []int64) (map[int64]*time.Time, error) {
	latest := make(map[int64]*time.Time, len(ids))
	for _, id := range ids {
		row, err := s.StoreOrderEvent().Query().Where(storeorderevent.ConnectionID(id)).
			Order(ent.Desc(storeorderevent.FieldID)).Select(storeorderevent.FieldCreatedAt).First(ctx)
		if ent.IsNotFound(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		latest[id] = &row.CreatedAt
	}
	return latest, nil
}
