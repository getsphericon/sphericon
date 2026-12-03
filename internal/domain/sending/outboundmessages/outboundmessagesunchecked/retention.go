package outboundmessagesunchecked

import (
	"context"
	"fmt"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/testsendreceipt"
	"github.com/getsphericon/sphericon/ent/withdrawaltombstone"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
)

// The deletes of message retention (ADR 0143), which the use case internal/usecase/messageretention
// runs once the figures the messages made are kept: alone, each would take a report's figures with
// the rows. Each one runs in a transaction (s is bound to it) and goes through prune, which keeps
// the tombstone of a withdrawn message. Each message's tracked links go with it (ON DELETE
// CASCADE).

// TakeOfRecipients deletes the messages of the Broadcast recipients, in the transaction that
// deletes the recipients, so none of them reads as pending without its message, and returns them as
// they were (see take).
func (m *Module) TakeOfRecipients(ctx context.Context, s *ent.Scoped, recipientIDs []int64) ([]*ent.OutboundMessage, error) {
	return take(ctx, s, s.OutboundMessage().Query().Where(outboundmessage.BroadcastRecipientIDIn(recipientIDs...)))
}

// TakeOfBroadcast deletes up to limit of the Broadcast's messages, the ones left once its
// recipients are gone, whose recipient an Erasure had removed, and returns them as they were (see
// take).
func (m *Module) TakeOfBroadcast(ctx context.Context, s *ent.Scoped, broadcastID int64, limit int) ([]*ent.OutboundMessage, error) {
	return take(ctx, s, s.OutboundMessage().Query().Where(outboundmessage.BroadcastID(broadcastID)).Order(outboundmessage.ByID()).Limit(limit))
}

// take deletes the messages q selects through prune and returns their ids and tracking as they
// were, read under a lock that serializes the delete with a withdrawal of their tracking, so the
// caller copies a tracking no withdrawal changes before the commit.
func take(ctx context.Context, s *ent.Scoped, q *ent.OutboundMessageQuery) ([]*ent.OutboundMessage, error) {
	msgs, err := q.Select(outboundmessage.FieldID, outboundmessage.FieldTracked, outboundmessage.FieldTrackingWithdrawnAt).ForUpdate().All(ctx)
	if err != nil || len(msgs) == 0 {
		return nil, err
	}
	if err := prune(ctx, s, msgs); err != nil {
		return nil, err
	}
	return msgs, nil
}

// prune deletes the messages and keeps a WithdrawalTombstone of each whose tracking was withdrawn
// (outboundmessages.TrackingWithdrawn), so a click Event that names it credits no Order once it is
// gone (outboundmessages.LastClick, ADR 0120); the Events stay as they were (ADR 0002). The caller
// read the messages FOR UPDATE in the transaction s is bound to, so no withdrawal commits between
// the read and the delete.
func prune(ctx context.Context, s *ent.Scoped, msgs []*ent.OutboundMessage) error {
	withdrawn := lo.Filter(msgs, func(m *ent.OutboundMessage, _ int) bool { return outboundmessages.TrackingWithdrawn(m) })
	if len(withdrawn) > 0 {
		tombstones := lo.Map(withdrawn, func(m *ent.OutboundMessage, _ int) *ent.WithdrawalTombstoneScopedCreate {
			return s.WithdrawalTombstone().Create().SetOutboundMessageID(m.ID)
		})
		if err := s.WithdrawalTombstone().CreateBulk(tombstones...).Exec(ctx); err != nil {
			return fmt.Errorf("keep the tombstones of the withdrawn messages: %w", err)
		}
	}
	ids := lo.Map(msgs, func(m *ent.OutboundMessage, _ int) int64 { return m.ID })
	_, err := s.OutboundMessage().Delete().Where(outboundmessage.IDIn(ids...)).Exec(ctx)
	return err
}

