package automations

import (
	"context"
	"fmt"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// holdsTopic is the Request.HoldSource of an Automation's send checked under topicID on the channel.
// In the claim's transaction it re-reads the Automation's Topic FOR KEY SHARE, held to the commit,
// and refuses the claim (outboundmessages.ErrSourceMoved) when it is not topicID: the send read the
// Automation before that transaction, so a change may have landed since, and a message must never go
// out under a Topic its Automation has left, nor be checked against one it has not.
//
// A change of the Topic (writeTopic) takes the row FOR UPDATE, which conflicts with a key share, so
// it either waits for the claim and then sees the message it counts as sent, or commits first and is
// seen here. No other write of the Automation conflicts with a key share, Deactivate and Archive
// included: those hold the row while they wait for the Enrollments' fence (FenceOn), which the
// sending step holds, and a lock they conflicted with would wait for them while they wait for the
// step.
func holdsTopic(automationID, topicID int64, channel channels.Channel) func(context.Context, *scoped.Scoped) error {
	return func(ctx context.Context, s *scoped.Scoped) error {
		a, err := s.Automation().QueryWithArchived().Where(automation.ID(automationID)).
			ForShare(func(o *entsql.LockOptions) { o.Strength = entsql.LockKeyShare }).
			Select(automation.FieldTopicID).Only(ctx)
		if err != nil {
			return fmt.Errorf("automations: read the topic of automation %d: %w", automationID, err)
		}
		if eligibility.AutomationTopic(channel, lo.FromPtr(a.TopicID)) != topicID {
			return outboundmessages.ErrSourceMoved
		}
		return nil
	}
}
