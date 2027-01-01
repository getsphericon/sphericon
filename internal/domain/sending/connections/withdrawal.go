package connections

import (
	"context"
	"errors"
	"strings"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Withdrawal reads the Connections an Instance operator needs to review before withdrawing a Provider.
type Withdrawal struct {
	client *scoped.Unscoped
}

func NewWithdrawal(client *scoped.Unscoped) *Withdrawal {
	return &Withdrawal{client: client}
}

// Affected lists live Connection metadata for one Provider across all Workspaces.
func (w *Withdrawal) Affected(ctx context.Context, providerID providers.ID) ([]*ent.Connection, error) {
	providerID = providers.ID(strings.TrimSpace(string(providerID)))
	if providerID == "" {
		return nil, errors.New("a Provider ID is required")
	}
	return w.client.Connection.Query().
		Where(connection.ProviderIDEQ(providerID), connection.DiscardedAtIsNil()).
		Order(ent.Asc(connection.FieldWorkspaceID), ent.Asc(connection.FieldID)).
		Select(connection.FieldID, connection.FieldWorkspaceID, connection.FieldName, connection.FieldPaused).
		All(ctx)
}
