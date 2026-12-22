package messaging

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// ErrNoProvider is returned when a workspace has no enabled default provider for
// the requested channel.
var ErrNoProvider = errors.New("no default provider configured")

// ErrUnusableConfig means an Integration whose stored row builds no sender: its configuration does
// not decrypt under the Instance's key, or the catalog refuses to build it (Catalog.Build: the
// provider cannot read it, or the provider is not in the catalog). The Integration sends nothing
// until it is configured again: its Send route is held (holdreason.NoIntegration), and a caller that
// only reads what it would send (the email lint's From) takes it for none.
var ErrUnusableConfig = errors.New("integration configuration builds no sender")

// ErrNoConnection means an Integration of a Provider that is not Built-in has no Connection: with no
// account it can send nothing (ADR 0327). A Built-in provider's sender has none by design, and its
// Provider's manifest says so, never the missing Connection. It is an ErrUnusableConfig too, so a
// reader that only asks what the Integration would send takes it for none.
var ErrNoConnection = fmt.Errorf("%w: its provider is not a Built-in provider and it has no connection", ErrUnusableConfig)

// ErrSettingsUnusable means the settings of an Integration's account give it no authorization, so
// what goes through it waits for a new one (holdreason.SettingsUnusable). It is an ErrUnusableConfig
// too.
var ErrSettingsUnusable = fmt.Errorf("%w: the settings of its account cannot be used", ErrUnusableConfig)

// Resolver turns a workspace's stored integration into a live sender. It is the
// only in-scope consumer of the catalog's Build path; the marketing send engine
// that actually dispatches campaigns is a separate, future component.
type Resolver struct {
	cipher               *secrets.Cipher
	catalog              *Catalog
	capturers            func(s *ent.Scoped, integrationID int64) Capturer
	providerExecutor     providerexec.Executor
	accountAuthorization func(context.Context, *ent.Scoped, int64) (AccountAuthorization, error)
	sealedConfig         SealedConfig
}

// ResolverOption configures a Resolver.
type ResolverOption func(*Resolver)

// WithCapturers binds the Capturer a provider builder receives to the Workspace's scoped
// handle and to the Integration the sender is built for.
func WithCapturers(bind func(s *ent.Scoped, integrationID int64) Capturer) ResolverOption {
	return func(r *Resolver) { r.capturers = bind }
}

// SealedConfig reads the sealed config of an Integration as it stands now, for its owner.
type SealedConfig func(ctx context.Context, s *ent.Scoped, integrationID int64) (string, error)

// WithSealedConfig lets a send read a config again when a rewrite of its account committed beside
// it. Without it such a sender is not sent through.
func WithSealedConfig(read SealedConfig) ResolverOption {
	return func(r *Resolver) { r.sealedConfig = read }
}

// NewResolver wires the resolver with the executor the Providers are reached through and the
// authorization of a sender's account, which another module opens.
func NewResolver(cipher *secrets.Cipher, catalog *Catalog, executor providerexec.Executor, authorize func(context.Context, *ent.Scoped, int64) (AccountAuthorization, error), opts ...ResolverOption) *Resolver {
	r := &Resolver{cipher: cipher, catalog: catalog, providerExecutor: executor, accountAuthorization: authorize}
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
	deps := Deps{ProviderExecutor: r.providerExecutor, Channel: row.Channel}
	if row.ConnectionID != nil {
		auth, err := r.accountAuthorization(ctx, s, *row.ConnectionID)
		if err != nil {
			return nil, err
		}
		deps.AccountAuthorization = auth
		if config, err = r.inVersion(ctx, s, row.ID, config, auth.SettingsVersion); err != nil {
			return nil, err
		}
	}
	if r.capturers != nil {
		deps.Capturer = r.capturers(s, row.ID)
	}
	provider, err := r.catalogProvider(ctx, row, config)
	if err != nil {
		return nil, err
	}
	if deps.Echo, err = r.echoOf(ctx, row, cmp.Or(deps.AccountAuthorization.Provider, provider)); err != nil {
		return nil, err
	}
	built, err := r.catalog.Build(provider, config, deps)
	if err != nil {
		return nil, fmt.Errorf("%w: build integration %d sender: %w", ErrUnusableConfig, row.ID, err)
	}
	return built, nil
}

