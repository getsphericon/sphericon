package removals

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/insights/exportstream"
)

// RemovalRows fetches one page of the Workspace's Removals Export stream.
func (m *Module) RemovalRows(ctx context.Context, s *ent.Scoped, after exportstream.Cursor, n int) ([]exportstream.RemovalRow, error) {
	rows, err := s.Removal().Query().
		Where(predicate.Removal(exportstream.Seek(after))).
		Order(exportstream.Order).
		Limit(n).
		All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]exportstream.RemovalRow, len(rows))
	for i, r := range rows {
		out[i] = exportstream.RemovalRow{
			ID:         r.ID,
			Stream:     r.Stream,
			RowID:      r.RowID,
			RemovedAt:  r.RemovedAt.UTC(),
			CreatedAt:  r.CreatedAt.UTC(),
			UpdatedAt:  r.UpdatedAt.UTC(),
			WrittenXID: r.WrittenXid,
		}
	}
	return out, nil
}
