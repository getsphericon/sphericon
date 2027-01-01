package businesseventdeliveries

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/riverqueue/river"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/businesseventdelivery"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
)

const processAttempts = 5

// ProcessBusinessEventDeliveryArgs queues the processing of one kept Business event delivery.
type ProcessBusinessEventDeliveryArgs struct {
	jobkind.Workspace

	EventID int64 `json:"event_id"`
}

func (ProcessBusinessEventDeliveryArgs) Kind() string { return "business_event_delivery_process" }

func (ProcessBusinessEventDeliveryArgs) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: processAttempts}
}

// QueueWaitingIn queues the deliveries a paused Connection kept, in order of receipt, in the transaction that
// resumes it. An Agent connection without mcp:send is refused with ErrSendLocked when there is one to queue.
func (m *Module) QueueWaitingIn(ctx context.Context, s *scoped.Scoped, id int64) error {
	ids, err := waiting(s, id).Order(ent.Asc(businesseventdelivery.FieldID)).IDs(ctx)
	if err != nil {
		return err
	}
	if len(ids) > 0 && events.IsSendLocked(ctx) {
		return ErrSendLocked
	}
	for _, eventID := range ids {
		if err := m.bus.EnqueueIn(ctx, s, ProcessBusinessEventDeliveryArgs{WorkspaceID: s.WorkspaceID(), EventID: eventID}, nil); err != nil {
			return err
		}
	}
	return nil
}

// CountWaiting counts the deliveries a paused Connection keeps for its resume.
func (m *Module) CountWaiting(ctx context.Context, s *scoped.Scoped, id int64) (int, error) {
	return waiting(s, id).Count(ctx)
}

// CountDiscardable counts the deliveries that wait or have failed, which deleting their Connection discards.
func (m *Module) CountDiscardable(ctx context.Context, s *scoped.Scoped, id int64) (int, error) {
	return s.BusinessEventDelivery().Query().Where(businesseventdelivery.ConnectionID(id), discardable()).Count(ctx)
}

// discardable matches the deliveries that wait or have failed.
func discardable() predicate.BusinessEventDelivery {
	return businesseventdelivery.ProcessingStateIn(businesseventprocessing.Pending, businesseventprocessing.Failed)
}

// unacknowledged matches the Conflicts nobody acknowledged.
func unacknowledged() predicate.BusinessEventDelivery {
	return businesseventdelivery.And(businesseventdelivery.ProcessingStateEQ(businesseventprocessing.Conflict), businesseventdelivery.ConflictAcknowledgedAtIsNil())
}

// waiting are the Connection's deliveries not processed yet.
func waiting(s *scoped.Scoped, id int64) *ent.BusinessEventDeliveryQuery {
	return s.BusinessEventDelivery().Query().
		Where(businesseventdelivery.ConnectionID(id), businesseventdelivery.ProcessingStateEQ(businesseventprocessing.Pending))
}

// Unsettled are the Connections of ids that need a Member: a delivery of theirs failed, or is a Conflict nobody
// acknowledged.
func (m *Module) Unsettled(ctx context.Context, s *scoped.Scoped, ids []int64) ([]int64, error) {
	var unsettled []int64
	err := s.BusinessEventDelivery().Query().Where(
		businesseventdelivery.ConnectionIDIn(ids...),
		businesseventdelivery.Or(
			businesseventdelivery.ProcessingStateEQ(businesseventprocessing.Failed),
			unacknowledged(),
		),
	).GroupBy(businesseventdelivery.FieldConnectionID).Scan(ctx, &unsettled)
	return unsettled, err
}

// LastReceived reads when each Connection's newest delivery arrived, in one query however many there are, by the
// index over its keys and never aggregating the store's history (ADR 0324): each Connection costs one row.
func (m *Module) LastReceived(ctx context.Context, s *scoped.Scoped, ids []int64) (map[int64]*time.Time, error) {
	rows, err := s.BusinessEventDelivery().Query().Where(newestOfEach(ids)).
		Select(businesseventdelivery.FieldConnectionID, businesseventdelivery.FieldCreatedAt).All(ctx)
	if err != nil {
		return nil, err
	}
	latest := make(map[int64]*time.Time, len(rows))
	for _, row := range rows {
		latest[row.ConnectionID] = &row.CreatedAt
	}
	return latest, nil
}

// newestOfEach matches the newest delivery of each Connection of ids: a subquery of one row for each, which ent's
// predicates cannot say.
func newestOfEach(ids []int64) predicate.BusinessEventDelivery {
	return func(sel *sql.Selector) {
		dialect := sql.Dialect(sel.Dialect())
		each := dialect.Table(connection.Table)
		kept := dialect.Table(businesseventdelivery.Table).As("kept")
		newest := dialect.Select(kept.C(businesseventdelivery.FieldID)).From(kept).
			Where(sql.ColumnsEQ(kept.C(businesseventdelivery.FieldConnectionID), each.C(connection.FieldID))).
			OrderBy(sql.Desc(kept.C(businesseventdelivery.FieldID))).Limit(1)
		sel.Where(sql.In(sel.C(businesseventdelivery.FieldID),
			dialect.Select().AppendSelectExprAs(newest, "newest_id").From(each).Where(sql.In(each.C(connection.FieldID), lo.ToAnySlice(ids)...))))
	}
}
