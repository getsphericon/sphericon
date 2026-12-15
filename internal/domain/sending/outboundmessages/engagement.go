package outboundmessages

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
)

// Lasting report stamps retain the earliest human observation across asynchronous handling
// and retries (ADR 0113). An earlier observation may move a stamp earlier, but never clears it
// or counts a message twice. Machine observations are excluded before work is queued.

// A message whose tracking was withdrawn is stamped no more (ADR 0120): a projection that runs after
// the withdrawal, or waits behind it, finds the withdrawal on the row and stamps nothing.

// StampOpened retains the earliest observed human open.
func (m *Module) StampOpened(ctx context.Context, s *ent.Scoped, messageID int64, at time.Time) (bool, error) {
	n, err := s.OutboundMessage().Update().
		Where(outboundmessage.ID(messageID), outboundmessage.TrackingWithdrawnAtIsNil(), outboundmessage.Or(outboundmessage.OpenedAtIsNil(), outboundmessage.OpenedAtGT(at))).
		SetOpenedAt(at).
		Save(ctx)
	return n > 0, err
}

// StampClicked retains the earliest observed human click.
func (m *Module) StampClicked(ctx context.Context, s *ent.Scoped, messageID int64, at time.Time) (bool, error) {
	n, err := s.OutboundMessage().Update().
		Where(outboundmessage.ID(messageID), outboundmessage.TrackingWithdrawnAtIsNil(), outboundmessage.Or(outboundmessage.ClickedAtIsNil(), outboundmessage.ClickedAtGT(at))).
		SetClickedAt(at).
		Save(ctx)
	return n > 0, err
}

// StampUnsubscribed retains the earliest opt-out by a link in the message. Opting out is not
// tracking, so a message whose tracking was withdrawn is stamped as well. It is not gated on the
// message being sent, unlike a Broadcast recipient's (broadcasts.RecordUnsubscribe): the fact names
// a message whose link a person followed, so the message reached them whatever its state says (an
// unconfirmed one, ADR 0245, is handed over and never answered by the provider), and no rule of the
// codebase asks a stamp of the delivery rows (opened_at, clicked_at, the results) to wait for sent.
func (m *Module) StampUnsubscribed(ctx context.Context, s *ent.Scoped, messageID int64, at time.Time) (bool, error) {
	n, err := s.OutboundMessage().Update().
		Where(outboundmessage.ID(messageID), outboundmessage.Or(outboundmessage.UnsubscribedAtIsNil(), outboundmessage.UnsubscribedAtGT(at))).
		SetUnsubscribedAt(at).
		Save(ctx)
	return n > 0, err
}
