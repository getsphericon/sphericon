package confirmationrequests

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// PreferenceInput is a checked Preference page link, its normalized target and any proof it gives.
type PreferenceInput struct {
	Link   messagetoken.UnsubLink
	Target linktarget.Unsubscribe
	Proof  destinationproof.Proof
}

// AskFromPreference asks for confirmation for an email Destination that opted out of everything.
// The response is the same when the Destination cannot be reached. A link the external API made
// keeps both caps, as the API's requests do (ADR 0315).
func (m *Module) AskFromPreference(ctx context.Context, s *scoped.Scoped, in PreferenceInput) error {
	target, proof := in.Target, in.Proof
	switch target.Channel {
	case channels.Email:
	case channels.SMS, channels.WhatsApp, channels.Telegram:
		return nil
	}
	if proof.Matches(s.WorkspaceID(), target.Channel, target.Destination) {
		return nil
	}
	_, err := m.optOuts.Get(ctx, s, unsubscribes.Key{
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
	take := m.budget.TakeLinkConfirmation
	if in.Link.Narrowing() {
		take = m.budget.TakeConfirmation
	}
	_, err = m.askByPerson(ctx, s, linktarget.Confirmation{
		WorkspaceID: target.WorkspaceID, Destination: target.Destination, ContactID: holder,
	}, take)
	if errors.Is(err, workspaces.ErrConfirmationEmailRequired) {
		return nil
	}
	return err
}

var errPreferenceReturnUnavailable = validation.InvalidReference("preference page: source not offered", i18n.ErrorsSendingSourceInvalid)

// ReturnFromEverything confirms the current holder's email as they return to its mail.
func (m *Module) ReturnFromEverything(ctx context.Context, s *scoped.Scoped, target linktarget.Unsubscribe, proof destinationproof.Proof) error {
	switch target.Channel {
	case channels.Email:
		return m.contacts.ReturnFromEverything(ctx, s, target.Destination, proof)
	case channels.SMS, channels.WhatsApp, channels.Telegram:
	}
	return errPreferenceReturnUnavailable
}
