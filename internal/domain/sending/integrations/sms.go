package integrations

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/messaging/smsroute"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// CallbackVerification is what the adapter needs to verify a delivery callback of an SMS sender:
// the account fields it reads, the sender settings and the headers it can read.
type CallbackVerification struct {
	Provider              providers.ID
	Credentials, Settings map[string]string
	Headers               []string
}

// SMSCallbackVerification opens only the account fields used for callback verification.
func (m *Module) SMSCallbackVerification(ctx context.Context, s *ent.Scoped, row *ent.Integration) (CallbackVerification, error) {
	if row.ConnectionID == nil {
		return CallbackVerification{}, nil
	}
	account, err := m.accounts.AuthorizeSMS(ctx, s, *row.ConnectionID, false)
	if errors.Is(err, connections.ErrNotFound) {
		return CallbackVerification{}, nil
	}
	if err != nil {
		return CallbackVerification{}, err
	}
	credentials := account.CallbackCredentials()
	if len(credentials) == 0 {
		return CallbackVerification{}, nil
	}
	cfg, err := m.smsConnectionConfig(row)
	if err != nil {
		return CallbackVerification{}, err
	}
	return CallbackVerification{Provider: account.Provider, Credentials: credentials, Settings: cfg.Values, Headers: account.Setup.Account.CallbackHeaders}, nil
}

func (m *Module) smsConnectionConfig(row *ent.Integration) (smsroute.Config, error) {
	return secrets.OpenJSON[smsroute.Config](m.cipher, row.ConfigEncrypted)
}

// prepareSMSSender claims the exclusive resource an SMS sender names and sets its callbacks at the
// hook of key, when the adapter declares Callback setup (ADR 0308); plaintext is the sender as
// marshalGeneric made it, and the result what to store.
func (m *Module) prepareSMSSender(ctx context.Context, s *ent.Scoped, id int64, account connections.SMSAccount, plaintext []byte, key string) ([]byte, error) {
	var stored genericStored
	if err := json.Unmarshal(plaintext, &stored); err != nil {
		return nil, err
	}
	from := stored.Values[providers.SMSSenderSetting]
	options := account.Setup.SMS.Properties[providers.SMSSenderSetting].Options
	if options == nil || !options.Exclusive {
		// A sender that is not an exclusive resource is never registered: its hook URL is pasted.
		stored.CallbackSetup = smsroute.CallbacksManual
		return json.Marshal(stored)
	}
	if err := m.claimSMS(ctx, s, id, account.Provider, from); err != nil {
		return nil, err
	}
	stored.Claimed = true
	if account.Setup.CallbackSetup {
		var err error
		if stored.CallbackSetup, err = m.configureSMSCallback(ctx, account, stored.Values, key); err != nil {
			return nil, smsCallbackRefusal(err, account, from)
		}
	} else {
		stored.CallbackSetup = smsroute.CallbacksManual
	}
	return json.Marshal(stored)
}

// claimSMS holds the resource lock until the sender write commits.
func (m *Module) claimSMS(ctx context.Context, s *ent.Scoped, id int64, provider providers.ID, from string) error {
	key := smsClaimKey(provider, from)
	if err := m.bus.LockIn(ctx, s, key); err != nil {
		return err
	}
	client, err := m.bus.UnscopedIn(s)
	if err != nil {
		return err
	}
	rows, err := client.Integration.Query().Where(integration.ProviderEQ(providers.Generic), integration.ChannelEQ(channels.SMS),
		integration.DiscardedAtIsNil(), integration.IDNEQ(id)).
		Select(integration.FieldConfigEncrypted).All(ctx)
	if err != nil {
		return err
	}
	for _, row := range rows {
		other, err := secrets.OpenJSON[genericStored](m.cipher, row.ConfigEncrypted)
		if err != nil {
			return err
		}
		if other.Claimed && other.ProviderID == provider && other.Values[providers.SMSSenderSetting] == from {
			return validation.Conflict("sender resource is already connected", i18n.ErrorsProviderSettingsInvalid)
		}
	}
	return nil
}

func smsClaimKey(provider providers.ID, from string) int64 {
	return postgres.DestinationKey("provider-webhook", 0, string(provider), from)
}
