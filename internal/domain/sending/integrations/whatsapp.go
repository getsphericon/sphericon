package integrations

import (
	"context"

	entconnection "github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// claimNumber refuses a business phone number another Integration of the Instance holds (ADR 0292),
// in whatever Workspace. The lock of the number is held until the sender's write commits. id is the
// Integration being written, 0 for a new one.
func (m *Module) claimNumber(ctx context.Context, s *scoped.Scoped, id int64, stored messaging.GenericSenderConfig) error {
	if err := m.bus.LockIn(ctx, s, postgres.DestinationKey("whatsapp-number", 0, string(stored.ProviderID), stored.Address)); err != nil {
		return err
	}
	client, err := m.bus.UnscopedIn(s)
	if err != nil {
		return err
	}
	rows, err := client.Integration.Query().Where(integration.ChannelEQ(channels.WhatsApp),
		integration.DiscardedAtIsNil(), integration.IDNEQ(id),
		integration.HasConnectionWith(entconnection.ProviderID(stored.ProviderID))).
		Select(integration.FieldConfigEncrypted).All(ctx)
	if err != nil {
		return err
	}
	for _, row := range rows {
		other, err := storedGeneric(m.cipher, row)
		if err != nil {
			return err
		}
		if other.Address == stored.Address {
			return validation.Conflict("sender number is already connected", i18n.ErrorsIntegrationNumberClaimed)
		}
	}
	return nil
}
