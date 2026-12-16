package automations

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
)

// PublicNames reads the recipient-facing names of existing Automations, including archived ones.
// A missing map key means the Automation no longer exists. A nil name means it has none.
func (m *Module) PublicNames(ctx context.Context, s *ent.Scoped, ids []int64) (map[int64]*string, error) {
	names := make(map[int64]*string, len(ids))
	if len(ids) == 0 {
		return names, nil
	}
	rows, err := s.Automation().QueryWithArchived().Where(automation.IDIn(ids...)).
		Select(automation.FieldID, automation.FieldPublicName).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("read automation public names: %w", err)
	}
	for _, row := range rows {
		names[row.ID] = row.PublicName
	}
	return names, nil
}