// inVersion is the config of the Integration id in the settings version of its account, which a
// send carries with both (ADR 0349). The config and the account are read one after the other, so a
// rewrite may commit between them: a config of another version is read once more, and one still
// apart from its account is not sent through.
func (r *Resolver) inVersion(ctx context.Context, s *ent.Scoped, id int64, config []byte, version uint32) ([]byte, error) {
	for reread := false; ; reread = true {
		var stored GenericSenderConfig
		if err := json.Unmarshal(config, &stored); err != nil {
			return nil, fmt.Errorf("%w: read integration %d config: %w", ErrUnusableConfig, id, err)
		}
		if stored.SettingsVersion == 0 || stored.SettingsVersion == version {
			return config, nil
		}
		if reread || r.sealedConfig == nil {
			return nil, fmt.Errorf("integration %d: %w: its values are of version %d and its account of %d", id, ErrSettingsUnusable, stored.SettingsVersion, version)
		}
		sealed, err := r.sealedConfig(ctx, s, id)
		if err != nil {
			return nil, fmt.Errorf("read integration %d again: %w", id, err)
		}
		if config, err = r.cipher.Decrypt(sealed); err != nil {
			return nil, fmt.Errorf("%w: decrypt integration %d config: %w", ErrUnusableConfig, id, err)
		}
	}
}

// echoOf is the headers row's messages carry for its Inbound adapter, none when it names no adapter.
func (r *Resolver) echoOf(ctx context.Context, row *ent.Integration, provider providers.ID) (EchoHeaders, error) {
	if row.InboundAdapter == nil {
		return EchoHeaders{}, nil
	}
	echo, err := r.echoHeaders(ctx, provider, *row.InboundAdapter)
	if err != nil {
		return EchoHeaders{}, fmt.Errorf("read the headers integration %d's messages echo: %w", row.ID, err)
	}
	return echo, nil
}

// Echo is what the Inbound adapter that reads row's delivery reports needs its messages to carry,
// from the manifest of the Provider of row's account (ADR 0319): a Test send sets it on the message
// itself, so the provider's report of it is recognised as one.
func (r *Resolver) Echo(ctx context.Context, s *ent.Scoped, row *ent.Integration) (EchoHeaders, error) {
	if row.InboundAdapter == nil {
		return EchoHeaders{}, nil
	}
	config, err := r.cipher.Decrypt(row.ConfigEncrypted)
	if err != nil {
		return EchoHeaders{}, fmt.Errorf("%w: decrypt integration %d config: %w", ErrUnusableConfig, row.ID, err)
	}
	provider, err := r.catalogProvider(ctx, row, config)
	if err != nil {
		return EchoHeaders{}, err
	}
	if row.ConnectionID != nil {
		auth, err := r.accountAuthorization(ctx, s, *row.ConnectionID)
		if err != nil {
			return EchoHeaders{}, err
		}
		provider = cmp.Or(auth.Provider, provider)
	}
	return r.echoOf(ctx, row, provider)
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

// catalogProvider is the key the catalog builds the sender of row by: for a sender with a Connection
// a generic sender, whose key is empty, and for one with none the Provider id its config carries,
// which must be a Built-in provider by its manifest (ADR 0319, ADR 0327). A sender of any other
// Provider with no Connection is ErrNoConnection.
func (r *Resolver) catalogProvider(ctx context.Context, row *ent.Integration, config []byte) (providers.ID, error) {
	if row.ConnectionID != nil {
		return "", nil
	}
	var stored GenericSenderConfig
	if err := json.Unmarshal(config, &stored); err != nil {
		return "", fmt.Errorf("%w: read integration %d config: %w", ErrUnusableConfig, row.ID, err)
	}
	manifests, err := r.providerExecutor.ListProviders(ctx)
	if err != nil {
		return "", fmt.Errorf("list the providers to know whether integration %d's is Built-in: %w", row.ID, err)
	}
	builtIn := slices.ContainsFunc(manifests, func(m *integrationv1.ProviderManifest) bool {
		return m.GetProviderId() == string(stored.ProviderID) && m.GetBuiltIn()
	})
	if holdreason.HeldForNoConnection(false, builtIn) {
		return "", fmt.Errorf("integration %d, provider %q: %w", row.ID, stored.ProviderID, ErrNoConnection)
	}
	return stored.ProviderID, nil
}

// echoHeaders are the headers the manifest of the Provider gives its Inbound adapter for a sender's
// messages to carry; none when the Provider or the adapter is not listed.
func (r *Resolver) echoHeaders(ctx context.Context, provider providers.ID, adapter inboundadapter.Adapter) (EchoHeaders, error) {
	manifests, err := r.providerExecutor.ListProviders(ctx)
	if err != nil {
		return EchoHeaders{}, err
	}
	headers := func(in []*integrationv1.EchoHeader) []Header {
		out := make([]Header, len(in))
		for i, h := range in {
			out[i] = Header{Name: h.GetName(), Value: h.GetValue()}
		}
		return out
	}
	for _, m := range manifests {
		if m.GetProviderId() != string(provider) {
			continue
		}
		for _, a := range m.GetInboundAdapters() {
			if a.GetName() == string(adapter) {
				return EchoHeaders{MessageID: headers(a.GetMessageIdHeaders()), Origin: headers(a.GetOriginHeaders())}, nil
			}
		}
	}
	return EchoHeaders{}, nil
}
