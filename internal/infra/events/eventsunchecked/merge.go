package eventsunchecked

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
)

// MergeIn moves the merged Contact's history to the survivor under both Contact locks (ADR 0128).
func (m *Module) MergeIn(ctx context.Context, s *ent.Scoped, from, to int64) error {
	return s.Event().Update().Where(event.ContactID(from)).SetContactID(to).Exec(ctx)
}
