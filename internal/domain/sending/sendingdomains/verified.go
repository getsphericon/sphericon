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

// SendSettings is what the Sending domain of a From address gives a message.
type SendSettings struct {
	// DefaultReplyTo is the domain's default Reply-To (ADR 0257), "" when it sets none.
	DefaultReplyTo emailaddress.Address
	// DKIMKey signs the message; nil when no key was asked for.
	DKIMKey *messaging.DKIMKey
}

// SendSettings reads, from the Workspace's verified Sending domain matching the From address
// exactly, its default Reply-To and, withKey, its opened DKIM key. A From without a verified domain
// has neither. The send path reads it once per message and asks for the key only when the message
// leaves the Instance.
func (m *Module) SendSettings(ctx context.Context, s *ent.Scoped, from emailaddress.Address, withKey bool) (SendSettings, error) {
	row, err := verifiedRow(ctx, s, from)
	if err != nil || row == nil {
		return SendSettings{}, err
	}
	var out SendSettings
	if row.DefaultReplyTo != nil {
		out.DefaultReplyTo = *row.DefaultReplyTo
	}
	if !withKey {
		return out, nil
	}
	privPEM, err := m.cipher.Decrypt(row.DkimPrivateKeyEncrypted)
	if err != nil {
		return SendSettings{}, fmt.Errorf("sendingdomains: decrypt dkim key for %s: %w", row.Domain, err)
	}
	key, err := mail.PrivKeyFromPEM(privPEM)
	if err != nil {
		return SendSettings{}, fmt.Errorf("sendingdomains: parse dkim key for %s: %w", row.Domain, err)
	}
	out.DKIMKey = &messaging.DKIMKey{Domain: row.Domain, Selector: row.DkimSelector, Signer: key}
	return out, nil
}

// DKIMKey is the DKIM key of SendSettings, nil for a From without a verified domain.
func (m *Module) DKIMKey(ctx context.Context, s *ent.Scoped, from emailaddress.Address) (*messaging.DKIMKey, error) {
	settings, err := m.SendSettings(ctx, s, from, true)
	return settings.DKIMKey, err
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
