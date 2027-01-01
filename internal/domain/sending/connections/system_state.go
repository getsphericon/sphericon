package connections

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionsystemstate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
)

// What the app writes about a Connection for itself (ADR 0168) lives in the Connection's system
// state, so that a token refresh or a store synchronization moves no revision a member's edit names
// and leaves no Audit entry.

var _ = db.Declare(
	db.Fault("connection_system_state_connection_id_key", "a system state is written by an upsert on its Connection (writeSystemState)"),
)

// writeSystemState writes the system state of the Connection id on the transaction s, making its row
// the first time: set sets the values on the row, and keep names those a row already there takes.
func writeSystemState(ctx context.Context, s *scoped.Scoped, id int64,
	set func(*scoped.ConnectionSystemStateScopedCreate), keep func(*scoped.ConnectionSystemStateScopedUpsert),
) error {
	create := s.ConnectionSystemState().Create().SetConnectionID(id)
	set(create)
	return create.OnConflictColumns(connectionsystemstate.FieldConnectionID).
		Update(func(u *scoped.ConnectionSystemStateScopedUpsert) {
			keep(u)
			u.UpdateUpdatedAt()
		}).Exec(ctx)
}

// writeStoreSync records that a store of the Connection was synchronized now.
func (m *Module) writeStoreSync(ctx context.Context, s *scoped.Scoped, id int64) error {
	return writeSystemState(ctx, s, id,
		func(c *scoped.ConnectionSystemStateScopedCreate) { c.SetLastStoreSyncAt(m.now()) },
		func(u *scoped.ConnectionSystemStateScopedUpsert) { u.UpdateLastStoreSyncAt() })
}

// writeRefreshedGrant keeps the OAuth grant a refresh brought.
func writeRefreshedGrant(ctx context.Context, s *scoped.Scoped, id int64, sealed string) error {
	return writeSystemState(ctx, s, id,
		func(c *scoped.ConnectionSystemStateScopedCreate) { c.SetRefreshedAuthorizationEncrypted(sealed) },
		func(u *scoped.ConnectionSystemStateScopedUpsert) { u.UpdateRefreshedAuthorizationEncrypted() })
}

// dropRefreshedGrant drops what refreshes brought, when the grant they were of is replaced or ends.
func dropRefreshedGrant(ctx context.Context, s *scoped.Scoped, id int64) error {
	_, err := s.ConnectionSystemState().Update().Where(connectionsystemstate.ConnectionID(id)).
		ClearRefreshedAuthorizationEncrypted().Save(ctx)
	return err
}

// openGrant opens the OAuth grant of row as it serves now: what the last refresh of the authorization
// on the row brought, else that authorization. A refresh of another authorization is not of this
// grant: a release that knows no system state replaced the row's (ADR 0368). A blank row is a grant
// that was revoked. row is read with its system state.
func (m *Module) openGrant(row *ent.Connection) (oauthAuthorization, error) {
	authorized, err := m.openOAuth(row.AuthorizationEncrypted)
	state := row.Edges.SystemState
	if err != nil || state == nil || state.RefreshedAuthorizationEncrypted == "" {
		return authorized, err
	}
	refreshed, err := m.openOAuth(state.RefreshedAuthorizationEncrypted)
	if err != nil || refreshed.RefreshOf != grantDigest(authorized) {
		return authorized, err
	}
	return refreshed, nil
}

// grantDigest names an authorization by its tokens, the same under any encryption key.
func grantDigest(authorization oauthAuthorization) string {
	sum := sha256.Sum256([]byte(authorization.AccessToken + "\x00" + authorization.RefreshToken))
	return hex.EncodeToString(sum[:])
}
