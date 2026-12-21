package contacts

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

var errPreferenceChannelInvalid = validation.InvalidReference("preference page: invalid link", i18n.ErrorsTrackingLinkInvalid)

// DestinationReads looks up the current holders of a Destination in its Workspace.
type DestinationReads struct{}

// NewDestinationReads builds the stateless Contact holder reader.
func NewDestinationReads() *DestinationReads { return &DestinationReads{} }

// holdsEmail reports whether a Contact in the Workspace currently holds the address.
func (m *DestinationReads) holdsEmail(ctx context.Context, s *ent.Scoped, address emailaddress.Address) (bool, error) {
	found, err := s.Contact().Query().Where(contact.EmailEQ(address)).Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("look up the contact's email: %w", err)
	}
	return found, nil
}

// holdsPhone reports whether a Contact in the Workspace currently holds the number.
func (m *DestinationReads) holdsPhone(ctx context.Context, s *ent.Scoped, number string) (bool, error) {
	found, err := s.Contact().Query().Where(contact.PhoneEQ(number)).Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("look up the contact's phone: %w", err)
	}
	return found, nil
}

// Holds reports whether any Contact in the Workspace holds the named Destination.
func (m *DestinationReads) Holds(ctx context.Context, s *ent.Scoped, target linktarget.Unsubscribe) (bool, error) {
	switch target.Channel {
	case channels.Email:
		return m.holdsEmail(ctx, s, emailaddress.Address(target.Destination))
	case channels.SMS:
		return m.holdsPhone(ctx, s, target.Destination)
	case channels.Telegram:
		ids, err := bindings.NewReads().TelegramUserContacts(ctx, s, target.Destination)
		return len(ids) > 0, err
	}
	return false, errPreferenceChannelInvalid
}
