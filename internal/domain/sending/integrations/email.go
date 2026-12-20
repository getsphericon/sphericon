package integrations

import (
	"context"
	"errors"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// emailSender builds the sender of an email Integration as a send does: a generic one over its
// account's current authorization, which s opens (ErrNoProvider when the account is gone or paused).
func (m *Module) emailSender(ctx context.Context, s *ent.Scoped, integ *ent.Integration) (messaging.EmailSender, error) {
	config, err := m.cipher.Decrypt(integ.ConfigEncrypted)
	if err != nil {
		return nil, fmt.Errorf("decrypt integration %d config: %w", integ.ID, err)
	}
	deps := messaging.Deps{Channel: integ.Channel}
	if integ.InboundAdapter != nil {
		deps.InboundAdapter = *integ.InboundAdapter
	}
	if integ.Provider == providers.Generic {
		if integ.ConnectionID == nil {
			return nil, messaging.ErrNoProvider
		}
		account, err := m.accounts.Authorize(ctx, s, *integ.ConnectionID, true)
		if errors.Is(err, connections.ErrNotFound) {
			return nil, messaging.ErrNoProvider
		}
		if err != nil {
			return nil, err
		}
		deps.SMSAuthorization = messaging.SMSAuthorization{
			Provider: account.Provider, SettingsVersion: account.Version, Credentials: account.SendCredentials(),
		}
	}
	return m.catalog.BuildEmail(integ.Provider, config, deps)
}

// accountProvider is the Provider of a generic sender's account; blank for any other Integration.
func (m *Module) accountProvider(integ *ent.Integration) (providers.ID, error) {
	if integ.Provider != providers.Generic {
		return "", nil
	}
	stored, err := m.storedGeneric(integ)
	return stored.ProviderID, err
}
