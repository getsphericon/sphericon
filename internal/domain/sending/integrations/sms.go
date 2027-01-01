package integrations

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/getsphericon/sphericon/ent"
	entconnection "github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/smscallback"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// verifyTokenSetting is the name under which an adapter reads the token a Provider shows back when
// it checks a callback address.
const verifyTokenSetting = "verifyToken"

// PhoneCallbackVerification opens only the account fields used for callback verification. A sender
// with a verify token of its own (a WhatsApp number) answers the Provider's check with it, and not
// with the account's, which is the app's address's.
func (m *Ingest) PhoneCallbackVerification(ctx context.Context, s *scoped.Scoped, row *ent.Integration) (smscallback.Provider, error) {
	if row.ConnectionID == nil {
		return smscallback.Provider{}, nil
	}
	account, err := m.connections.Authorize(ctx, s, *row.ConnectionID)
	if errors.Is(err, connections.ErrNotFound) {
		return smscallback.Provider{}, nil
	}
	if err != nil {
		return smscallback.Provider{}, err
	}
	verifying := account.ForCallbacks()
	if verifying == nil {
		return smscallback.Provider{}, nil
	}
	cfg, err := storedGeneric(m.cipher, row)
	if err != nil {
		return smscallback.Provider{}, err
	}
	if cfg.VerifyToken != "" {
		verifying.GetCredentials().Values[verifyTokenSetting] = cfg.VerifyToken
	}
	return smscallback.Provider{Account: verifying, Settings: cfg.Values, Headers: account.Setup.RequestHeaders, Address: cfg.Address}, nil
}

// prepareSMSSender sets the callbacks of an SMS sender at the hook of key, when the adapter declares
// Callback setup (ADR 0308), before the save; plaintext is the sender as marshalGeneric made it, and
// the result what to store, with what takes the registration back. A number another sender has
// claimed is refused before the Provider is asked; the save claims it (claimSender).
func (m *Module) prepareSMSSender(ctx context.Context, s *scoped.Scoped, id int64, account connections.OpenedAccount, plaintext []byte, key string) ([]byte, *hookRegistration, error) {
	if err := account.Setup.RequireSMS(); err != nil {
		return nil, nil, err
	}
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
	err := m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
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
func (m *Module) claimSender(ctx context.Context, s *scoped.Scoped, id int64, plaintext []byte) error {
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
func (m *Module) claimSMS(ctx context.Context, s *scoped.Scoped, id int64, provider providers.ID, from string) error {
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
