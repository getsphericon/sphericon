package workspaceresultsunchecked

import (
	"context"

	"github.com/getsphericon/sphericon/ent/resultcredit"
	"github.com/getsphericon/sphericon/ent/scoped"
)

// MergeIn moves the merged Contact's history to the survivor under both Contact locks (ADR 0128).
func (m *Module) MergeIn(ctx context.Context, s *scoped.Scoped, from, to int64) error {
	return s.ResultCredit().Update().Where(resultcredit.ContactID(from)).SetContactID(to).Exec(ctx)
}
