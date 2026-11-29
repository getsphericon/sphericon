package instancestates

import "context"

// ReleaseSource fronts an outside party.
type ReleaseSource interface {
	Latest(ctx context.Context) (string, error)
}

type Module struct{ source ReleaseSource }

func New(s ReleaseSource) *Module { return &Module{source: s} }
