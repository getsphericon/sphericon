package exportstream

import (
	"context"
	"encoding/json"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/kernel/publicid"
)

// AuditSchema is the TypeSpec row schema (openapi component) an AuditRow encodes to.
const AuditSchema = "ExportAuditRow"

// AuditRow is one line of the Audit stream, the contract's ExportAuditRow: every key is
// always present, an absent value is null, ids are decimal strings like everywhere in /api.
// Entries are append-only, so a row is delivered once.
type AuditRow struct {
	ID         publicid.ID `json:"id"`
	OccurredAt time.Time   `json:"occurred_at"`
	ActorKind  string      `json:"actor_kind"`
	ActorID    *string     `json:"actor_id"`
	ActorName  *string     `json:"actor_name"`
	// The credential the actor acted with (ADR 0132), its columns null when it has none.
	CredentialKind       *string                    `json:"credential_kind"`
	CredentialTokenID    *string                    `json:"credential_token_id"`
	CredentialTokenName  *string                    `json:"credential_token_name"`
	CredentialClientName *string                    `json:"credential_client_name"`
	CredentialClientHost *string                    `json:"credential_client_host"`
	Action               string                     `json:"action"`
	TargetType           string                     `json:"target_type"`
	TargetID             *string                    `json:"target_id"`
	TargetName           *string                    `json:"target_name"`
	Diff                 map[string]json.RawMessage `json:"diff"`
	RequestID            *string                    `json:"request_id"`
	IP                   *string                    `json:"ip"`
	UserAgent            *string                    `json:"user_agent"`
	CreatedAt            time.Time                  `json:"created_at"`
	UpdatedAt            time.Time                  `json:"updated_at"`
}

// Position is the row's (updated_at, id).
func (r AuditRow) Position() Cursor { return Cursor{At: r.UpdatedAt, ID: int64(r.ID)} }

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
