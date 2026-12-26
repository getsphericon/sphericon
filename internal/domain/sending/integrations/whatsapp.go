package integrations

import (
	"context"
	"encoding/json"

	"github.com/getsphericon/sphericon/ent"
	entconnection "github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// claimNumber refuses a business phone number another Integration of the Instance holds (ADR 0292),
// in whatever Workspace, and marks the sender of plaintext as holding it. The lock of the number is
// held until the sender's write commits. id is the Integration being written, 0 for a new one.
func (m *Module) claimNumber(ctx context.Context, s *ent.Scoped, id int64, plaintext []byte) ([]byte, error) {
	var stored messaging.GenericSenderConfig
	if err := json.Unmarshal(plaintext, &stored); err != nil {
		return nil, err
	}
	if err := m.bus.LockIn(ctx, s, postgres.DestinationKey("whatsapp-number", 0, string(stored.ProviderID), stored.Address)); err != nil {
		return nil, err
	}
	client, err := m.bus.UnscopedIn(s)
	if err != nil {
		return nil, err
	}
	rows, err := client.Integration.Query().Where(integration.ChannelEQ(channels.WhatsApp),
		integration.DiscardedAtIsNil(), integration.IDNEQ(id),
		integration.HasConnectionWith(entconnection.ProviderID(stored.ProviderID))).
		Select(integration.FieldConfigEncrypted).All(ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		other, err := storedGeneric(m.cipher, row)
		if err != nil {
			return nil, err
		}
		if other.Address == stored.Address {
			return nil, validation.Conflict("sender number is already connected", i18n.ErrorsIntegrationNumberClaimed)
		}
	}
	stored.Claimed = true
	return json.Marshal(stored)
}
