package connections

import (
	"context"

	"github.com/getsphericon/integrations/telegram"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
)

// AuthorizeTelegram opens the current bot token for a Workspace's Telegram Connection.
func (m *Module) AuthorizeTelegram(ctx context.Context, s *ent.Scoped, id int64, forSend bool) (string, error) {
	query := s.Connection().Query().Where(connection.ID(id), connection.ProviderIDEQ(telegram.ID))
	if forSend {
		query.Where(connection.Paused(false))
	}
	row, err := query.Select(connection.FieldAuthorizationEncrypted, connection.FieldSettingsVersion).Only(ctx)
	if ent.IsNotFound(err) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	if row.SettingsVersion != 1 {
		return "", errSettingsChanged
	}
	settings, err := openSettings[map[string]string](m.cipher, row.AuthorizationEncrypted)
	if err != nil {
		return "", err
	}
	return settings["token"], nil
}
