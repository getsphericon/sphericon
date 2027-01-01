package unsubscribes

import (
	"context"
	"fmt"
	"slices"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// PreferenceHolders resolves the Contact to name for a signed opt-out link.
type PreferenceHolders struct{}

// NewPreferenceHolders builds the holder reader for operations on a signed opt-out link.
func NewPreferenceHolders() *PreferenceHolders { return &PreferenceHolders{} }

// PreferenceContact resolves the current Contact for a verified opt-out link.
func (m *PreferenceHolders) PreferenceContact(ctx context.Context, s *scoped.Scoped, target linktarget.Unsubscribe) (int64, error) {
	switch target.Channel {
	case channels.WhatsApp:
		holder, err := contactlock.New().Holder(ctx, s, target.Channel, target.Destination)
		if err != nil || holder == nil {
			return 0, err
		}
		return holder.ID, nil
	case channels.SMS:
		// The SMS observer resolves the current holder and uses this ID as message attribution.
		return target.ContactID, nil
	case channels.Telegram:
		ids, err := bindings.NewReads().TelegramUserContacts(ctx, s, target.Destination)
		if err != nil || len(ids) == 0 {
			return 0, err
		}
		if slices.Contains(ids, target.ContactID) {
			return target.ContactID, nil
		}
		return ids[0], nil
	case channels.Email:
		holder, err := contactlock.New().Reference(ctx, s, contact.EmailEQ(emailaddress.Address(target.Destination)))
		if ent.IsNotFound(err) {
			return 0, nil
		}
		if err != nil {
			return 0, fmt.Errorf("look up the preference opt-out's email holder: %w", err)
		}
		return holder.ID, nil
	}
	return 0, nil
}
