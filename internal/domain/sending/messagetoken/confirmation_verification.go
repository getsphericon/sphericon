package messagetoken

import (
	"github.com/getsphericon/sphericon/internal/kernel/destinationproof"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// VerifyConfirmation verifies an unexpired link and proves possession of its email address.
func (t *Tracker) VerifyConfirmation(token string) (linktarget.Confirmation, destinationproof.Proof, error) {
	target, err := t.DecodeConfirm(token)
	if err != nil {
		return linktarget.Confirmation{}, destinationproof.Proof{}, err
	}
	address, err := emailaddress.Parse(target.Destination)
	if err != nil {
		return linktarget.Confirmation{}, destinationproof.Proof{}, ErrLinkInvalid.With(i18n.Raw("invalid dest claim"))
	}
	target.Destination = address.String()
	return target, destinationproof.IssueFreshDestinationProof(target.WorkspaceID, channels.Email, target.Destination, target.Captured), nil
}
