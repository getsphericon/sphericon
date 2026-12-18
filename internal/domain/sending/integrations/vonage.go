package integrations

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/infra/messaging/vonagesms"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// VonageConfig identifies the authorized Connection and the sender chosen for one SMS route.
type VonageConfig struct {
	ConnectionID int64
	From         string
	Dependencies map[string]string
	CallbacksSet bool
}

func redactVonage(plaintext []byte) (RedactedConfig, error) {
	var cfg vonagesms.Config
	if err := json.Unmarshal(plaintext, &cfg); err != nil {
		return RedactedConfig{}, err
	}
	return RedactedConfig{Vonage: &VonageConfig{From: cfg.From, Dependencies: cfg.Dependencies, CallbacksSet: cfg.CallbacksSet}}, nil
}

type CallbackSetup struct {
	Provider              string
	Credentials, Settings map[string]string
	Headers               []string
}

// SMSCallbackSetup opens only the account fields used for callback verification.
func (m *Module) SMSCallbackSetup(ctx context.Context, s *ent.Scoped, row *ent.Integration) (CallbackSetup, error) {
	if row.Provider == providers.Twilio {
		return m.twilioCallbackSetup(row)
	}
	if row.ConnectionID == nil {
		return CallbackSetup{}, nil
	}
	account, err := m.accounts.AuthorizeSMS(ctx, s, *row.ConnectionID, false)
	if errors.Is(err, connections.ErrNotFound) {
		return CallbackSetup{}, nil
	}
	if err != nil {
		return CallbackSetup{}, err
	}
	credentials := account.CallbackCredentials()
	if len(credentials) == 0 {
		return CallbackSetup{}, nil
	}
	cfg, err := m.smsConnectionConfig(row)
	if err != nil {
		return CallbackSetup{}, err
	}
	headers := account.Setup.Account.CallbackHeaders
	if len(headers) == 0 && account.Provider == connections.VonageProviderID {
		// Vonage signs its callbacks in the Authorization header.
		headers = []string{"Authorization"}
	}
	return CallbackSetup{Provider: account.Provider, Credentials: credentials, Settings: cfg.Settings(), Headers: headers}, nil
}

func (m *Module) twilioCallbackSetup(row *ent.Integration) (CallbackSetup, error) {
	if row.InboundAdapter == nil {
		return CallbackSetup{}, nil
	}
	cfg, err := m.twilioConfigOf(row)
	if err != nil {
		return CallbackSetup{}, err
	}
	settings, err := m.InboundSettings(row)
	if err != nil {
		return CallbackSetup{}, err
	}
	twilio, ok := settings.(inbound.TwilioSettings)
	if !ok {
		return CallbackSetup{}, nil
	}
	tokens := twilio.AuthToken.Accepted()
	if len(tokens) == 0 {
		return CallbackSetup{}, nil
	}
	credentials := map[string]string{"accountSid": cfg.AccountSID, "authToken": tokens[0]}
	if len(tokens) > 1 {
		credentials["previousAuthToken"] = tokens[1]
	}
	return CallbackSetup{
		Provider: string(providers.Twilio), Credentials: credentials, Settings: cfg.Settings(),
		Headers: []string{"X-Twilio-Signature"},
	}, nil
}

func (m *Module) repointConnectedTwilio(ctx context.Context, s *ent.Scoped, row *ent.Integration, key string) (*string, error) {
	account, err := m.accounts.AuthorizeSMS(ctx, s, *row.ConnectionID, false)
	if err != nil || account.Provider != string(providers.Twilio) {
		return nil, err
	}
	cfg, err := m.smsConnectionConfig(row)
	if err != nil {
		return nil, err
	}
	cfg.CallbacksSet, err = m.configureConnectedTwilio(ctx, account, cfg, key)
	if err != nil {
		return nil, err
	}
	sealed, err := secrets.SealJSON(m.cipher, cfg)
	return &sealed, err
}

func (m *Module) configureConnectedTwilio(ctx context.Context, account connections.SMSAccount, cfg vonagesms.Config, key string) (bool, error) {
	if len(account.CallbackCredentials()) == 0 {
		return false, nil
	}
	registered, err := m.configureTwilioCallback(ctx, account.Version, account.SendCredentials(), cfg.Settings(), key)
	if err != nil {
		return false, twilioRefusal(err, cfg.From)
	}
	return registered, nil
}

func (m *Module) smsConnectionConfig(row *ent.Integration) (vonagesms.Config, error) {
	return secrets.OpenJSON[vonagesms.Config](m.cipher, row.ConfigEncrypted)
}

func (m *Module) prepareSMSSender(ctx context.Context, s *ent.Scoped, id int64, account connections.SMSAccount, plaintext []byte, key string) ([]byte, error) {
	options := account.Setup.SMS.Properties["from"].Options
	if options == nil || !options.Exclusive {
		return plaintext, nil
	}
	var cfg vonagesms.Config
	if err := json.Unmarshal(plaintext, &cfg); err != nil {
		return nil, err
	}
	if err := m.claimSMS(ctx, s, id, account.Provider, cfg.From); err != nil {
		return nil, err
	}
	cfg.ClaimProvider = account.Provider
	if account.Provider == string(providers.Twilio) {
		var err error
		cfg.CallbacksSet, err = m.configureConnectedTwilio(ctx, account, cfg, key)
		if err != nil {
			return nil, err
		}
	}
	return json.Marshal(cfg)
}

// claimSMS holds the resource lock until the sender write commits. A stored Twilio Integration
// without a Connection claims its sender too.
func (m *Module) claimSMS(ctx context.Context, s *ent.Scoped, id int64, provider, from string) error {
	key := postgres.DestinationKey("provider-webhook", 0, provider, from)
	if err := m.bus.LockIn(ctx, s, key); err != nil {
		return err
	}
	client, err := m.bus.UnscopedIn(s)
	if err != nil {
		return err
	}
	types := []providers.Provider{providers.Vonage}
	if provider == string(providers.Twilio) {
		types = append(types, providers.Twilio)
	}
	rows, err := client.Integration.Query().Where(integration.ProviderIn(types...),
		integration.DiscardedAtIsNil(), integration.IDNEQ(id)).
		Select(integration.FieldProvider, integration.FieldConfigEncrypted).All(ctx)
	if err != nil {
		return err
	}
	for _, row := range rows {
		other, err := m.smsConnectionConfig(row)
		if err != nil {
			return err
		}
		owner := other.ClaimProvider
		if row.Provider == providers.Twilio {
			owner = string(row.Provider)
		}
		if owner == provider && other.From == from {
			return validation.Conflict("sender resource is already connected", i18n.ErrorsProviderSettingsInvalid)
		}
	}
	return nil
}
