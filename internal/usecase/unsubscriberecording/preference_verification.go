package unsubscriberecording

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
)

const recentPreferenceWindow = 7 * 24 * time.Hour

// verifyPreference reads the authenticated Destination of a link and proves possession if its
// message was sent there within the last seven days, including the boundary.
func (u *UseCase) verifyPreference(ctx context.Context, scope *ent.Scoped, link messagetoken.UnsubLink) (linktarget.Unsubscribe, destinationproof.Proof, error) {
	target := link.Target()
	if target.WorkspaceID != scope.WorkspaceID() {
		return linktarget.Unsubscribe{}, destinationproof.Proof{}, errPreferenceLinkInvalid
	}
	destination, err := unsubscribes.Destination(target.Channel, target.Destination)
	if err != nil {
		return linktarget.Unsubscribe{}, destinationproof.Proof{}, err
	}
	target.Destination = destination
	// The link of the external API proves nothing, whatever message history the address has (ADR
	// 0278): every widening takes the Proof this returns, so none of them can be reached from it.
	if link.Narrowing() {
		return target, destinationproof.Proof{}, nil
	}
	if link.Fresh() {
		return target, destinationproof.IssueFreshDestinationProof(target.WorkspaceID, target.Channel, destination), nil
	}
	if target.OutboundMessageID == 0 {
		return target, destinationproof.Proof{}, nil
	}
	now := u.now()
	recent, err := u.out.SentBetween(ctx, scope, outboundmessages.SentWindow{
		ID: target.OutboundMessageID, Channel: target.Channel, Destination: destination,
		Since: now.Add(-recentPreferenceWindow), Until: now,
	})
	if err != nil || !recent {
		return target, destinationproof.Proof{}, err
	}
	return target, destinationproof.IssueFreshDestinationProof(target.WorkspaceID, target.Channel, destination), nil
}
