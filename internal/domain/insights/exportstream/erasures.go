package exportstream

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/kernel/publicid"
)

// ErasuresSchema is the TypeSpec row schema (openapi component) an ErasureRow encodes to.
const ErasuresSchema = "ExportErasureRow"

// ErasureRow is one line of the Erasures stream, the contract's ExportErasureRow: the keys an
// Erasure matched on. Every key is always present, an absent value is null, ids are decimal
// strings like everywhere in /api. The hashes are SHA-256 as lowercase hex; the address and the
// phone themselves are never stored, so they cannot be here.
type ErasureRow struct {
	ID         publicid.ID  `json:"id"`
	ContactID  *publicid.ID `json:"contact_id"`
	SubjectID  string       `json:"subject_id"`
	VisitorIDs []string     `json:"visitor_ids"`
	EmailHash  *string      `json:"email_hash"`
	PhoneHash  *string      `json:"phone_hash"`
	ErasedAt   time.Time    `json:"erased_at"`
	CreatedAt  time.Time    `json:"created_at"`
	UpdatedAt  time.Time    `json:"updated_at"`
}

// Position is the row's (updated_at, id).
func (r ErasureRow) Position() Cursor { return Cursor{At: r.UpdatedAt, ID: int64(r.ID)} }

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
