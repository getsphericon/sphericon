package passkeys

import (
	"context"

	"github.com/getsphericon/sphericon/internal/domain/identity/users"
)

// Users is a port in front of another module of the core: its signature names users.
type Users interface {
	Prove(ctx context.Context, u *users.User) error
}

// Event is sealed: only a type that embeds Sealed has its unexported method.
type Event interface {
	Name() string
	sealed()
}

// Sealed gives a type the unexported method of Event.
type Sealed struct{}

func (Sealed) sealed() {}

// Module holds the port.
type Module struct{ users Users }

// New takes the port.
func New(u Users) *Module { return &Module{users: u} }

// Record takes a sealed interface.
func Record(e Event) {}

// cached is a variant of the port in the same package.
type cached struct{}

func (cached) Prove(context.Context, *users.User) error { return nil }

// Cached returns the variant: same package, passes.
func Cached() Users { return cached{} }

var _ Users = cached{}
