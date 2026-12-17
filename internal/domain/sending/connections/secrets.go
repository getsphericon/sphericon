package connections

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
)

// SecretSweeps rewraps stored authorizations across Workspaces during key rotation.
func SecretSweeps(c *ent.Unscoped) []secrets.Sweep {
	return []secrets.Sweep{{
		Column: connection.Table + "." + connection.FieldAuthorizationEncrypted,
		Page: func(ctx context.Context, after int64, n int) ([]secrets.Stored, error) {
			rows, err := c.Connection.Query().Where(connection.IDGT(after)).
				Order(ent.Asc(connection.FieldID)).Limit(n).All(ctx)
			return lo.Map(rows, func(row *ent.Connection, _ int) secrets.Stored {
				return secrets.Stored{ID: row.ID, Value: row.AuthorizationEncrypted}
			}), err
		},
		Swap: func(ctx context.Context, id int64, previous, next string) (bool, error) {
			n, err := c.Connection.Update().Where(connection.ID(id), connection.AuthorizationEncrypted(previous)).
				SetAuthorizationEncrypted(next).Save(ctx)
			return n > 0, err
		},
	}}
}
