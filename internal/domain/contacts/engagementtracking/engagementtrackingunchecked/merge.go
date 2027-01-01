package engagementtrackingunchecked

import (
	"context"

	"github.com/getsphericon/sphericon/ent/engagementtrackingconsent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// MergeInput identifies the rows whose original Destination no longer names the
// survivor. An earlier merge's links move too, without retaining any alias.
type MergeInput struct {
	From, To int64
	Dropped  map[channels.Channel]string
}

// MergeIn links only existing consent evidence, so Erasure can still delete a
// grant or hash a phone refusal even when no message was sent.
func (m *Module) MergeIn(ctx context.Context, s *scoped.Scoped, in MergeInput) error {
	rows := make([]predicate.EngagementTrackingConsent, 1, 1+len(in.Dropped))
	rows[0] = engagementtrackingconsent.ErasureContactID(in.From)
	for ch, dest := range in.Dropped {
		rows = append(rows, engagementtrackingconsent.And(engagementtrackingconsent.ChannelEQ(ch), engagementtrackingconsent.Destination(dest)))
	}
	return s.EngagementTrackingConsent().Update().Where(engagementtrackingconsent.Or(rows...)).SetErasureContactID(in.To).Exec(ctx)
}
