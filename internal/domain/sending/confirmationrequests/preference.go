package confirmationrequests

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// AskFromPreference asks for confirmation for an email Destination that opted out of everything.
// The response is the same when the Destination cannot be reached.
func (m *Module) AskFromPreference(ctx context.Context, s *ent.Scoped, target linktarget.Unsubscribe, proof destinationproof.Proof) error {
	switch target.Channel {
	case channels.Email:
	case channels.SMS, channels.Telegram:
		return nil
	}
	if proof.Matches(s.WorkspaceID(), target.Channel, target.Destination) {
		return nil
	}
	optOuts := unsubscribes.New(m.bus)
	_, err := optOuts.Get(ctx, s, unsubscribes.Key{
		Channel: target.Channel, Destination: target.Destination, Source: sendingsource.Everything(),
	})
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	holder, err := unsubscribes.NewPreferenceHolders().PreferenceContact(ctx, s, target)
	if err != nil || holder == 0 {
		return err
	}
	_, err = m.AskByPerson(ctx, s, linktarget.Confirmation{
		WorkspaceID: target.WorkspaceID, Destination: target.Destination, ContactID: holder,
	})
	if errors.Is(err, workspaces.ErrConfirmationEmailRequired) {
		return nil
	}
	return err
}

var errPreferenceReturnUnavailable = validation.InvalidReference("preference page: source not offered", i18n.ErrorsSendingSourceInvalid)

// ReturnFromEverything confirms the current holder's email as they return to its mail.
func (m *Module) ReturnFromEverything(ctx context.Context, s *ent.Scoped, target linktarget.Unsubscribe, proof destinationproof.Proof) error {
	switch target.Channel {
	case channels.Email:
		return m.confirmations.ReturnFromEverything(ctx, s, target.Destination, proof)
	case channels.SMS, channels.Telegram:
	}
	return errPreferenceReturnUnavailable
}
