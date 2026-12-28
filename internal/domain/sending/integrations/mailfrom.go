package integrations

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// EnvelopeIntegration is an email Integration whose envelope a Sending domain shows.
type EnvelopeIntegration struct {
	Row *ent.Integration
	// ProviderID is the Provider of its account.
	ProviderID providers.ID
	// KeepsEnvelope reports whether its account's Provider keeps a Sending domain's envelope (its
	// MAIL FROM) as a setting of its own the app can read (the manifest's reads_mail_from, ADR
	// 0184). Another relay's envelope is set at a provider the app does not know.
	KeepsEnvelope bool
	// PermissionNeeded is the permission its Provider's manifest names for reading the envelope.
	PermissionNeeded string
}

// EnvelopeIntegrations returns the Workspace's kept email Integrations whose envelope a Sending
// domain shows (ADR 0184), ascending by id: every one but the Test inbox, which sends nowhere.
func (m *EmailProvider) EnvelopeIntegrations(ctx context.Context, s *ent.Scoped) ([]EnvelopeIntegration, error) {
	rows, err := externalIntegrations(s).Where(integration.ChannelEQ(channels.Email)).All(ctx)
	if err != nil {
		return nil, err
	}
	keeping, err := m.providerCatalog.MailFromProviders(ctx)
	if err != nil {
		// Stored envelope snapshots remain readable when Provider discovery fails.
		slog.WarnContext(ctx, "envelope providers unavailable", "err", err)
	}
	out := make([]EnvelopeIntegration, len(rows))
	for i, row := range rows {
		account, err := providerOf(m.cipher, row)
		if err != nil {
			return nil, err
		}
		permission, keeps := keeping[account]
		out[i] = EnvelopeIntegration{Row: row, ProviderID: account, KeepsEnvelope: keeps, PermissionNeeded: permission}
	}
	return out, nil
}

// ErrKeepsNoEnvelope is an Integration whose provider keeps no envelope to read: ReadMailFrom asks
// it nothing.
var ErrKeepsNoEnvelope = messaging.ErrKeepsNoEnvelope

// ReadMailFrom reads the custom MAIL FROM of domain's identity at the Integration's provider with
// its credentials, bounded as a quota lookup is (ADR 0184). An Integration whose provider keeps no
// envelope is ErrKeepsNoEnvelope; any other error is no answer: a stored config that cannot be
// read, no permission, no identity of the domain, a timeout.
func (m *EmailProvider) ReadMailFrom(ctx context.Context, s *ent.Scoped, integ *ent.Integration, domain string) (messaging.MailFrom, error) {
	built, err := m.resolver.EmailSender(ctx, s, integ)
	if err != nil {
		return messaging.MailFrom{}, err
	}
	reader, ok := messaging.AsMailFromReader(built)
	if !ok {
		return messaging.MailFrom{}, fmt.Errorf("integration %d: its sender reads no MAIL FROM", integ.ID)
	}
	ctx, cancel := context.WithTimeout(ctx, quotaTimeout)
	defer cancel()
	return reader.MailFrom(ctx, domain)
}
