package unsubscriberecording

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// requestReturnConfirmation asks as the person who followed an older link to an email
// Destination that opted out of everything. The response says nothing about delivery.
func (u *UseCase) requestReturnConfirmation(ctx context.Context, s *ent.Scoped, link messagetoken.UnsubLink) error {
	target, proof, err := u.verifyPreference(ctx, s, link)
	if err != nil {
		return err
	}
	if err := liveWorkspace(ctx, s); err != nil {
		return err
	}
	switch target.Channel {
	case channels.Email:
	case channels.SMS, channels.Telegram:
		return nil
	}
	if proof.Matches(s.WorkspaceID(), target.Channel, target.Destination) {
		return nil
	}
	_, err = u.unsubs.Get(ctx, s, unsubscribes.Key{
		Channel: target.Channel, Destination: target.Destination, Source: sendingsource.Everything(),
	})
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	holder, err := preferenceContact(ctx, s, target)
	if err != nil || holder == 0 {
		return err
	}
	_, err = u.confirmationRequests.AskByPerson(ctx, s, linktarget.Confirmation{
		WorkspaceID: target.WorkspaceID, Destination: target.Destination, ContactID: holder,
	})
	if errors.Is(err, workspaces.ErrConfirmationEmailRequired) {
		return nil
	}
	return err
}
