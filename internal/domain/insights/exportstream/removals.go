package exportstream

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
)

// RemovalsSchema is the TypeSpec row schema (openapi component) a RemovalRow encodes to.
const RemovalsSchema = "ExportRemovalRow"

// RemovalRow is one line of the Removals stream, the contract's ExportRemovalRow: a row of another
// stream that was deleted (ADR 0246). Every key is always present, ids are decimal strings like
// everywhere in /api.
type RemovalRow struct {
	ID        int64     `json:"id,string"`
	Stream    string    `json:"stream"`
	RowID     int64     `json:"rowId,string"`
	RemovedAt time.Time `json:"removedAt"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Position is the row's (updated_at, id).
func (r RemovalRow) Position() Cursor { return Cursor{At: r.UpdatedAt, ID: r.ID} }

// RemovalReader fetches the stream's rows from the Enterprise Edition.
type RemovalReader interface {
	RemovalRows(ctx context.Context, s *ent.Scoped, after Cursor, limit int) ([]RemovalRow, error)
}

// Removals serves a page of the Workspace's Removals stream.
func (st *Streams) Removals(ctx context.Context, s *ent.Scoped, token string, limit int) (Page, error) {
	if !st.offered() || st.removals == nil {
		return Page{}, ErrNotOffered
	}
	return Read(token, limit, func(after Cursor, n int) ([]RemovalRow, error) {
		return st.removals.RemovalRows(ctx, s, after, n)
	})
}
