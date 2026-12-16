package automations

import (
	"context"
	"fmt"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
)

// TopicHold reads an Automation's Topic for a send's claim under a lock the Topic's change
// (writeTopic) conflicts with, so a send never goes out under a Topic its Automation has left.
type TopicHold struct{}

// NewTopicHold builds the read the Outbound send's claim holds its Automation by.
func NewTopicHold() *TopicHold { return &TopicHold{} }

// Hold is the Topic of the Automation, 0 for none, read FOR KEY SHARE in the transaction s is bound
// to and held to its commit. A change of the Topic takes the row FOR UPDATE, which conflicts with
// it, so the change either waits for the claim or commits first and is seen here. No other write of
// the Automation conflicts with a key share, Deactivate and Archive included: those hold the row
// while they wait for the Enrollments' fence (FenceOn), which the sending step holds, and a lock they
// conflicted with would wait for them while they wait for the step.
func (*TopicHold) Hold(ctx context.Context, s *ent.Scoped, automationID int64) (int64, error) {
	a, err := s.Automation().QueryWithArchived().Where(automation.ID(automationID)).
		ForShare(func(o *entsql.LockOptions) { o.Strength = entsql.LockKeyShare }).
		Select(automation.FieldTopicID).Only(ctx)
	if err != nil {
		return 0, fmt.Errorf("automations: read the topic of automation %d: %w", automationID, err)
	}
	return lo.FromPtr(a.TopicID), nil
}
