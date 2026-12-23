package outboundmessages

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
)

// Lasting report stamps retain the earliest human observation across asynchronous handling
// and retries (ADR 0113). An earlier observation may move a stamp earlier, but never clears it
// or counts a message twice. Machine observations are excluded before work is queued.

// A message whose tracking was withdrawn is stamped no more (ADR 0120): a projection that runs after
// the withdrawal, or waits behind it, finds the withdrawal on the row and stamps nothing.

// stampColumn is one report stamp of an Outbound message: the match of a message without it, the
// match of one stamped later than a time, and its write.
type stampColumn struct {
	unset predicate.OutboundMessage
	later func(time.Time) predicate.OutboundMessage
	set   func(*ent.OutboundMessageScopedUpdate, time.Time) *ent.OutboundMessageScopedUpdate
}

var (
	openedAt       = stampColumn{outboundmessage.OpenedAtIsNil(), outboundmessage.OpenedAtGT, (*ent.OutboundMessageScopedUpdate).SetOpenedAt}
	clickedAt      = stampColumn{outboundmessage.ClickedAtIsNil(), outboundmessage.ClickedAtGT, (*ent.OutboundMessageScopedUpdate).SetClickedAt}
	unsubscribedAt = stampColumn{outboundmessage.UnsubscribedAtIsNil(), outboundmessage.UnsubscribedAtGT, (*ent.OutboundMessageScopedUpdate).SetUnsubscribedAt}
	deliveredAt    = stampColumn{outboundmessage.DeliveredAtIsNil(), outboundmessage.DeliveredAtGT, (*ent.OutboundMessageScopedUpdate).SetDeliveredAt}
	bouncedAt      = stampColumn{outboundmessage.BouncedAtIsNil(), outboundmessage.BouncedAtGT, (*ent.OutboundMessageScopedUpdate).SetBouncedAt}
	hardBouncedAt  = stampColumn{outboundmessage.HardBouncedAtIsNil(), outboundmessage.HardBouncedAtGT, (*ent.OutboundMessageScopedUpdate).SetHardBouncedAt}
	complainedAt   = stampColumn{outboundmessage.ComplainedAtIsNil(), outboundmessage.ComplainedAtGT, (*ent.OutboundMessageScopedUpdate).SetComplainedAt}
)

// stampEarliest writes at to the column of message id that matches where, unless an earlier or
// equal time is there, and reports whether it wrote.
func stampEarliest(ctx context.Context, s *ent.Scoped, id int64, at time.Time, column stampColumn, where ...predicate.OutboundMessage) (bool, error) {
	u := s.OutboundMessage().Update().
		Where(outboundmessage.ID(id)).
		Where(where...).
		Where(outboundmessage.Or(column.unset, column.later(at)))
	n, err := column.set(u, at).Save(ctx)
	return n > 0, err
}

// StampOpened retains the earliest observed human open.
func (m *Module) StampOpened(ctx context.Context, s *ent.Scoped, messageID int64, at time.Time) (bool, error) {
	return stampEarliest(ctx, s, messageID, at, openedAt, outboundmessage.TrackingWithdrawnAtIsNil())
}

// StampClicked retains the earliest observed human click.
func (m *Module) StampClicked(ctx context.Context, s *ent.Scoped, messageID int64, at time.Time) (bool, error) {
	return stampEarliest(ctx, s, messageID, at, clickedAt, outboundmessage.TrackingWithdrawnAtIsNil())
}

// StampUnsubscribed retains the earliest opt-out by a link in the message. Opting out is not
// tracking, so a message whose tracking was withdrawn is stamped as well. It is not gated on the
// message being sent, unlike a Broadcast recipient's (broadcasts.RecordUnsubscribe): the fact names
// a message whose link a person followed, so the message reached them whatever its state says (an
// unconfirmed one, ADR 0245, is handed over and never answered by the provider), and no rule of the
// codebase asks a stamp of the delivery rows (opened_at, clicked_at, the results) to wait for sent.
func (m *Module) StampUnsubscribed(ctx context.Context, s *ent.Scoped, messageID int64, at time.Time) (bool, error) {
	return stampEarliest(ctx, s, messageID, at, unsubscribedAt)
}
