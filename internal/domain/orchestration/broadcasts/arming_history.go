package broadcasts

import (
	"context"

	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// HasPriorMarketingEmailArming reports whether a retained email Broadcast has left draft,
// or appears in the Audit history of Broadcasts that were scheduled.
func (m *Module) HasPriorMarketingEmailArming(ctx context.Context, s *scoped.Scoped, scheduledIDs []int64) (bool, error) {
	return s.Broadcast().QueryWithArchived().
		Where(broadcast.ChannelEQ(channels.Email),
			broadcast.Or(broadcast.SendStateNEQ(sendstate.Draft), broadcast.IDIn(scheduledIDs...))).
		Exist(ctx)
}
