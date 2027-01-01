// Package domaincheck reads Sending domains without depending on the Integrations
// that the domain's envelope settings use.
package domaincheck

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/sendingdomain"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// Verified selects the Sending domains verified now.
func Verified() predicate.SendingDomain {
	return sendingdomain.And(sendingdomain.VerifiedAtNotNil(), sendingdomain.VerificationLostAtIsNil())
}

// Check reads the domain covering a From address.
type Check struct{}

// New builds a Sending domain check.
func New() *Check { return &Check{} }

// HasFrom reports whether a kept, verified Sending domain covers from.
func (c *Check) HasFrom(ctx context.Context, s *scoped.Scoped, from emailaddress.Address) (bool, error) {
	domain := from.Domain()
	if domain == "" {
		return false, nil
	}
	return s.SendingDomain().Query().Where(sendingdomain.Domain(domain), Verified()).Exist(ctx)
}

// UnverifiedFromError names the address and the sender whose domain needs verification.
type UnverifiedFromError struct {
	Address       string
	SendingDomain string
	Integration   string
}

func (e *UnverifiedFromError) Error() string {
	return fmt.Sprintf("the from %s is on no verified sending domain", e.Address)
}

// RequireFrom checks a write moving Live use under the lock that also guards deletion (ADR 0140).
func (c *Check) RequireFrom(ctx context.Context, l *scoped.WorkspaceLocked, from emailaddress.Address, integration string) error {
	return c.ReviewFrom(ctx, l.Scope(), from, integration)
}

// ReviewFrom previews the same refusal for a read-only review.
func (c *Check) ReviewFrom(ctx context.Context, s *scoped.Scoped, from emailaddress.Address, integration string) error {
	ok, err := c.HasFrom(ctx, s, from)
	if err != nil || ok {
		return err
	}
	return &UnverifiedFromError{Address: from.String(), SendingDomain: from.Domain(), Integration: integration}
}
