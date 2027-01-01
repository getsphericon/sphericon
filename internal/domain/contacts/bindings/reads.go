package bindings

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/binding"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/vocabulary/bindingchannel"
)

// Reads are the reads of a Contact's own Telegram Bindings, which the Contact's sends, Conditions,
// card and inbound messages reach; a Visitor's Binding reaches no Contact (ADR 0171). A read that
// counts a Visitor's Bindings too says so (Chats.DestinationsOf). It holds nothing: every call takes
// the scope it reads in.
type Reads struct{}

// NewReads builds the reads.
func NewReads() *Reads { return &Reads{} }

// OwnTelegramUsers are the Telegram users of the Contact's own Bindings on any bot of the
// Workspace, its Destinations on Telegram, ascending.
func (r *Reads) OwnTelegramUsers(ctx context.Context, s *scoped.Scoped, contactID int64) ([]string, error) {
	return s.Binding().Query().
		Where(binding.ChannelEQ(bindingchannel.Telegram), binding.ContactID(contactID)).
		Unique(true).
		Order(binding.ByDestination()).
		Select(binding.FieldDestination).
		Strings(ctx)
}

// OwnTelegramUsersInOrder are the Telegram users of the Contact's own Bindings, once each, in the
// order the Bindings were made.
func (r *Reads) OwnTelegramUsersInOrder(ctx context.Context, s *scoped.Scoped, contactID int64) ([]string, error) {
	users, err := s.Binding().Query().
		Where(binding.ChannelEQ(bindingchannel.Telegram), binding.ContactID(contactID)).
		Order(binding.ByID()).
		Select(binding.FieldDestination).
		Strings(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Uniq(users), nil
}

// OwnTelegramUsersOf is OwnTelegramUsers of each of contactIDs, in one read; a Contact with none
// has no entry.
func (r *Reads) OwnTelegramUsersOf(ctx context.Context, s *scoped.Scoped, contactIDs []int64) (map[int64][]string, error) {
	if len(contactIDs) == 0 {
		return nil, nil
	}
	var rows []struct {
		ContactID   int64  `sql:"contact_id"`
		Destination string `sql:"destination"`
	}
	err := s.Binding().Query().
		Where(binding.ChannelEQ(bindingchannel.Telegram), binding.ContactIDIn(contactIDs...)).
		Unique(true).
		Order(binding.ByContactID(), binding.ByDestination()).
		Select(binding.FieldContactID, binding.FieldDestination).
		Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	out := map[int64][]string{}
	for _, row := range rows {
		out[row.ContactID] = append(out[row.ContactID], row.Destination)
	}
	return out, nil
}

// TelegramUserContacts are the Contacts a Telegram user is Bound to on any bot of the Workspace by
// their own Bindings, in the order the Bindings were made: the first is the one Contact an Event of
// the user names.
func (r *Reads) TelegramUserContacts(ctx context.Context, s *scoped.Scoped, user string) ([]int64, error) {
	var ids []int64
	if err := telegramUserBindings(s, user).Select(binding.FieldContactID).Scan(ctx, &ids); err != nil {
		return nil, err
	}
	return lo.Uniq(ids), nil
}

// TelegramRecipient reads the oldest Binding of a Contact for user, optionally limited to one bot.
// It returns nil if the Destination has no Contact on the selected bots.
func (r *Reads) TelegramRecipient(ctx context.Context, s *scoped.Scoped, user string, integrationID int64) (*ent.Binding, error) {
	q := telegramUserBindings(s, user)
	if integrationID != 0 {
		q.Where(binding.IntegrationID(integrationID))
	}
	row, err := q.First(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return row, err
}

// telegramUserBindings queries the Bindings of a Telegram user to Contacts, on any bot of the
// Workspace, the oldest first.
func telegramUserBindings(s *scoped.Scoped, user string) *ent.BindingQuery {
	return s.Binding().Query().
		Where(binding.ChannelEQ(bindingchannel.Telegram), binding.Destination(user), binding.ContactIDNotNil()).
		Order(binding.ByBoundAt(), binding.ByID())
}
