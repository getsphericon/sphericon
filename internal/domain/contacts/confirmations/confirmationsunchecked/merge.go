package confirmationsunchecked

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
)

// MergeIn moves the merged Contact's history to the survivor under both Contact locks (ADR 0128).
func (m *Module) MergeIn(ctx context.Context, s *ent.Scoped, from, to int64) error {
	return s.Confirmation().Update().Where(confirmation.ContactID(from)).SetContactID(to).Exec(ctx)
}
