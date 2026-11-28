package messaging

import (
	"context"
	"errors"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/kernel/channels"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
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
	cipher    *secrets.Cipher
	catalog   *Catalog
	capturers func(s *ent.Scoped, integrationID int64) Capturer
}

// ResolverOption configures a Resolver.
type ResolverOption func(*Resolver)

// WithCapturers binds the Capturer a provider builder receives to the Workspace's scoped
// handle and to the Integration the sender is built for.
func WithCapturers(bind func(s *ent.Scoped, integrationID int64) Capturer) ResolverOption {
	return func(r *Resolver) { r.capturers = bind }
}

// NewResolver wires the resolver.
func NewResolver(cipher *secrets.Cipher, catalog *Catalog, opts ...ResolverOption) *Resolver {
	r := &Resolver{cipher: cipher, catalog: catalog}
	for _, o := range opts {
		o(r)
	}
	return r
}

// Sender decrypts the config of row, an Integration the caller resolved with Integration, and
// builds a ready sender of row's Channel (Catalog.Build). Returns ErrNoProvider when row is nil,
// and ErrUnusableConfig when its configuration does not decrypt or does not build.
func (r *Resolver) Sender(_ context.Context, s *ent.Scoped, row *ent.Integration) (any, error) {
	if row == nil {
		return nil, ErrNoProvider
	}

	config, err := r.cipher.Decrypt(row.ConfigEncrypted)
	if err != nil {
		return nil, fmt.Errorf("%w: decrypt integration %d config: %w", ErrUnusableConfig, row.ID, err)
	}
	deps := Deps{DKIMKeys: NewDKIMKeys(s, r.cipher)}
	if r.capturers != nil {
		deps.Capturer = r.capturers(s, row.ID)
	}
	built, err := r.catalog.Build(row.Provider, config, deps)
	if err != nil {
		return nil, fmt.Errorf("%w: build integration %d sender: %w", ErrUnusableConfig, row.ID, err)
	}
	return built, nil
}

// EmailSender is Sender for an email Integration, typed: the sender of an Integration of another
// Channel sends no email and is an error.
func (r *Resolver) EmailSender(ctx context.Context, s *ent.Scoped, row *ent.Integration) (EmailSender, error) {
	built, err := r.Sender(ctx, s, row)
	if err != nil {
		return nil, err
	}
	sender, ok := built.(EmailSender)
	if !ok {
		return nil, fmt.Errorf("integration %d of channel %q sends no email", row.ID, row.Channel)
	}
	return sender, nil
}

// TelegramBot is Sender for a Telegram Integration, typed: the sender of an Integration of another
// Channel is no bot and is an error.
func (r *Resolver) TelegramBot(ctx context.Context, s *ent.Scoped, row *ent.Integration) (TelegramBot, error) {
	built, err := r.Sender(ctx, s, row)
	if err != nil {
		return nil, err
	}
	bot, ok := built.(TelegramBot)
	if !ok {
		return nil, fmt.Errorf("integration %d of channel %q is no Telegram bot", row.ID, row.Channel)
	}
	return bot, nil
}

// SMSSender is Sender for an SMS Integration, typed: the sender of an Integration of another
// Channel sends no text and is an error.
func (r *Resolver) SMSSender(ctx context.Context, s *ent.Scoped, row *ent.Integration) (SMSSender, error) {
	built, err := r.Sender(ctx, s, row)
	if err != nil {
		return nil, err
	}
	sender, ok := built.(SMSSender)
	if !ok {
		return nil, fmt.Errorf("integration %d of channel %q sends no SMS", row.ID, row.Channel)
	}
	return sender, nil
}

// DefaultEmailIntegration is the Workspace's default, enabled email Integration. It returns
// ErrNoProvider when there is none.
func DefaultEmailIntegration(ctx context.Context, s *ent.Scoped) (*ent.Integration, error) {
	return Integration(ctx, s, channels.Email, nil)
}

