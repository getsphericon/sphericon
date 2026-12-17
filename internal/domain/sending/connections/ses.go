package connections

import (
	"context"
	"encoding/json"

	shared "github.com/getsphericon/integrations/ses"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
)

// AuthorizeSES opens the current credentials of a Workspace's SES Connection.
func (m *Module) AuthorizeSES(ctx context.Context, s *ent.Scoped, id int64, active bool) (map[string]string, error) {
	query := s.Connection().Query().Where(connection.ID(id), connection.ProviderID(shared.ID))
	if active {
		query.Where(connection.Paused(false))
	}
	row, err := query.Select(connection.FieldAuthorizationEncrypted, connection.FieldSettingsVersion).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if row.SettingsVersion != 1 {
		return nil, errSettingsChanged
	}
	raw, err := m.cipher.Decrypt(row.AuthorizationEncrypted)
	if err != nil {
		return nil, err
	}
	var settings map[string]string
	if err := json.Unmarshal(raw, &settings); err != nil {
		return nil, err
	}
	return settings, nil
}
