package messaging

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	providerexec "github.com/getsphericon/integrations"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// ErrNoProvider is returned when a workspace has no enabled default provider for
// the requested channel.
var ErrNoProvider = errors.New("no default provider configured")

// ErrUnusableConfig means an Integration whose stored row builds no sender: its configuration does
// not decrypt under the Instance's key, or the catalog refuses to build it (Catalog.Build: the
// provider cannot read it, or the provider is not in the catalog). The Integration sends nothing
// until it is configured again; a caller that only reads what it would send (the email lint's From)
// takes it for none.
var ErrUnusableConfig = errors.New("integration configuration builds no sender")

// Resolver turns a workspace's stored integration into a live sender. It is the
// only in-scope consumer of the catalog's Build path; the marketing send engine
// that actually dispatches campaigns is a separate, future component.
type Resolver struct {
	cipher                *secrets.Cipher
	catalog               *Catalog
	capturers             func(s *ent.Scoped, integrationID int64) Capturer
	providerExecutor      providerexec.Executor
	telegramAuthorization func(context.Context, *ent.Scoped, *ent.Integration) (TelegramBot, error)
	emailAuthorization    func(context.Context, *ent.Scoped, *ent.Integration, []byte) ([]byte, error)
	smsAuthorization      func(context.Context, *ent.Scoped, int64) (SMSAuthorization, error)
}

// ResolverOption configures a Resolver.
type ResolverOption func(*Resolver)

// WithCapturers binds the Capturer a provider builder receives to the Workspace's scoped
// handle and to the Integration the sender is built for.
func WithCapturers(bind func(s *ent.Scoped, integrationID int64) Capturer) ResolverOption {
	return func(r *Resolver) { r.capturers = bind }
}

// WithProviderExecutor binds the configured executor and Connection authorizations.
func WithProviderExecutor(executor providerexec.Executor, authorize func(context.Context, *ent.Scoped, int64) (SMSAuthorization, error)) ResolverOption {
	return func(r *Resolver) {
		r.providerExecutor = executor
		r.smsAuthorization = authorize
	}
}

// WithEmailAuthorization resolves the current Connection credentials for an email route.
func WithEmailAuthorization(authorize func(context.Context, *ent.Scoped, *ent.Integration, []byte) ([]byte, error)) ResolverOption {
	return func(r *Resolver) { r.emailAuthorization = authorize }
}

// WithTelegramAuthorization resolves the current Connection token and builds its bot.
func WithTelegramAuthorization(authorize func(context.Context, *ent.Scoped, *ent.Integration) (TelegramBot, error)) ResolverOption {
	return func(r *Resolver) { r.telegramAuthorization = authorize }
}

// NewResolver wires the resolver.
func NewResolver(cipher *secrets.Cipher, catalog *Catalog, opts ...ResolverOption) *Resolver {
	r := &Resolver{cipher: cipher, catalog: catalog}
	for _, o := range opts {
		o(r)
	}
	return r
}

// sender decrypts the config of row, the Integration supplied by the caller, and
// builds a ready sender of row's Channel (Catalog.Build). Returns ErrNoProvider when row is nil,
// and ErrUnusableConfig when its configuration does not decrypt or does not build.
func (r *Resolver) sender(ctx context.Context, s *ent.Scoped, row *ent.Integration) (any, error) {
	if row == nil {
		return nil, ErrNoProvider
	}

	config, err := r.cipher.Decrypt(row.ConfigEncrypted)
	if err != nil {
		return nil, fmt.Errorf("%w: decrypt integration %d config: %w", ErrUnusableConfig, row.ID, err)
	}
	deps := Deps{ProviderExecutor: r.providerExecutor}
	if row.InboundAdapter != nil {
		deps.InboundAdapter = *row.InboundAdapter
	}
	switch row.Channel {
	case channels.Email:
		if row.ConnectionID == nil {
			break
		}
		if r.emailAuthorization == nil {
			return nil, ErrNoProvider
		}
		config, err = r.emailAuthorization(ctx, s, row, config)
		if err != nil {
			return nil, err
		}
	case channels.SMS:
		if row.ConnectionID == nil || r.smsAuthorization == nil {
			break
		}
		auth, err := r.smsAuthorization(ctx, s, *row.ConnectionID)
		if err != nil {
			return nil, err
		}
		deps.SMSAuthorization = auth
	case channels.Telegram:
		if row.ConnectionID == nil {
			break
		}
		if r.telegramAuthorization == nil {
			return nil, ErrNoProvider
		}
		return r.telegramAuthorization(ctx, s, row)
	}
	if r.capturers != nil {
		deps.Capturer = r.capturers(s, row.ID)
	}
	provider, err := CatalogProvider(row, config)
	if err != nil {
		return nil, fmt.Errorf("%w: read integration %d config: %w", ErrUnusableConfig, row.ID, err)
	}
	built, err := r.catalog.Build(provider, config, deps)
	if err != nil {
		return nil, fmt.Errorf("%w: build integration %d sender: %w", ErrUnusableConfig, row.ID, err)
	}
	return built, nil
}

// EmailSender is the sender of an email Integration, typed: the sender of an Integration of
// another Channel sends no email and is an error.
func (r *Resolver) EmailSender(ctx context.Context, s *ent.Scoped, row *ent.Integration) (EmailSender, error) {
	built, err := r.sender(ctx, s, row)
	if err != nil {
		return nil, err
	}
	return as[EmailSender](built, "integration %d of channel %q sends no email", row.ID, row.Channel)
}

// TelegramBot is the sender of a Telegram Integration, typed: the sender of an Integration of
// another Channel is no bot and is an error.
func (r *Resolver) TelegramBot(ctx context.Context, s *ent.Scoped, row *ent.Integration) (TelegramBot, error) {
	built, err := r.sender(ctx, s, row)
	if err != nil {
		return nil, err
	}
	return as[TelegramBot](built, "integration %d of channel %q is no Telegram bot", row.ID, row.Channel)
}

// SMSSender is the sender of an SMS Integration, typed: the sender of an Integration of another
// Channel sends no text and is an error.
func (r *Resolver) SMSSender(ctx context.Context, s *ent.Scoped, row *ent.Integration) (SMSSender, error) {
	built, err := r.sender(ctx, s, row)
	if err != nil {
		return nil, err
	}
	return as[SMSSender](built, "integration %d of channel %q sends no SMS", row.ID, row.Channel)
}

// CatalogProvider is the key the catalog builds the sender of row by: its Provider, or for a Built-in
// provider's sender (a generic sender with no Connection) the Provider id its config carries
// (ADR 0319).
func CatalogProvider(row *ent.Integration, config []byte) (providers.Provider, error) {
	if !providers.BuiltIn(row.Provider, row.ConnectionID) {
		return row.Provider, nil
	}
	var stored struct {
		ProviderID providers.ID `json:"providerId"`
	}
	if err := json.Unmarshal(config, &stored); err != nil {
		return "", err
	}
	return providers.Provider(stored.ProviderID), nil
}
