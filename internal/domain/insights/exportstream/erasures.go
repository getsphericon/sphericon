package exportstream

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// ErasuresSchema is the TypeSpec row schema (openapi component) an ErasureRow encodes to.
const ErasuresSchema = "ExportErasureRow"

// ErasureRow is one line of the Erasures stream, the contract's ExportErasureRow: the keys an
// Erasure matched on. Every key is always present, an absent value is null, ids are decimal
// strings like everywhere in /api. The hashes are SHA-256 as lowercase hex; the address and the
// phone themselves are never stored, so they cannot be here.
type ErasureRow struct {
	ID        int64                      `json:"id,string"`
	ContactID *int64                     `json:"contactId,string"`
	SubjectID string                     `json:"subjectId"`
	Visitors  []visitornamespace.Visitor `json:"visitors"`
	EmailHash *string                    `json:"emailHash"`
	PhoneHash *string                    `json:"phoneHash"`
	ErasedAt  time.Time                  `json:"erasedAt"`
	CreatedAt time.Time                  `json:"createdAt"`
	UpdatedAt time.Time                  `json:"updatedAt"`
	// WrittenXID is the transaction that last wrote the row, the cursor\'s position (ADR 0251); never encoded.
	WrittenXID uint64 `json:"-"`
}

// Position is the row's (written_xid, id).
func (r ErasureRow) Position() Cursor { return Cursor{XID: r.WrittenXID, ID: r.ID} }

// ErasureReader fetches the stream's rows from the Enterprise Edition.
type ErasureReader interface {
	ErasureRows(ctx context.Context, s *ent.Scoped, after Cursor, limit int) ([]ErasureRow, error)
}

// Erasures serves a page of the Workspace's Erasures stream.
func (st *Streams) Erasures(ctx context.Context, s *ent.Scoped, token string, limit int) (Page, error) {
	if !st.offered() || st.erasures == nil {
		return Page{}, ErrNotOffered
	}
	return Read(token, limit, func(after Cursor, n int) ([]ErasureRow, error) {
		return st.erasures.ErasureRows(ctx, s, after, n)
	})
}
