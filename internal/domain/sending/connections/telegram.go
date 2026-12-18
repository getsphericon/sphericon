package connections

import (
	"context"

	"github.com/getsphericon/integrations/providers/telegram"

	"github.com/getsphericon/sphericon/ent"
)

// AuthorizeTelegram opens the current bot token for a Workspace's Telegram Connection.
func (m *Module) AuthorizeTelegram(ctx context.Context, s *ent.Scoped, id int64, forSend bool) (string, error) {
	_, settings, err := m.openAccount(ctx, s, id, forSend, telegram.ID)
	return settings["token"], err
}