// Expired selects the messages of the kinds created before cutoff that have left pending: what
// message retention deletes of a kind no Broadcast frees once the window is past.
func Expired(cutoff time.Time, kinds ...outboundmessage.Kind) predicate.OutboundMessage {
	return outboundmessage.And(
		outboundmessage.KindIn(kinds...),
		outboundmessage.CreatedAtLT(cutoff),
		outboundmessage.StatusNEQ(outboundmessage.StatusPending),
	)
}

// TakeExpiredInput names the messages TakeExpired takes: those of Kind Expired before Cutoff, at
// most Limit of them.
type TakeExpiredInput struct {
	Kind   outboundmessage.Kind
	Cutoff time.Time
	Limit  int
}

// TakeExpired deletes up to in.Limit of the Workspace's messages of in.Kind Expired before
// in.Cutoff, oldest first, and returns them as they were, so the caller counts in the same
// transaction what they made. The rows are locked until the commit, so a late stamp waits and finds
// its message gone rather than slipping past the count.
func (m *Module) TakeExpired(ctx context.Context, s *ent.Scoped, in TakeExpiredInput) ([]*ent.OutboundMessage, error) {
	msgs, err := s.OutboundMessage().Query().
		Where(Expired(in.Cutoff, in.Kind)).
		Order(outboundmessage.ByCreatedAt()).
		Limit(in.Limit).
		ForUpdate().
		All(ctx)
	if err != nil || len(msgs) == 0 {
		return nil, err
	}
	if err := prune(ctx, s, msgs); err != nil {
		return nil, err
	}
	return msgs, nil
}

// TestReceiptExpired selects the Test send references left before cutoff: what message retention
// deletes once the window is past.
func TestReceiptExpired(cutoff time.Time) predicate.TestSendReceipt {
	return testsendreceipt.CreatedAtLT(cutoff)
}

// ExpiredTestReceipts lists up to limit of the Workspace's Test send references TestReceiptExpired
// before cutoff, oldest first, for DeleteTestReceipts.
func (m *Module) ExpiredTestReceipts(ctx context.Context, s *ent.Scoped, cutoff time.Time, limit int) ([]int64, error) {
	return s.TestSendReceipt().Query().Where(TestReceiptExpired(cutoff)).
		Order(testsendreceipt.ByCreatedAt()).Limit(limit).IDs(ctx)
}

// DeleteTestReceipts removes a batch of Test send references past the retention window.
func (m *Module) DeleteTestReceipts(ctx context.Context, s *ent.Scoped, ids []int64) (int, error) {
	return s.TestSendReceipt().Delete().Where(testsendreceipt.IDIn(ids...)).Exec(ctx)
}

// TombstonePrune names the WithdrawalTombstones PruneTombstones deletes: those kept before Before,
// Batch of them to a statement.
type TombstonePrune struct {
	Before time.Time
	Batch  int
}

// PruneTombstones deletes the WithdrawalTombstones of every Workspace kept before in.Before and
// returns how many. A tombstone ends with the Events that may name its message (ADR 0019): no click
// of a message is recorded once it is gone, so each was stored before its tombstone. The Event
// retention run (internal/usecase/eventretention) calls it with its own cutoff once its Events are
// pruned, which this module cannot check. It spans every Workspace, so it takes the raw client.
func (m *Module) PruneTombstones(ctx context.Context, client *ent.Client, in TombstonePrune) (int64, error) {
	total, err := drain.Batches(in.Batch, func() (int, error) {
		ids, err := client.WithdrawalTombstone.Query().
			Where(withdrawaltombstone.CreatedAtLT(in.Before)).
			Order(withdrawaltombstone.ByCreatedAt()).
			Limit(in.Batch).
			IDs(ctx)
		if err != nil || len(ids) == 0 {
			return 0, err
		}
		return client.WithdrawalTombstone.Delete().Where(withdrawaltombstone.IDIn(ids...)).Exec(ctx)
	})
	if err != nil {
		return int64(total), fmt.Errorf("prune the withdrawal tombstones: %w", err)
	}
	return int64(total), nil
}
