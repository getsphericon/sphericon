package integrations

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
)

// providerKind is what a Provider's manifest makes of the life of its senders (genericKind): the
// Inbound adapter the app sets up itself, the Provider's own send rate, and how a Provider that
// posts to the sender's hook is pointed at it and let go of. Create, Update, RotateKey, the
// deletion and the reads take it from genericKind, never from a branch of their own on the Provider.
type providerKind struct {
	// adapters is the Inbound adapter the app sets up itself for the provider, if any (ADR 0254).
	adapters adapterRule
	// perSecond is the provider's own send rate, stored as its side of the Provider limit (ADR
	// 0023) when the Integration is created and whenever its hook connects it again; nil: the
	// provider reports none this way.
	perSecond *int
	// hooked is the Provider the app points at the Integration's hook itself; nil for one that is
	// pointed by the customer or posts nothing, and for SMS (genericKind).
	hooked *hooked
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
	afterCommit func(ctx context.Context, s *scoped.Scoped, saved *ent.Integration)
}
