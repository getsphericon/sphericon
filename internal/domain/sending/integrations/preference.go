package integrations

import (
	"context"
	"errors"

	"github.com/getsphericon/sphericon/ent"
)

// BotLabel reads a bot's public label. An absent bot or address has an empty label.
func (m *Module) BotLabel(ctx context.Context, s *ent.Scoped, integrationID int64) (string, error) {
	if integrationID == 0 {
		return "", nil
	}
	bot, err := m.Get(ctx, s, integrationID)
	if errors.Is(err, ErrNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	cfg, err := m.Redact(bot)
	if err != nil || cfg.Generic == nil || cfg.Generic.Address == "" {
		return "", err
	}
	return "@" + cfg.Generic.Address, nil
}
