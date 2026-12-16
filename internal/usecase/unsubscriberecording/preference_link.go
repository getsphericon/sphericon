package unsubscriberecording

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// PreferenceLink is the link a customer's server hands to a person signed in to its product, and
// when it stops opening the page.
type PreferenceLink struct {
	URL       string
	ExpiresAt time.Time
}

// NarrowingPreferenceLink makes the link of ADR 0278 for an email address, refused as a destination
// of the opt-outs is. It names the address whether or not a Contact holds it, so the answer says
// nothing about who the Workspace knows.
func (u *UseCase) NarrowingPreferenceLink(ctx context.Context, s *ent.Scoped, raw string) (PreferenceLink, error) {
	destination, err := unsubscribes.Destination(channels.Email, raw)
	if err != nil {
		return PreferenceLink{}, err
	}
	url, expiresAt, err := u.out.NarrowingLink(ctx, s, emailaddress.Address(destination))
	return PreferenceLink{URL: url, ExpiresAt: expiresAt}, err
}
