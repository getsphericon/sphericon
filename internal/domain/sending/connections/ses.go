package connections

import (
	"context"

	shared "github.com/getsphericon/integrations/providers/ses"

	"github.com/getsphericon/sphericon/ent"
)

// AuthorizeSES opens the current credentials of a Workspace's SES Connection.
func (m *Module) AuthorizeSES(ctx context.Context, s *ent.Scoped, id int64, active bool) (map[string]string, error) {
	_, settings, err := m.openAccount(ctx, s, id, active, shared.ID)
	return settings, err
}
