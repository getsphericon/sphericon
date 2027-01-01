package integrations

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	account "github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// Routes selects the Integration that work in a Workspace names or defaults to.
type Routes struct{}

// NewRoutes builds the reader of a Workspace's Integration routes.
func NewRoutes() *Routes { return &Routes{} }

// Kept reports whether the Workspace has a kept Integration with the id: new work
// may name it. An archived one leaves new work (ADR 0049), though work already naming it keeps
// it as history, and one of another Workspace is not there. It says nothing of whether the
// Integration can send: the Send route of outbound decides that, for a send and for the moments
// that arm one (an Automation's Publish, a Broadcast's Schedule).
func (r *Routes) Kept(ctx context.Context, s *scoped.Scoped, id int64) (bool, error) {
	return s.Integration().Query().Where(integration.ID(id)).Exist(ctx)
}

// KeptOn reports whether the Workspace has a kept Integration with the id on channel:
// work on that Channel may name it (Kept), and work on another Channel never does
// (ADR 0074). Like Kept it says nothing of whether the Integration can send.
func (r *Routes) KeptOn(ctx context.Context, s *scoped.Scoped, channel channels.Channel, id int64) (bool, error) {
	return s.Integration().Query().
		Where(integration.ID(id), integration.ChannelEQ(channel)).
		Exist(ctx)
}

// HasOn reports whether the Workspace has any kept Integration on channel, enabled or
// not: whether work on that Channel has anything it could ever send through.
func (r *Routes) HasOn(ctx context.Context, s *scoped.Scoped, channel channels.Channel) (bool, error) {
	return s.Integration().Query().Where(integration.ChannelEQ(channel)).Exist(ctx)
}

// ForSend returns the enabled Integration of channel that a send on that Channel goes through
// (Through): the one named by id, or the Channel's default when id is nil. A disabled one is
// messaging.ErrNoProvider, never the default in its place. A send asks the Send route of outbound
// (outboundmessages.Module.Route), which reads it, never this directly.
func (r *Routes) ForSend(ctx context.Context, s *scoped.Scoped, channel channels.Channel, id *int64) (*ent.Integration, error) {
	return r.forSend(ctx, s, channel, id, false)
}

// ForSendLocked keeps the selected Integration stable through the hand-over transaction.
func (r *Routes) ForSendLocked(ctx context.Context, s *scoped.Scoped, channel channels.Channel, id *int64) (*ent.Integration, error) {
	return r.forSend(ctx, s, channel, id, true)
}

func (r *Routes) forSend(ctx context.Context, s *scoped.Scoped, channel channels.Channel, id *int64, lock bool) (*ent.Integration, error) {
	row, err := r.through(ctx, s, channel, id, lock)
	if err != nil {
		return nil, err
	}
	if !row.Enabled {
		return nil, messaging.ErrNoProvider
	}
	if row.ConnectionID != nil {
		q := s.Connection().Query().Where(account.ID(*row.ConnectionID), account.Paused(false))
		if lock {
			q.ForShare()
		}
		// With the account's Provider limit and standing (ADR 0327), which pace the send, hold it or let it
		// through, and its name, which a warning of the limit names it by.
		connectionRow, err := q.Select(account.FieldID, account.FieldName, account.FieldManaged, account.FieldMaxPerSecond, account.FieldMaxPerDay).WithProviderState().Only(ctx)
		if ent.IsNotFound(err) {
			return nil, messaging.ErrNoProvider
		} else if err != nil {
			return nil, err
		}
		row.Edges.Connection = connectionRow
	}
	return row, nil
}

// CanSend is ForSend's rule for an Integration already read with its Connection (ExternalSenders, All):
// whether a send that names it goes through it. A read of many senders asks it in place of a ForSend
// for each.
func CanSend(row *ent.Integration) bool {
	if row.DiscardedAt != nil || !row.Enabled {
		return false
	}
	if row.ConnectionID == nil {
		return true
	}
	connection := row.Edges.Connection
	return connection != nil && connection.DiscardedAt == nil && !connection.Paused
}

// Through is the Integration of channel that work on that Channel naming id goes through, enabled
// or not: the one named by id, or the Channel's default when id is nil. A named Integration that is
// discarded or of another Channel is messaging.ErrNoProvider, never the default in its place: no send goes
// through another Channel's Integration (ADR 0079). It is the one answer both a send (ForSend)
// and the Live use of an Integration or a Sending domain (ADR 0099) read: a disabled Integration
// still carries the work that names it once it is enabled again.
func (r *Routes) Through(ctx context.Context, s *scoped.Scoped, channel channels.Channel, id *int64) (*ent.Integration, error) {
	return r.through(ctx, s, channel, id, false)
}

func (r *Routes) through(ctx context.Context, s *scoped.Scoped, channel channels.Channel, id *int64, lock bool) (*ent.Integration, error) {
	which := integration.IsDefault(true)
	if id != nil {
		which = integration.ID(*id)
	}
	q := s.Integration().Query().Where(integration.ChannelEQ(channel), which).WithProviderState()
	if lock {
		q.ForShare()
	}
	row, err := q.Only(ctx)
	if ent.IsNotFound(err) {
		return nil, messaging.ErrNoProvider
	}
	return row, err
}

// Throughs answers Through once per Channel and named Integration, for a read that routes many
// sends at once (the Live use of a Workspace, ADR 0099).
type Throughs struct {
	s    *scoped.Scoped
	seen map[throughKey]*ent.Integration
}

type throughKey struct {
	ch channels.Channel
	id int64
}

// NewThroughs answers Through over s.
func NewThroughs(s *scoped.Scoped) *Throughs {
	return &Throughs{s: s, seen: map[throughKey]*ent.Integration{}}
}

// Of is Through of the Channel and the Integration id names, nil when the send goes through none
// (messaging.ErrNoProvider): it names one that is gone or of another Channel, or names none while its Channel
// has no default.
func (t *Throughs) Of(ctx context.Context, ch channels.Channel, id *int64) (*ent.Integration, error) {
	key := throughKey{ch: ch}
	if id != nil {
		key.id = *id
	}
	if integ, seen := t.seen[key]; seen {
		return integ, nil
	}
	integ, err := NewRoutes().Through(ctx, t.s, ch, id)
	if err != nil && !errors.Is(err, messaging.ErrNoProvider) {
		return nil, err
	}
	t.seen[key] = integ
	return integ, nil
}

// AudienceIntegrationID selects the Telegram bot whose Bindings a Broadcast reaches. Other
// Channels address Contacts directly. Without an enabled bot no Binding can match.
func (r *Routes) AudienceIntegrationID(ctx context.Context, s *scoped.Scoped, ch channels.Channel, id *int64) (int64, error) {
	switch ch {
	case channels.Telegram:
		row, err := r.ForSend(ctx, s, ch, id)
		if errors.Is(err, messaging.ErrNoProvider) {
			return 0, nil
		}
		if err != nil {
			return 0, err
		}
		return row.ID, nil
	case channels.Email, channels.SMS, channels.WhatsApp: // These Channels use their Contact's address or number.
	}
	return 0, nil
}
