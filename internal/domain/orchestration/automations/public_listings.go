package automations

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/scoped"
)

// PublicListing is what a Preference page shows of an Automation: its recipient-facing name and the
// Topic it belongs to.
type PublicListing struct {
	// PublicName is nil when the Automation has none.
	PublicName *string
	TopicID    *int64
}

// PublicListings reads the PublicListing of existing Automations, including archived ones. A missing
// map key means the Automation no longer exists.
func (m *Module) PublicListings(ctx context.Context, s *scoped.Scoped, ids []int64) (map[int64]PublicListing, error) {
	listings := make(map[int64]PublicListing, len(ids))
	if len(ids) == 0 {
		return listings, nil
	}
	rows, err := s.Automation().QueryWithArchived().Where(automation.IDIn(ids...)).
		Select(automation.FieldID, automation.FieldPublicName, automation.FieldTopicID).All(ctx)
	if err != nil {
		return nil, fmt.Errorf("read automation public listings: %w", err)
	}
	for _, row := range rows {
		listings[row.ID] = PublicListing{PublicName: row.PublicName, TopicID: row.TopicID}
	}
	return listings, nil
}