// IntegrationKept reports whether the Workspace has a kept Integration with the id: new work
// may name it. An archived one leaves new work (ADR 0049), though work already naming it keeps
// it as history, and one of another Workspace is not there. It says nothing of whether the
// Integration can send: the Send route of outbound decides that, for a send and for the moments
// that arm one (an Automation's Publish, a Broadcast's Schedule).
func IntegrationKept(ctx context.Context, s *ent.Scoped, id int64) (bool, error) {
	return s.Integration().Query().Where(integration.ID(id)).Exist(ctx)
}

// KeptIntegrationOn reports whether the Workspace has a kept Integration with the id on channel:
// work on that Channel may name it (IntegrationKept), and work on another Channel never does
// (ADR 0074). Like IntegrationKept it says nothing of whether the Integration can send.
func KeptIntegrationOn(ctx context.Context, s *ent.Scoped, channel channels.Channel, id int64) (bool, error) {
	return s.Integration().Query().
		Where(integration.ID(id), integration.ChannelEQ(channel)).
		Exist(ctx)
}

// HasIntegrationOn reports whether the Workspace has any kept Integration on channel, enabled or
// not: whether work on that Channel has anything it could ever send through.
func HasIntegrationOn(ctx context.Context, s *ent.Scoped, channel channels.Channel) (bool, error) {
	return s.Integration().Query().Where(integration.ChannelEQ(channel)).Exist(ctx)
}

// Integration is the enabled Integration of channel that a send on that Channel goes through
// (Through): the one named by id, or the Channel's default when id is nil. A disabled one is
// ErrNoProvider, never the default in its place. A send asks the Send route of outbound
// (outboundmessages.Module.Route), which reads it, never this directly.
func Integration(ctx context.Context, s *ent.Scoped, channel channels.Channel, id *int64) (*ent.Integration, error) {
	row, err := Through(ctx, s, channel, id)
	if err != nil {
		return nil, err
	}
	if !row.Enabled {
		return nil, ErrNoProvider
	}
	return row, nil
}

// Through is the Integration of channel that work on that Channel naming id goes through, enabled
// or not: the one named by id, or the Channel's default when id is nil. A named Integration that is
// discarded or of another Channel is ErrNoProvider, never the default in its place: no send goes
// through another Channel's Integration (ADR 0079). It is the one answer both a send (Integration)
// and the Live use of an Integration or a Sending domain (ADR 0099) read: a disabled Integration
// still carries the work that names it once it is enabled again.
func Through(ctx context.Context, s *ent.Scoped, channel channels.Channel, id *int64) (*ent.Integration, error) {
	which := integration.IsDefault(true)
	if id != nil {
		which = integration.ID(*id)
	}
	row, err := s.Integration().Query().
		Where(integration.ChannelEQ(channel), which).
		WithProviderState().
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, ErrNoProvider
	}
	return row, err
}

// Throughs answers Through once per Channel and named Integration, for a read that routes many
// sends at once (the Live use of a Workspace, ADR 0099).
type Throughs struct {
	s    *ent.Scoped
	seen map[throughKey]*ent.Integration
}

type throughKey struct {
	ch channels.Channel
	id int64
}

// NewThroughs answers Through over s.
func NewThroughs(s *ent.Scoped) *Throughs {
	return &Throughs{s: s, seen: map[throughKey]*ent.Integration{}}
}

// Of is Through of the Channel and the Integration id names, nil when the send goes through none
// (ErrNoProvider): it names one that is gone or of another Channel, or names none while its Channel
// has no default.
func (t *Throughs) Of(ctx context.Context, ch channels.Channel, id *int64) (*ent.Integration, error) {
	key := throughKey{ch: ch}
	if id != nil {
		key.id = *id
	}
	if integ, seen := t.seen[key]; seen {
		return integ, nil
	}
	integ, err := Through(ctx, t.s, ch, id)
	if err != nil && !errors.Is(err, ErrNoProvider) {
		return nil, err
	}
	t.seen[key] = integ
	return integ, nil
}
