package bindings

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/binding"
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
func (r *Reads) OwnTelegramUsers(ctx context.Context, s *ent.Scoped, contactID int64) ([]string, error) {
	return s.Binding().Query().
		Where(binding.ChannelEQ(binding.ChannelTelegram), binding.ContactID(contactID)).
		Unique(true).
		Order(binding.ByDestination()).
		Select(binding.FieldDestination).
		Strings(ctx)
}

// TelegramUserContacts are the Contacts a Telegram user is Bound to on any bot of the Workspace by
// their own Bindings, in the order the Bindings were made: the first is the one Contact an Event of
// the user names.
func (r *Reads) TelegramUserContacts(ctx context.Context, s *ent.Scoped, user string) ([]int64, error) {
	rows, err := s.Binding().Query().
		Where(binding.ChannelEQ(binding.ChannelTelegram), binding.Destination(user), binding.ContactIDNotNil()).
		Order(binding.ByBoundAt(), binding.ByID()).
		All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Uniq(lo.Map(rows, func(b *ent.Binding, _ int) int64 { return lo.FromPtr(b.ContactID) })), nil
}
