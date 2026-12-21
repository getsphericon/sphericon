package integrations

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// EmailProvider reads quota, standing and envelope settings from an email Integration's provider.
type EmailProvider struct {
	cipher          *secrets.Cipher
	catalog         *messaging.Catalog
	connections     *connections.Module
	providerCatalog *providercatalog.Module
	now             func() time.Time
}

// NewEmailProvider builds the provider reads. Quota observations are dated by now.
func NewEmailProvider(cipher *secrets.Cipher, catalog *messaging.Catalog, accounts *connections.Module, providerCatalog *providercatalog.Module, now func() time.Time) *EmailProvider {
	return &EmailProvider{cipher: cipher, catalog: catalog, connections: accounts, providerCatalog: providerCatalog, now: now}
}

// emailSender builds the sender of an email Integration as a send does: a generic one over its
// account's current authorization, which s opens (ErrNoProvider when the account is gone or paused).
func (m *EmailProvider) emailSender(ctx context.Context, s *ent.Scoped, integ *ent.Integration) (messaging.EmailSender, error) {
	config, err := m.cipher.Decrypt(integ.ConfigEncrypted)
	if err != nil {
		return nil, fmt.Errorf("decrypt integration %d config: %w", integ.ID, err)
	}
	deps := messaging.Deps{Channel: integ.Channel}
	if integ.ConnectionID == nil {
		return nil, messaging.ErrNoProvider
	}
	account, err := m.connections.Authorize(ctx, s, *integ.ConnectionID, true)
	if errors.Is(err, connections.ErrNotFound) {
		return nil, messaging.ErrNoProvider
	}
	if err != nil {
		return nil, err
	}
	deps.AccountAuthorization = AuthorizationOf(account)
	return m.catalog.BuildEmail("", config, deps)
}

// accountProvider is the Provider of a sender's account.
func accountProvider(cipher *secrets.Cipher, integ *ent.Integration) (providers.ID, error) {
	stored, err := storedGeneric(cipher, integ)
	return stored.ProviderID, err
}
