// Package bindingsunchecked holds the bindings writes that only a use case coordinates (ADR 0110).
package bindingsunchecked

import (
	"context"

	"github.com/getsphericon/sphericon/ent/binding"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/starttoken"
)

// Module moves the owner's rows in a Contact merge.
type Module struct{}

// New builds the unchecked operations.
func New() *Module { return &Module{} }

// MergeIn moves the merged Contact's history to the survivor under both Contact locks (ADR 0128).
func (m *Module) MergeIn(ctx context.Context, s *scoped.Scoped, from, to int64) error {
	if err := s.Binding().Update().Where(binding.ContactID(from)).SetContactID(to).Exec(ctx); err != nil {
		return err
	}
	return s.StartToken().Update().Where(starttoken.ContactID(from)).SetContactID(to).Exec(ctx)
}
