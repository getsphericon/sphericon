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
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// SMSConfig identifies the authorized Connection and the sender chosen for one SMS route.
type SMSConfig struct {
	ConnectionID int64
	// Settings is the sender as the Provider's SMS use schema describes it: `from` and the fields it depends on.
	Settings map[string]string
	// CallbackSetup is how the sender's callbacks reach the hook; every stored SMS config carries it.
	CallbackSetup smsroute.CallbackSetup
}

func redactSMS(plaintext []byte) (RedactedConfig, error) {
	var cfg smsroute.Config
	if err := json.Unmarshal(plaintext, &cfg); err != nil {
		return RedactedConfig{}, err
	}
	return RedactedConfig{SMS: &SMSConfig{Settings: cfg.Settings, CallbackSetup: cfg.CallbackSetup}}, nil
}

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
	return CallbackVerification{Provider: account.Provider, Credentials: credentials, Settings: cfg.Settings, Headers: account.Setup.Account.CallbackHeaders}, nil
}

func (m *Module) smsConnectionConfig(row *ent.Integration) (smsroute.Config, error) {
	return secrets.OpenJSON[smsroute.Config](m.cipher, row.ConfigEncrypted)
}

func (m *Module) prepareSMSSender(ctx context.Context, s *ent.Scoped, id int64, account connections.SMSAccount, plaintext []byte, key *string, setup *senderSetup) ([]byte, error) {
	var cfg smsroute.Config
	if err := json.Unmarshal(plaintext, &cfg); err != nil {
		return nil, err
	}
	options := account.Setup.SMS.Properties[providers.SMSSenderSetting].Options
	if options == nil || !options.Exclusive {
		// A sender that is not an exclusive resource is never registered: its hook URL is pasted.
		cfg.CallbackSetup = smsroute.CallbacksManual
		return json.Marshal(cfg)
	}
	if err := m.claimSMS(ctx, s, id, account.Provider, cfg.From()); err != nil {
		return nil, err
	}
	cfg.ClaimProvider = account.Provider
	if setup != nil && setup.repair && !account.Setup.CallbackSetup {
		return nil, ErrNotFound
	}
	if account.Setup.CallbackSetup {
		var err error
		if cfg.CallbackSetup, err = m.prepareSMSCallback(ctx, s, account, cfg, key, setup); err != nil {
			return nil, err
		}
	} else {
		if err := m.beginSenderRemote(ctx, s, nil, smsClaimKey(account.Provider, cfg.From()), *key); err != nil {
			return nil, err
		}
		cfg.CallbackSetup = smsroute.CallbacksManual
	}
	return json.Marshal(cfg)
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
	rows, err := client.Integration.Query().Where(integration.ProviderEQ(providers.SMS),
		integration.DiscardedAtIsNil(), integration.IDNEQ(id)).
		Select(integration.FieldConfigEncrypted).All(ctx)
	if err != nil {
		return err
	}
	for _, row := range rows {
		other, err := m.smsConnectionConfig(row)
		if err != nil {
			return err
		}
		if other.ClaimProvider == provider && other.From() == from {
			return validation.Conflict("sender resource is already connected", i18n.ErrorsProviderSettingsInvalid)
		}
	}
	return nil
}

func smsClaimKey(provider providers.ID, from string) int64 {
	return postgres.DestinationKey("provider-webhook", 0, string(provider), from)
}
