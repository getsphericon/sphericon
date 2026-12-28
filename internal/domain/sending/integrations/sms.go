package integrations

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	entconnection "github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// CallbackVerification is what the adapter needs to verify a delivery callback of a sender on a
// phone number: the account fields it reads, the sender settings and the headers it can read.
type CallbackVerification struct {
	// Version is the settings version of Credentials.
	Version               uint32
	Provider              providers.ID
	Credentials, Settings map[string]string
	Headers               []string
	// Address is the sender's identity at the Provider.
	Address string
}

// verifyTokenSetting is the name under which an adapter reads the token a Provider shows back when
// it checks a callback address.
const verifyTokenSetting = "verifyToken"

// PhoneCallbackVerification opens only the account fields used for callback verification. A sender
// with a verify token of its own (a WhatsApp number) answers the Provider's check with it, and not
// with the account's, which is the app's address's.
func (m *Ingest) PhoneCallbackVerification(ctx context.Context, s *ent.Scoped, row *ent.Integration) (CallbackVerification, error) {
	if row.ConnectionID == nil {
		return CallbackVerification{}, nil
	}
	authorize := m.connections.Authorize
	if row.Channel.SetsUpSMSAccount() {
		authorize = m.connections.AuthorizeSMS
	}
	account, err := authorize(ctx, s, *row.ConnectionID, false)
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
	cfg, err := storedGeneric(m.cipher, row)
	if err != nil {
		return CallbackVerification{}, err
	}
	if cfg.VerifyToken != "" {
		credentials[verifyTokenSetting] = cfg.VerifyToken
	}
	return CallbackVerification{Provider: account.Provider, Version: account.Version, Credentials: credentials, Settings: cfg.Values, Headers: account.Setup.RequestHeaders, Address: cfg.Address}, nil
}

// prepareSMSSender sets the callbacks of an SMS sender at the hook of key, when the adapter declares
// Callback setup (ADR 0308), before the save; plaintext is the sender as marshalGeneric made it, and
// the result what to store, with what takes the registration back. A number another sender has
// claimed is refused before the Provider is asked; the save claims it (claimSender).
func (m *Module) prepareSMSSender(ctx context.Context, s *ent.Scoped, id int64, account connections.SMSAccount, plaintext []byte, key string) ([]byte, *hookRegistration, error) {
	var stored messaging.GenericSenderConfig
	if err := json.Unmarshal(plaintext, &stored); err != nil {
		return nil, nil, err
	}
	options := account.Setup.SMS.Properties[account.Setup.SMS.AddressField(stored.Values)].Options
	if options == nil || !options.Exclusive {
		// A sender that is not an exclusive resource is never registered: its hook URL is pasted.
		stored.CallbackSetup = messaging.CallbacksManual
		plaintext, err := json.Marshal(stored)
		return plaintext, nil, err
	}
	err := m.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		return m.claimSMS(ctx, ts, id, account.Provider, stored.Address)
	})
	if err != nil {
		return nil, nil, err
	}
	stored.Claimed = true
	var hook *hookRegistration
	if account.Setup.HookSetup {
		at := m.hookOf(account, channels.SMS, stored.Values, key)
		if stored.CallbackSetup, err = m.setSMSCallbacks(ctx, account, at); err != nil {
			return nil, nil, err
		}
		hook = &hookRegistration{hook: at, connectionID: account.ID, number: stored.Address}
	} else {
		stored.CallbackSetup = messaging.CallbacksManual
	}
	plaintext, err = json.Marshal(stored)
	return plaintext, hook, err
}

// claimSender claims, on the transaction that saves it, the number of the sender whose settings
// plaintext holds: a business phone number (claimNumber), or an SMS number that is an exclusive
// resource.
func (m *Module) claimSender(ctx context.Context, s *ent.Scoped, id int64, plaintext []byte) error {
	var stored messaging.GenericSenderConfig
	if err := json.Unmarshal(plaintext, &stored); err != nil {
		return err
	}
	switch stored.Channel {
	case channels.WhatsApp:
		return m.claimNumber(ctx, s, id, stored)
	case channels.Email, channels.SMS, channels.Telegram:
	}
	if !stored.Claimed {
		return nil
	}
	return m.claimSMS(ctx, s, id, stored.ProviderID, stored.Address)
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
	// A claimed sender has a Connection of its own Provider (marshalGeneric refuses another, and a
	// Connection's Provider never changes), so no other Provider's sender is opened.
	rows, err := client.Integration.Query().Where(integration.ChannelEQ(channels.SMS),
		integration.DiscardedAtIsNil(), integration.IDNEQ(id),
		integration.HasConnectionWith(entconnection.ProviderID(provider))).
		Select(integration.FieldConfigEncrypted).All(ctx)
	if err != nil {
		return err
	}
	for _, row := range rows {
		other, err := storedGeneric(m.cipher, row)
		if err != nil {
			return err
		}
		if other.Claimed && other.ProviderID == provider && other.Address == from {
			return validation.Conflict("sender resource is already connected", i18n.ErrorsProviderSettingsInvalid)
		}
	}
	return nil
}

func smsClaimKey(provider providers.ID, from string) int64 {
	return postgres.DestinationKey("provider-webhook", 0, string(provider), from)
}
