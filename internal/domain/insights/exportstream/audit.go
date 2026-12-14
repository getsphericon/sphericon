package exportstream

import (
	"context"
	"encoding/json"
	"time"

	"github.com/getsphericon/sphericon/ent"
)

// AuditSchema is the TypeSpec row schema (openapi component) an AuditRow encodes to.
const AuditSchema = "ExportAuditRow"

// AuditRow is one line of the Audit stream, the contract's ExportAuditRow: every key is
// always present, an absent value is null, ids are decimal strings like everywhere in /api.
// Entries are append-only, so a row is delivered once.
type AuditRow struct {
	ID         int64     `json:"id,string"`
	OccurredAt time.Time `json:"occurredAt"`
	ActorKind  string    `json:"actorKind"`
	ActorID    *string   `json:"actorId"`
	ActorName  *string   `json:"actorName"`
	// The credential the actor acted with (ADR 0132), its columns null when it has none.
	CredentialKind       *string                    `json:"credentialKind"`
	CredentialTokenID    *string                    `json:"credentialTokenId"`
	CredentialTokenName  *string                    `json:"credentialTokenName"`
	CredentialClientName *string                    `json:"credentialClientName"`
	CredentialClientHost *string                    `json:"credentialClientHost"`
	Action               string                     `json:"action"`
	TargetType           string                     `json:"targetType"`
	TargetID             *string                    `json:"targetId"`
	TargetName           *string                    `json:"targetName"`
	Diff                 map[string]json.RawMessage `json:"diff"`
	RequestID            *string                    `json:"requestId"`
	IP                   *string                    `json:"ip"`
	UserAgent            *string                    `json:"userAgent"`
	CreatedAt            time.Time                  `json:"createdAt"`
	UpdatedAt            time.Time                  `json:"updatedAt"`
	// WrittenXID is the transaction that last wrote the row, the cursor\'s position (ADR 0251); never encoded.
	WrittenXID uint64 `json:"-"`
}

// Position is the row's (written_xid, id).
func (r AuditRow) Position() Cursor { return Cursor{XID: r.WrittenXID, ID: r.ID} }

// AuditReader fetches the stream's rows from the Enterprise Edition.
type AuditReader interface {
	Licensed() bool
	AuditRows(ctx context.Context, s *ent.Scoped, after Cursor, limit int) ([]AuditRow, error)
}

// Audit serves a page of the Workspace's Audit stream. It needs the `audit` license as well as
// `export`, since the entries themselves are an Enterprise feature: without it the stream is
// ErrNotOffered, like the Audit log read is without its license.
func (st *Streams) Audit(ctx context.Context, s *ent.Scoped, token string, limit int) (Page, error) {
	if !st.offered() || st.audit == nil || !st.audit.Licensed() {
		return Page{}, ErrNotOffered
	}
	return Read(token, limit, func(after Cursor, n int) ([]AuditRow, error) {
		return st.audit.AuditRows(ctx, s, after, n)
	})
}
