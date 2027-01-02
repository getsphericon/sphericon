package connections

import (
	"cmp"
	"context"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionsystemstate"
	"github.com/getsphericon/sphericon/ent/connectiontopicsubscription"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// SecretSweeps rewraps account authorizations and callback verification material across Workspaces during key rotation.
func SecretSweeps(c *scoped.Unscoped) []secrets.Sweep {
	return []secrets.Sweep{{
		Column: connectiontopicsubscription.Table + "." + connectiontopicsubscription.FieldVerificationSettingsEncrypted,
		Page: func(ctx context.Context, after int64, n int) ([]secrets.Stored, error) {
			rows, err := c.ConnectionTopicSubscription.Query().
				Where(connectiontopicsubscription.IDGT(after), connectiontopicsubscription.VerificationSettingsEncryptedNotNil()).
				Order(ent.Asc(connectiontopicsubscription.FieldID)).Limit(n).All(ctx)
			return lo.Map(rows, func(row *ent.ConnectionTopicSubscription, _ int) secrets.Stored {
				return secrets.Stored{ID: row.ID, Value: row.VerificationSettingsEncrypted}
			}), err
		},
		Swap: func(ctx context.Context, id int64, previous, next string) (bool, error) {
			n, err := c.ConnectionTopicSubscription.Update().
				Where(connectiontopicsubscription.ID(id), connectiontopicsubscription.VerificationSettingsEncryptedEQ(previous)).
				SetVerificationSettingsEncrypted(next).Save(ctx)
			return n > 0, err
		},
	}, {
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
	}, {
		Column: connectionsystemstate.Table + "." + connectionsystemstate.FieldRefreshedAuthorizationEncrypted,
		Page: func(ctx context.Context, after int64, n int) ([]secrets.Stored, error) {
			rows, err := c.ConnectionSystemState.Query().
				Where(connectionsystemstate.IDGT(after), connectionsystemstate.RefreshedAuthorizationEncryptedNotNil()).
				Order(ent.Asc(connectionsystemstate.FieldID)).Limit(n).All(ctx)
			return lo.Map(rows, func(row *ent.ConnectionSystemState, _ int) secrets.Stored {
				return secrets.Stored{ID: row.ID, Value: row.RefreshedAuthorizationEncrypted}
			}), err
		},
		Swap: func(ctx context.Context, id int64, previous, next string) (bool, error) {
			n, err := c.ConnectionSystemState.Update().
				Where(connectionsystemstate.ID(id), connectionsystemstate.RefreshedAuthorizationEncryptedEQ(previous)).
				SetRefreshedAuthorizationEncrypted(next).Save(ctx)
			return n > 0, err
		},
	}, {
		Column: connection.Table + "." + connection.FieldReceptionVerificationEncrypted,
		Page: func(ctx context.Context, after int64, n int) ([]secrets.Stored, error) {
			rows, err := c.Connection.Query().Where(connection.IDGT(after), connection.ReceptionVerificationEncryptedNotNil()).
				Order(ent.Asc(connection.FieldID)).Limit(n).All(ctx)
			return lo.Map(rows, func(row *ent.Connection, _ int) secrets.Stored {
				return secrets.Stored{ID: row.ID, Value: row.ReceptionVerificationEncrypted}
			}), err
		},
		Swap: func(ctx context.Context, id int64, previous, next string) (bool, error) {
			n, err := c.Connection.Update().Where(connection.ID(id), connection.ReceptionVerificationEncryptedEQ(previous)).
				SetReceptionVerificationEncrypted(next).Save(ctx)
			return n > 0, err
		},
	}}
}

// refuseClaimed refuses an account whose identity another kept account of the Provider, of any
// Workspace, already has. The read spans every Workspace, so no scope's Query leaves the discarded
// ones out, and it does. An account whose authorization does not open cannot be told apart and is
// passed over.
func (m *Module) refuseClaimed(ctx context.Context, s *scoped.Scoped, setup providercatalog.Setup, authorization map[string]string, except int64) error {
	client, err := m.bus.UnscopedIn(s)
	if err != nil {
		return err
	}
	rows, err := client.Connection.Query().
		Where(connection.ProviderIDEQ(setup.ProviderID), connection.DiscardedAtIsNil(), connection.IDNEQ(except)).
		Select(connection.FieldAuthorizationEncrypted).All(ctx)
	if err != nil {
		return err
	}
	identity := setup.Account.IdentityValue(authorization)
	for _, row := range rows {
		other, err := secrets.OpenJSON[map[string]string](m.cipher, row.AuthorizationEncrypted)
		if err != nil {
			continue
		}
		if setup.Account.IdentityValue(other) == identity {
			field := setup.Account.Identity[0]
			return validation.ConflictField(validation.Nested(fieldname.Authorization, setup.Account.At(field)),
				"connections: the account's identity is taken", i18n.ErrorsConnectionIdentityTaken).Args(map[string]any{"Field": cmp.Or(setup.Account.Properties[field].Title, field)})
		}
	}
	return nil
}

// KeptAuthorizations are the sealed authorizations of the kept Connections of a Provider in the whole
// Instance: one Provider app can serve Connections of several Workspaces.
func (*Module) KeptAuthorizations(ctx context.Context, u *scoped.Unscoped, provider providers.ID) ([]string, error) {
	kept, err := u.Connection.Query().
		Where(connection.ProviderID(provider), connection.DiscardedAtIsNil()).
		Select(connection.FieldAuthorizationEncrypted).Strings(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the kept connections of the provider: %w", err)
	}
	return kept, nil
}
