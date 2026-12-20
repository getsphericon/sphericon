package integrations

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
)

// providerKind is what a Provider's manifest makes of the life of its senders (genericKind): the
// Inbound adapter the app sets up itself, the Provider's own send rate, and how a Provider that
// posts to the sender's hook is pointed at it and let go of. Create, Update, RegenerateKey, the
// deletion and the reads take it from genericKind, never from a branch of their own on the Provider.
type providerKind struct {
	// adapters is the Inbound adapter the app sets up itself for the provider, if any (ADR 0254).
	adapters adapterRule
	// perSecond is the provider's own send rate, stored as its side of the Provider limit (ADR
	// 0023) when the Integration is created and whenever its hook connects it again; nil: the
	// provider reports none this way.
	perSecond *int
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
// deletion of it must let go (Module.HoldsWebhook), and release lets go once the deletion committed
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
