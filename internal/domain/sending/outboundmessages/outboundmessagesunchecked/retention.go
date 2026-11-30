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

// DeleteOfRecipients deletes the messages of the Broadcast recipients, in the transaction that
// deletes the recipients, so none of them reads as pending without its message.
func (m *Module) DeleteOfRecipients(ctx context.Context, s *ent.Scoped, recipientIDs []int64) (int, error) {
	return s.OutboundMessage().Delete().Where(outboundmessage.BroadcastRecipientIDIn(recipientIDs...)).Exec(ctx)
}

// DeleteOfBroadcast deletes up to limit of the Broadcast's messages and returns how many: the ones
// left once its recipients are gone, whose recipient an Erasure had removed.
func (m *Module) DeleteOfBroadcast(ctx context.Context, s *ent.Scoped, broadcastID int64, limit int) (int, error) {
	ids, err := s.OutboundMessage().Query().
		Where(outboundmessage.BroadcastID(broadcastID)).
		Limit(limit).
		IDs(ctx)
	if err != nil || len(ids) == 0 {
		return 0, err
	}
	return s.OutboundMessage().Delete().Where(outboundmessage.IDIn(ids...)).Exec(ctx)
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
