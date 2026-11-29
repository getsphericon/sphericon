package login

import "context"

// Store is listed: the User and the Staff member sign-ins implement it.
type Store[P any] interface {
	Lookup(ctx context.Context, address string) (P, bool, error)
}

type Config[P any] struct {
	Store Store[P]
}

type Module[P any] struct{ store Store[P] }

func New[P any](c Config[P]) *Module[P] { return &Module[P]{store: c.Store} }
