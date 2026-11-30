package outboundmessagesunchecked

import (
	"context"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/testsendreceipt"
)

// The deletes of message retention (ADR 0143), which the use case internal/usecase/messageretention
// runs once the figures the messages made are kept: alone, each would take a report's figures with
// the rows. Each message's tracked links go with it (ON DELETE CASCADE).

// BroadcastBatch selects the Broadcast messages pruned together. RecipientIDs restricts a
// batch to those recipients. Limit bounds the pass over messages left without a recipient.
type BroadcastBatch struct {
	BroadcastID  int64
	RecipientIDs []int64
	Limit        int
}

// TakeOfBroadcast deletes a batch of the Broadcast's messages, or those of the given
// recipients. Locking them before reading tracking eligibility serializes this batch
// with a withdrawal. The caller keeps that eligibility on retained machine opens in this transaction.
func (m *Module) TakeOfBroadcast(ctx context.Context, s *ent.Scoped, batch BroadcastBatch) ([]*ent.OutboundMessage, error) {
	q := s.OutboundMessage().Query().Where(outboundmessage.BroadcastID(batch.BroadcastID)).Order(outboundmessage.ByID())
	if batch.RecipientIDs != nil {
		q.Where(outboundmessage.BroadcastRecipientIDIn(batch.RecipientIDs...))
	}
	if batch.Limit > 0 {
		q.Limit(batch.Limit)
	}
	msgs, err := q.Select(outboundmessage.FieldID, outboundmessage.FieldTracked, outboundmessage.FieldTrackingWithdrawnAt).ForUpdate().All(ctx)
	if err != nil || len(msgs) == 0 {
		return nil, err
	}
	ids := lo.Map(msgs, func(msg *ent.OutboundMessage, _ int) int64 { return msg.ID })
	_, err = s.OutboundMessage().Delete().Where(outboundmessage.IDIn(ids...)).Exec(ctx)
	return msgs, err
}

// TakeExpiredInput names the messages TakeExpired takes: those of Kind created before Cutoff, at
// most Limit of them.
type TakeExpiredInput struct {
	Kind   outboundmessage.Kind
	Cutoff time.Time
	Limit  int
}

// TakeExpired deletes up to in.Limit of the Workspace's messages of in.Kind created before
// in.Cutoff that have left pending, oldest first, and returns them as they were, so the caller
// counts in the same transaction what they made. The rows are locked until the commit, so a late
// stamp waits and finds its message gone rather than slipping past the count.
func (m *Module) TakeExpired(ctx context.Context, s *ent.Scoped, in TakeExpiredInput) ([]*ent.OutboundMessage, error) {
	msgs, err := s.OutboundMessage().Query().
		Where(
			outboundmessage.KindEQ(in.Kind),
			outboundmessage.CreatedAtLT(in.Cutoff),
			outboundmessage.StatusNEQ(outboundmessage.StatusPending),
		).
		Order(outboundmessage.ByCreatedAt()).
		Limit(in.Limit).
		ForUpdate().
		All(ctx)
	if err != nil || len(msgs) == 0 {
		return nil, err
	}
	ids := lo.Map(msgs, func(m *ent.OutboundMessage, _ int) int64 { return m.ID })
	if _, err := s.OutboundMessage().Delete().Where(outboundmessage.IDIn(ids...)).Exec(ctx); err != nil {
		return nil, err
	}
	return msgs, nil
}

// DeleteTestReceipts removes a batch of Test send references past the retention window.
func (m *Module) DeleteTestReceipts(ctx context.Context, s *ent.Scoped, ids []int64) (int, error) {
	return s.TestSendReceipt().Delete().Where(testsendreceipt.IDIn(ids...)).Exec(ctx)
}
