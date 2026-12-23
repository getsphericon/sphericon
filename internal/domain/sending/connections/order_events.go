package connections

import (
	"context"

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

// queueWaitingOrderEvents queues the deliveries a paused Connection kept, in order of receipt.
func queueWaitingOrderEvents(ctx context.Context, s *ent.Scoped, q events.Enqueuer, id int64) error {
	ids, err := waitingOrders(s, id).Order(ent.Asc(storeorderevent.FieldID)).IDs(ctx)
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

// waitingOrderEvents counts the deliveries a paused Connection keeps for its resume.
func waitingOrderEvents(ctx context.Context, s *ent.Scoped, id int64) (int, error) {
	return waitingOrders(s, id).Count(ctx)
}

// waitingOrders are the Connection's deliveries not processed yet.
func waitingOrders(s *ent.Scoped, id int64) *ent.StoreOrderEventQuery {
	return s.StoreOrderEvent().Query().
		Where(storeorderevent.ConnectionID(id), storeorderevent.ProcessingStateEQ(storeorderprocessing.Pending))
}
