package unsubscriberecording

import (
	"context"
	"errors"
	"fmt"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// verifyPreference reads the authenticated Destination of a link and proves possession if its
// message was sent there recently (outboundmessages.PreferenceProof).
func (u *PreferencePage) verifyPreference(ctx context.Context, scope *scoped.Scoped, link messagetoken.UnsubLink) (linktarget.Unsubscribe, destinationproof.Proof, error) {
	target := link.Target()
	if err := target.RequireWorkspace(scope.WorkspaceID()); err != nil {
		return linktarget.Unsubscribe{}, destinationproof.Proof{}, err
	}
	destination, err := unsubscribes.Destination(target.Channel, target.Destination)
	if err != nil {
		return linktarget.Unsubscribe{}, destinationproof.Proof{}, err
	}
	target.Destination = destination
	proof, err := u.out.PreferenceProof(ctx, scope, link, destination)
	return target, proof, err
}

var errInvalidPreferenceLink = validation.InvalidReference("preference page: invalid link", i18n.ErrorsTrackingLinkInvalid)

func preferenceRefusal(err error) error {
	if errors.Is(err, linktarget.ErrInvalidPreference) {
		return fmt.Errorf("%w: %w", errInvalidPreferenceLink, err)
	}
	return err
}
