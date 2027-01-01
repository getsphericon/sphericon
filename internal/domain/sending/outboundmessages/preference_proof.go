package outboundmessages

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
)

// RecentPreferenceWindow is how long after a message was sent to a Destination its Preference page
// link proves possession of that Destination, the boundary included.
const RecentPreferenceWindow = 7 * 24 * time.Hour

// PreferenceProof is the proof of possession of destination, the Destination of link in its stored
// form, that a Preference page link gives now (the module's clock). A fresh link proves it. A link of the external API
// proves nothing, whatever message history the address has (ADR 0278): every widening takes the
// Proof this returns, so none of them can be reached from it. Any other link proves it when its
// message was sent to destination within RecentPreferenceWindow. No proof is the zero Proof.
func (m *Module) PreferenceProof(ctx context.Context, s *scoped.Scoped, link messagetoken.UnsubLink, destination string) (destinationproof.Proof, error) {
	now := m.now()
	target := link.Target()
	if link.Narrowing() {
		return destinationproof.Proof{}, nil
	}
	if link.Fresh() {
		return destinationproof.IssueFreshDestinationProof(target.WorkspaceID, target.Channel, destination, target.Captured), nil
	}
	if target.OutboundMessageID == 0 {
		return destinationproof.Proof{}, nil
	}
	recent, err := sentBetween(ctx, s, sentWindow{
		ID: target.OutboundMessageID, Channel: target.Channel, Destination: destination,
		Since: now.Add(-RecentPreferenceWindow), Until: now,
	})
	if err != nil || !recent {
		return destinationproof.Proof{}, err
	}
	return destinationproof.IssueFreshDestinationProof(target.WorkspaceID, target.Channel, destination, target.Captured), nil
}
