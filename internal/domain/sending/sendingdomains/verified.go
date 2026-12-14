package sendingdomains

import (
	"context"
	"fmt"

	"github.com/wneessen/go-mail"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/sendingdomain"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// Verified selects the Sending domains that are verified now: the query form of IsVerified.
func Verified() predicate.SendingDomain {
	return sendingdomain.And(sendingdomain.VerifiedAtNotNil(), sendingdomain.VerificationLostAtIsNil())
}

// IsVerified reports whether the row is verified now: the row form of Verified.
func IsVerified(d *ent.SendingDomain) bool {
	return d != nil && d.VerifiedAt != nil && d.VerificationLostAt == nil
}

// Verification reads the verified Sending domains of a Workspace.
type Verification struct{}

// NewVerification builds the verification reader.
func NewVerification() *Verification { return &Verification{} }

// HasFrom reports whether the From address belongs to a verified Sending domain in the Workspace.
func (*Verification) HasFrom(ctx context.Context, s *ent.Scoped, from emailaddress.Address) (bool, error) {
	domain := from.Domain()
	if domain == "" {
		return false, nil
	}
	return s.SendingDomain().Query().
		Where(
			sendingdomain.Domain(domain),
			Verified(),
		).
		Exist(ctx)
}

// DKIMKey opens the key of the Workspace's verified Sending domain matching the From address
// exactly. A From without a verified domain has no key.
func (m *Module) DKIMKey(ctx context.Context, s *ent.Scoped, from emailaddress.Address) (*messaging.DKIMKey, error) {
	row, err := verifiedRow(ctx, s, from)
	if err != nil || row == nil {
		return nil, err
	}
	domain := row.Domain

	privPEM, err := m.cipher.Decrypt(row.DkimPrivateKeyEncrypted)
	if err != nil {
		return nil, fmt.Errorf("sendingdomains: decrypt dkim key for %s: %w", domain, err)
	}
	key, err := mail.PrivKeyFromPEM(privPEM)
	if err != nil {
		return nil, fmt.Errorf("sendingdomains: parse dkim key for %s: %w", domain, err)
	}
	return &messaging.DKIMKey{Domain: row.Domain, Selector: row.DkimSelector, Signer: key}, nil
}

// verifiedRow is the Workspace's verified Sending domain matching the From address exactly, nil
// when the From has none.
func verifiedRow(ctx context.Context, s *ent.Scoped, from emailaddress.Address) (*ent.SendingDomain, error) {
	domain := from.Domain()
	if domain == "" {
		return nil, nil
	}
	row, err := s.SendingDomain().Query().
		Where(
			sendingdomain.Domain(domain),
			Verified(),
		).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return row, err
}

// DefaultReplyTo is the default Reply-To of the Workspace's verified Sending domain matching the
// From address exactly (ADR 0257), "" when the From has no verified domain or the domain sets none.
// The send path reads it after the message is rendered, as the last source of its Reply-To.
func (*Module) DefaultReplyTo(ctx context.Context, s *ent.Scoped, from emailaddress.Address) (emailaddress.Address, error) {
	row, err := verifiedRow(ctx, s, from)
	if err != nil || row == nil || row.DefaultReplyTo == nil {
		return "", err
	}
	return *row.DefaultReplyTo, nil
}
