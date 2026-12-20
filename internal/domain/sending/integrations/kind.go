package integrations

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// providerKind is what the life of an Integration does differently per provider: the Inbound
// adapter the app sets up itself, the provider's own send rate, how a stored config is
// shown, and how a provider that posts to the Integration's hook is
// pointed at it and let go of. Create, Update, RegenerateKey, the
// deletion and the reads take it from kindOf, never from a branch of their own on the provider.
type providerKind struct {
	// adapters is the Inbound adapter the app sets up itself for the provider, if any (ADR 0254).
	adapters adapterRule
	// perSecond is the provider's own send rate, stored as its side of the Provider limit (ADR
	// 0023) when the Integration is created and whenever its hook connects it again; nil: the
	// provider reports none this way.
	perSecond *int
	// redact is the read side of a stored config.
	redact func(plaintext []byte) (RedactedConfig, error)
	// hook points the provider at the Integration's hook, for a provider the app points itself;
	// nil for one that is pointed by the customer or posts nothing.
	hook *hookLink
	// repoint points a stored Integration's provider at the hook of a new key, and returns the
	// sealed config to store, nil when it is unchanged; nil: the provider is not pointed by the app.
	repoint func(m *Module, ctx context.Context, s *ent.Scoped, row *ent.Integration, key string) (*string, error)
	// held lets go of what an Integration holds of its provider when it is deleted; nil: it holds
	// nothing a deletion releases.
	held *heldHook
}

// hookLink points the provider at the hook of an Integration, before the save that needs it
// commits: a provider's refusal refuses the save.
type hookLink struct {
	// connect points the provider of a new Integration at the hook, and returns the config to
	// store and what undoes the connection when the save then fails (nil: nothing).
	connect func(m *Module, ctx context.Context, s *ent.Scoped, c connection) (plaintext []byte, undo func(), err error)
	// edit validates an Update's config and connects the provider as the edit asks.
	edit func(m *Module, ctx context.Context, s *ent.Scoped, row *ent.Integration, in UpdateInput) (configEdit, error)
}

// heldHook is what an Integration holds of its provider while it lives: holds reports whether a
// deletion of it must let go (HoldsWebhook), and release lets go once the deletion committed
// (ReleaseWebhook).
type heldHook struct {
	holds   func(row *ent.Integration) bool
	release func(m *Module, ctx context.Context, s *ent.Scoped, row *ent.Integration) error
}

// connection is what a new Integration's provider is connected with: the config encode made, the
// hook's key, the settings the app generated for the Integration's adapter and whether it is
// created enabled.
type connection struct {
	plaintext    []byte
	connectionID *int64
	key          *string
	settings     inbound.Input
	enabled      bool
}

// configEdit is what an Update leaves to do with the config: the sealed config to store (nil:
// unchanged), whether the provider was connected again (its own rate is stored anew), and what to
// do once the save commits (nil: nothing).
type configEdit struct {
	sealed      *string
	connected   bool
	afterCommit func(ctx context.Context, s *ent.Scoped, saved *ent.Integration)
}

// kindOf is the provider's kind; a value that names no provider is errUnknownProvider.
func kindOf(p providers.Provider) (providerKind, error) {
	switch p {
	case providers.Telegram:
		return providerKind{
			// A Telegram Integration always reads its bot's updates with its one adapter, its webhook
			// secret generated here (ADR 0254).
			adapters:  adapterRule{fixed: telegramAdapter, generate: telegramSettings},
			perSecond: new(telegramPerSecond),
			redact:    redactTelegram,
			hook: &hookLink{
				connect: (*Module).connectTelegram, edit: (*Module).editTelegram,
			},
			repoint: (*Module).repointTelegram,
			held:    &heldHook{holds: holdsTelegramWebhook, release: (*Module).releaseTelegramWebhook},
		}, nil
	case providers.SMS:
		return providerKind{redact: redactSMS, repoint: (*Module).repointSMSCallback}, nil
	case providers.Generic:
		return providerKind{redact: redactGeneric}, nil
	case providers.SMTP, providers.SES:
		// Their senders are generic ones now (ADR 0319); none is stored under these providers.
		return providerKind{}, errUnknownProvider
	}
	return providerKind{}, errUnknownProvider
}

// heldOf is what an Integration of the provider holds of it while it lives: nil when nothing, or
// for a value that names no provider.
func heldOf(p providers.Provider) *heldHook {
	kind, err := kindOf(p)
	if err != nil {
		return nil
	}
	return kind.held
}

// ConfigKind names what a stored config is.
type ConfigKind string

// The kinds a config reads as, named as the contract names them.
const (
	KindTelegram ConfigKind = "telegram"
	KindSMS      ConfigKind = "connectedSms"
	KindGeneric  ConfigKind = "generic"
)

// Kind is the kind of the config a read returns; empty when it holds none.
func (c RedactedConfig) Kind() ConfigKind {
	switch {
	case c.Telegram != nil:
		return KindTelegram
	case c.SMS != nil:
		return KindSMS
	case c.Generic != nil:
		return KindGeneric
	}
	return ""
}
