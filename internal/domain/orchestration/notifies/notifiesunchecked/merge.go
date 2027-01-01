// Package notifiesunchecked holds the notifies writes that only a use case coordinates (ADR 0110).
package notifiesunchecked

import (
	"context"

	"github.com/getsphericon/sphericon/ent/notify"
	"github.com/getsphericon/sphericon/ent/scoped"
)

// Module moves the owner's rows in a Contact merge.
type Module struct{}

// New builds the unchecked operations.
func New() *Module { return &Module{} }

// MergeIn moves the merged Contact's history to the survivor under both Contact locks (ADR 0128).
func (m *Module) MergeIn(ctx context.Context, s *scoped.Scoped, from, to int64) error {
	return s.Notify().Update().Where(notify.ContactID(from)).SetContactID(to).Exec(ctx)
}
