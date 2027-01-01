package outboundmessages

import (
	"context"
	"fmt"

	"entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/sqljson"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// The withdrawal of a message's tracking (ADR 0120): a refusal of its Destination, or the
// Workspace's default turned to `dont_track`, records on the message when its tracking was
// withdrawn (outboundmessagesunchecked.Module.WithdrawTracking, which only a use case runs: whether
// the refusal stands or the default was turned is the use case's to know). The message is not
// tracked from then on (IsTracked), and nothing gives it its tracking back. A withdrawal takes the rows of the messages it reaches for their update, so a hit on one
// (whose recorder reads the message FOR SHARE in its publish's transaction) either commits its
// Event first, which a refusal then deletes, or waits and finds the message withdrawn; a stamp's
// projection that waits finds the withdrawal on the row and stamps nothing (stampOpened).

// OfDestination is the messages sent, or being sent, to destination on channel, as the message
// stores it: the form a Destination's Engagement tracking consent is stored in. A message rendered
// once for several Destinations (a Telegram message to a Contact's chats) is of each of them.
func OfDestination(channel channels.Channel, destination string) predicate.OutboundMessage {
	return outboundmessage.And(outboundmessage.ChannelEQ(channel), outboundmessage.Or(
		outboundmessage.Destination(destination),
		predicate.OutboundMessage(func(s *sql.Selector) {
			s.Where(sqljson.ValueContains(outboundmessage.FieldDestinations, destination))
		}),
	))
}

// ForgetEngagement clears the opened and clicked stamps of the messages ids names whose tracking was
// withdrawn: what a refusal deletes of them (ADR 0120). A message still tracked keeps its stamps,
// so a call on the wrong messages takes nothing.
func (m *Messages) ForgetEngagement(ctx context.Context, s *scoped.Scoped, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := s.OutboundMessage().Update().
		Where(
			outboundmessage.IDIn(ids...), outboundmessage.TrackingWithdrawnAtNotNil(),
			outboundmessage.Or(outboundmessage.OpenedAtNotNil(), outboundmessage.ClickedAtNotNil()),
		).
		ClearOpenedAt().
		ClearClickedAt().
		Save(ctx)
	if err != nil {
		return fmt.Errorf("outbound: forget the engagement of withdrawn messages: %w", err)
	}
	return nil
}
