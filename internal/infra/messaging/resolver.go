package messaging

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// ErrNoProvider is returned when a workspace has no enabled default provider for
// the requested channel.
var ErrNoProvider = errors.New("no default provider configured")

// ErrUnusableConfig means an Integration whose stored row builds no sender: its configuration does
// not decrypt under the Instance's key, or does not hold what a sender of its Channel is built from.
// The Integration sends nothing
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

// Resolver builds the sender of an Integration, typed by its Channel: it opens the stored
// configuration, authorizes the account and holds the two to one settings version.
type Resolver struct {
	cipher       *secrets.Cipher
	executor     providerexec.Executor
	authorize    func(context.Context, *ent.Scoped, int64) (AccountAuthorization, error)
	builtIn      BuiltIn
	sealedConfig SealedConfig
}

// ResolverOption configures a Resolver.
type ResolverOption func(*Resolver)

// BuiltIn builds the email sender of a Built-in provider, which has no account (ADR 0327), for the
// Integration id of the Workspace of s.
type BuiltIn func(s *ent.Scoped, id int64, config GenericSenderConfig) (EmailSender, error)

// WithBuiltIn lets the Resolver build the senders of the Built-in provider. Without it they are
// ErrUnusableConfig.
func WithBuiltIn(build BuiltIn) ResolverOption {
	return func(r *Resolver) { r.builtIn = build }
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
func NewResolver(cipher *secrets.Cipher, executor providerexec.Executor, authorize func(context.Context, *ent.Scoped, int64) (AccountAuthorization, error), opts ...ResolverOption) *Resolver {
	r := &Resolver{cipher: cipher, executor: executor, authorize: authorize}
	for _, o := range opts {
		o(r)
	}
	return r
}

// EmailSender is the sender of an email Integration, which counts its outcomes.
func (r *Resolver) EmailSender(ctx context.Context, s *ent.Scoped, row *ent.Integration) (EmailSender, error) {
	config, account, err := r.open(ctx, s, row, channels.Email)
	if errors.Is(err, ErrNoConnection) {
		return r.builtInSender(ctx, s, row.ID, config)
	}
	if err != nil {
		return nil, err
	}
	var address emailaddress.Address
	if err := address.UnmarshalText([]byte(config.Address)); err != nil {
		return nil, fmt.Errorf("%w: address of integration %d: %w", ErrUnusableConfig, row.ID, err)
	}
	echo, err := r.echoOf(ctx, row, account.Provider)
	if err != nil {
		return nil, err
	}
	return instrumentedSender{provider: account.Provider, EmailSender: ExecutorEmailSender{
		Address: address, Name: config.FromName, Settings: config.Values,
		Authorization: account, Executor: r.executor, Echo: echo,
	}}, nil
}

// builtInSender is the sender of the Integration id, which has no Connection: ErrNoConnection unless
// its Provider is a Built-in provider by its manifest (ADR 0319, ADR 0327).
func (r *Resolver) builtInSender(ctx context.Context, s *ent.Scoped, id int64, config GenericSenderConfig) (EmailSender, error) {
	manifest, _, err := providerexecutor.Manifest(ctx, r.executor, string(config.ProviderID))
	if err != nil {
		return nil, fmt.Errorf("list the providers to know whether integration %d's is Built-in: %w", id, err)
	}
	if holdreason.HeldForNoConnection(false, manifest.GetBuiltIn()) {
		return nil, fmt.Errorf("integration %d, provider %q: %w", id, config.ProviderID, ErrNoConnection)
	}
	if r.builtIn == nil {
		return nil, fmt.Errorf("%w: no Built-in provider builds the sender of integration %d", ErrUnusableConfig, id)
	}
	sender, err := r.builtIn(s, id, config)
	if err != nil {
		return nil, fmt.Errorf("%w: build integration %d sender: %w", ErrUnusableConfig, id, err)
	}
	return instrumentedSender{provider: config.ProviderID, EmailSender: sender}, nil
}

// SMSSender is the sender of an SMS Integration.
func (r *Resolver) SMSSender(ctx context.Context, s *ent.Scoped, row *ent.Integration) (SMSSender, error) {
	config, account, err := r.openNumber(ctx, s, row, channels.SMS)
	if err != nil {
		return nil, err
	}
	return ExecutorSMSSender{Settings: config.Values, Authorization: account, Executor: r.executor, CallbackSetup: config.CallbackSetup}, nil
}

// WhatsAppSender is the sender of a WhatsApp Integration.
func (r *Resolver) WhatsAppSender(ctx context.Context, s *ent.Scoped, row *ent.Integration) (WhatsAppSender, error) {
	config, account, err := r.openNumber(ctx, s, row, channels.WhatsApp)
	if err != nil {
		return nil, err
	}
	return ExecutorWhatsAppSender{Settings: config.Values, Authorization: account, Executor: r.executor}, nil
}

// TelegramBot is the bot of a Telegram Integration.
func (r *Resolver) TelegramBot(ctx context.Context, s *ent.Scoped, row *ent.Integration) (TelegramBot, error) {
	_, account, err := r.open(ctx, s, row, channels.Telegram)
	if err != nil {
		return nil, err
	}
	return ExecutorTelegramBot{Authorization: account, Executor: r.executor}, nil
}

// openNumber is open for a Channel whose sender is a number or a name saved with it.
func (r *Resolver) openNumber(ctx context.Context, s *ent.Scoped, row *ent.Integration, channel channels.Channel) (GenericSenderConfig, AccountAuthorization, error) {
	config, account, err := r.open(ctx, s, row, channel)
	if err == nil && config.Address == "" {
		err = fmt.Errorf("%w: integration %d has no address", ErrUnusableConfig, row.ID)
	}
	return config, account, err
}

// open reads what the sender of row is built from: its config and the authorization of its account,
// in one settings version. ErrNoProvider when row is nil, ErrNoConnection, with the config, when it
// has no account, and an error when it is an Integration of another Channel.
func (r *Resolver) open(ctx context.Context, s *ent.Scoped, row *ent.Integration, channel channels.Channel) (config GenericSenderConfig, account AccountAuthorization, err error) {
	if row == nil {
		return config, account, ErrNoProvider
	}
	if row.Channel != channel {
		return config, account, fmt.Errorf("integration %d of channel %q does not send on %q", row.ID, row.Channel, channel)
	}
	if config, err = r.read(row.ID, row.ConfigEncrypted); err != nil {
		return config, account, err
	}
	if row.ConnectionID == nil {
		return config, account, fmt.Errorf("integration %d, provider %q: %w", row.ID, config.ProviderID, ErrNoConnection)
	}
	if account, err = r.authorize(ctx, s, *row.ConnectionID); err != nil {
		return config, account, err
	}
	if account.Provider == "" {
		return config, account, fmt.Errorf("%w: the account of integration %d names no provider", ErrUnusableConfig, row.ID)
	}
	config, err = r.inVersion(ctx, s, row.ID, config, account.SettingsVersion)
	return config, account, err
}

// read is the config of the Integration id, ErrUnusableConfig when sealed does not open.
func (r *Resolver) read(id int64, sealed string) (GenericSenderConfig, error) {
	raw, err := r.cipher.Decrypt(sealed)
	if err != nil {
		return GenericSenderConfig{}, fmt.Errorf("%w: decrypt integration %d config: %w", ErrUnusableConfig, id, err)
	}
	var config GenericSenderConfig
	if err := json.Unmarshal(raw, &config); err != nil {
		return GenericSenderConfig{}, fmt.Errorf("%w: read integration %d config: %w", ErrUnusableConfig, id, err)
	}
	return config, nil
}

// inVersion is the config of the Integration id in the settings version of its account, which a
// send carries with both (ADR 0349). The config and the account are read one after the other, so a
// rewrite may commit between them: a config of another version is read once more, and one still
// apart from its account is not sent through.
func (r *Resolver) inVersion(ctx context.Context, s *ent.Scoped, id int64, config GenericSenderConfig, version uint32) (GenericSenderConfig, error) {
	for reread := false; ; reread = true {
		if config.SettingsVersion == 0 || config.SettingsVersion == version {
			return config, nil
		}
		if reread || r.sealedConfig == nil {
			return GenericSenderConfig{}, fmt.Errorf("integration %d: %w: its values are of version %d and its account of %d", id, ErrSettingsUnusable, config.SettingsVersion, version)
		}
		sealed, err := r.sealedConfig(ctx, s, id)
		if err != nil {
			return GenericSenderConfig{}, fmt.Errorf("read integration %d again: %w", id, err)
		}
		if config, err = r.read(id, sealed); err != nil {
			return GenericSenderConfig{}, err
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

// echoHeaders are the headers the manifest of the Provider gives its Inbound adapter for a sender's
// messages to carry; none when the Provider or the adapter is not listed.
func (r *Resolver) echoHeaders(ctx context.Context, provider providers.ID, adapter inboundadapter.Adapter) (EchoHeaders, error) {
	manifest, _, err := providerexecutor.Manifest(ctx, r.executor, string(provider))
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
	for _, a := range manifest.GetInboundAdapters() {
		if a.GetName() == string(adapter) {
			return EchoHeaders{MessageID: headers(a.GetMessageIdHeaders()), Origin: headers(a.GetOriginHeaders())}, nil
		}
	}
	return EchoHeaders{}, nil
}
