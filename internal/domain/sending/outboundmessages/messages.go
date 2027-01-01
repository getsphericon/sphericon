package outboundmessages

import (
	"context"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
)

// Messages is the record of the Workspace's Outbound messages after Outbound send made them: finding
// them, what the Provider and the recipient reported of them, and the clicks that earn a credit. It
// sends nothing and depends on nothing but the scope of each call, so what only reads or stamps
// messages holds it and not the Module, which sends.
type Messages struct{}

// NewMessages builds the record of the Outbound messages.
func NewMessages() *Messages { return &Messages{} }

// Message is the Outbound message id of the Workspace of s, whatever asked for it, as it stands now:
// its status moves as the provider reports on it. A message of another Workspace is ErrMessageNotFound.
func (m *Messages) Message(ctx context.Context, s *scoped.Scoped, id int64) (*ent.OutboundMessage, error) {
	msg, err := s.OutboundMessage().Get(ctx, id)
	return msg, db.NotFoundAs(err, ErrMessageNotFound)
}

// ForContact returns one page of the Outbound messages of a Contact, most recent first, whatever
// asked for them and however they ended. ErrContactNotFound when the Workspace has no such Contact.
func (m *Messages) ForContact(ctx context.Context, s *scoped.Scoped, contactID int64, p pagination.Params) (pagination.Page[*ent.OutboundMessage], error) {
	if _, err := s.Contact().Get(ctx, contactID); err != nil {
		return pagination.Page[*ent.OutboundMessage]{}, db.NotFoundAs(err, ErrContactNotFound)
	}
	return pagination.List(ctx, p, s.OutboundMessage().Query().
		Where(outboundmessage.ContactID(contactID)).
		Order(ent.Desc(outboundmessage.FieldID)))
}

// ListFilter narrows the list of the Workspace's messages; the zero value keeps them all.
type ListFilter struct {
	// Search keeps the messages whose destination contains it, ignoring case.
	Search string
	// ContactID keeps the messages for the one Contact.
	ContactID *int64
	// BroadcastID and AutomationID keep the messages of the one Broadcast or Automation.
	BroadcastID, AutomationID *int64
	// Kinds keeps the messages of these kinds, Channels the ones on these Channels and
	// DeliveryStates the ones in one of these states now (DeliveryStateOf). An empty one keeps
	// every message.
	Kinds          []messagekind.Kind
	Channels       []channels.Channel
	DeliveryStates []DeliveryState
	// CreatedAfter and CreatedBefore keep the messages first claimed (claimed_at, a Message's public
	// createdAt) from the one moment up to, and not including, the other: a zero one is unbounded.
	CreatedAfter, CreatedBefore time.Time
}

// where is the filter as the predicates a message query takes.
func (f ListFilter) where() []predicate.OutboundMessage {
	var out []predicate.OutboundMessage
	if f.Search != "" {
		out = append(out, outboundmessage.DestinationContainsFold(f.Search))
	}
	if f.ContactID != nil {
		out = append(out, outboundmessage.ContactID(*f.ContactID))
	}
	if f.BroadcastID != nil {
		out = append(out, outboundmessage.BroadcastID(*f.BroadcastID))
	}
	if f.AutomationID != nil {
		out = append(out, outboundmessage.AutomationID(*f.AutomationID))
	}
	if len(f.Kinds) > 0 {
		out = append(out, outboundmessage.KindIn(f.Kinds...))
	}
	if len(f.Channels) > 0 {
		out = append(out, outboundmessage.ChannelIn(f.Channels...))
	}
	if len(f.DeliveryStates) > 0 {
		out = append(out, outboundmessage.Or(lo.Map(f.DeliveryStates, func(state DeliveryState, _ int) predicate.OutboundMessage {
			return inDeliveryState(state)
		})...))
	}
	if !f.CreatedAfter.IsZero() {
		out = append(out, outboundmessage.ClaimedAtGTE(f.CreatedAfter))
	}
	if !f.CreatedBefore.IsZero() {
		out = append(out, outboundmessage.ClaimedAtLT(f.CreatedBefore))
	}
	return out
}

// List returns one page of the Workspace's Outbound messages, most recent first, whatever asked for
// them and however they ended, narrowed by f.
func (m *Messages) List(ctx context.Context, s *scoped.Scoped, p pagination.Params, f ListFilter) (pagination.Page[*ent.OutboundMessage], error) {
	return pagination.List(ctx, p, s.OutboundMessage().Query().Where(f.where()...).Order(ent.Desc(outboundmessage.FieldID)))
}
