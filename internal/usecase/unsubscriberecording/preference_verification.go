package unsubscriberecording

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
)

// verifyPreference reads the authenticated Destination of a link and proves possession if its
// message was sent there recently (outboundmessages.PreferenceProof).
func (u *UseCase) verifyPreference(ctx context.Context, scope *ent.Scoped, link messagetoken.UnsubLink) (linktarget.Unsubscribe, destinationproof.Proof, error) {
	target := link.Target()
	if target.WorkspaceID != scope.WorkspaceID() {
		return linktarget.Unsubscribe{}, destinationproof.Proof{}, destinationproof.ErrPreferenceLinkInvalid
	}
	destination, err := unsubscribes.Destination(target.Channel, target.Destination)
	if err != nil {
		return linktarget.Unsubscribe{}, destinationproof.Proof{}, err
	}
	target.Destination = destination
	proof, err := u.out.PreferenceProof(ctx, scope, link, destination)
	return target, proof, err
}
