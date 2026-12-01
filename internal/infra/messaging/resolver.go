package messaging

import (
	"context"
	"errors"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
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

// sender decrypts the config of row, the Integration supplied by the caller, and
// builds a ready sender of row's Channel (Catalog.Build). Returns ErrNoProvider when row is nil,
// and ErrUnusableConfig when its configuration does not decrypt or does not build.
func (r *Resolver) sender(s *ent.Scoped, row *ent.Integration) (any, error) {
	if row == nil {
		return nil, ErrNoProvider
	}

	config, err := r.cipher.Decrypt(row.ConfigEncrypted)
	if err != nil {
		return nil, fmt.Errorf("%w: decrypt integration %d config: %w", ErrUnusableConfig, row.ID, err)
	}
	var deps Deps
	if r.capturers != nil {
		deps.Capturer = r.capturers(s, row.ID)
	}
	built, err := r.catalog.Build(row.Provider, config, deps)
	if err != nil {
		return nil, fmt.Errorf("%w: build integration %d sender: %w", ErrUnusableConfig, row.ID, err)
	}
	return built, nil
}

// EmailSender is the sender of an email Integration, typed: the sender of an Integration of
// another Channel sends no email and is an error.
func (r *Resolver) EmailSender(_ context.Context, s *ent.Scoped, row *ent.Integration) (EmailSender, error) {
	built, err := r.sender(s, row)
	if err != nil {
		return nil, err
	}
	return as[EmailSender](built, "integration %d of channel %q sends no email", row.ID, row.Channel)
}

// TelegramBot is the sender of a Telegram Integration, typed: the sender of an Integration of
// another Channel is no bot and is an error.
func (r *Resolver) TelegramBot(_ context.Context, s *ent.Scoped, row *ent.Integration) (TelegramBot, error) {
	built, err := r.sender(s, row)
	if err != nil {
		return nil, err
	}
	return as[TelegramBot](built, "integration %d of channel %q is no Telegram bot", row.ID, row.Channel)
}

// SMSSender is the sender of an SMS Integration, typed: the sender of an Integration of another
// Channel sends no text and is an error.
func (r *Resolver) SMSSender(_ context.Context, s *ent.Scoped, row *ent.Integration) (SMSSender, error) {
	built, err := r.sender(s, row)
	if err != nil {
		return nil, err
	}
	return as[SMSSender](built, "integration %d of channel %q sends no SMS", row.ID, row.Channel)
}
