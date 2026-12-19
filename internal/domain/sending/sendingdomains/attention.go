package sendingdomains

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/sendingdomain"
	"github.com/getsphericon/sphericon/ent/sendingdomainenvelope"
	"github.com/getsphericon/sphericon/internal/vocabulary/domainname"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingenvelope"
)

// The reads of what in the Sending domains Needs attention (ADR 0102): a domain that lost its
// verification, an SES envelope whose MAIL FROM is broken and a verified domain not ready for bulk
// mail. Each reads through s alone, so it joins the transaction s is bound to.

// VerificationLost reads the Workspace's Sending domains that were verified and have lost their
// verification.
func (m *Module) VerificationLost(ctx context.Context, s *ent.Scoped) ([]*ent.SendingDomain, error) {
	return s.SendingDomain().Query().
		Where(sendingdomain.VerificationLostAtNotNil()).
		All(ctx)
}

// BrokenEnvelope is a kept envelope of a kept Sending domain whose MAIL FROM its last check
// found broken: SES's custom MAIL FROM, SES being the one provider that keeps an envelope
// (providers.Provider.KeepsEnvelope).
type BrokenEnvelope struct {
	ID int64
	// MailFromDomain is the envelope's MAIL FROM domain, and IntegrationName the name of the SES
	// Integration it is set up at.
	MailFromDomain  string
	IntegrationName string
	// OnMXFailure is what SES does with mail while the MAIL FROM domain fails its MX check: fall back
	// to its own domain or reject the mail.
	OnMXFailure providers.MXFailureBehavior
}

// BrokenEnvelopes reads the last check of each kept envelope of a kept Sending domain, in id
// order. Only an Integration whose provider keeps an envelope has one stored
// (providers.Provider.KeepsEnvelope), so the query names no provider. A timeout reading a record
// leaves its presence unknown, so only SES's failure of the MAIL FROM setup or a confirmed absence
// of its MX or SPF record makes it broken.
func (m *Module) BrokenEnvelopes(ctx context.Context, s *ent.Scoped) ([]BrokenEnvelope, error) {
	envelopes, err := s.SendingDomainEnvelope().Query().
		Where(sendingdomainenvelope.StateEQ(sendingenvelope.Custom),
			sendingdomainenvelope.HasSendingDomainWith(sendingdomain.DiscardedAtIsNil()),
			sendingdomainenvelope.HasIntegrationWith(integration.DiscardedAtIsNil()),
			sendingdomainenvelope.Or(
				sendingdomainenvelope.MailFromStatusIn(providers.MailFromFailed, providers.MailFromTemporaryFailure),
				sendingdomainenvelope.MailFromMxStatusEQ(domainname.RecordMissing),
				sendingdomainenvelope.MailFromSpfStatusEQ(domainname.RecordMissing),
			)).
		WithIntegration().Order(ent.Asc(sendingdomainenvelope.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	broken := make([]BrokenEnvelope, 0, len(envelopes))
	for _, envelope := range envelopes {
		broken = append(broken, BrokenEnvelope{
			ID: envelope.ID, MailFromDomain: *envelope.MailFromDomain, IntegrationName: envelope.Edges.Integration.Name,
			OnMXFailure: *envelope.MailFromOnMxFailure,
		})
	}
	return broken, nil
}

// NotBulkReady reads the verified, kept Sending domains whose last DMARC lookup that answered found
// no record, in id order. A domain no DMARC lookup has answered for is not judged (its DKIM check
// says nothing of DMARC), and an unverified one has lost its verification or is not sending yet.
func (m *Module) NotBulkReady(ctx context.Context, s *ent.Scoped) ([]*ent.SendingDomain, error) {
	return s.SendingDomain().Query().
		Where(Verified(), sendingdomain.DmarcCheckedAtNotNil(), sendingdomain.DmarcFoundAtIsNil()).
		Order(ent.Asc(sendingdomain.FieldID)).
		All(ctx)
}
