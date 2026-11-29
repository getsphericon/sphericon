package emailtemplates

import "context"

// Brands is a port whose signature names no other module.
type Brands interface {
	Brand(ctx context.Context, workspace string) (string, error)
}

type Module struct{ brands Brands }

func New(b Brands) *Module { return &Module{brands: b} }
