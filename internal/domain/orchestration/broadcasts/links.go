package broadcasts

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/domain/sending/linkclick"
)

// LinkClicksOf counts a Broadcast's click Events (message.clicked) by link, most clicked first. Every
// click is an Event (ADR 0053), so these are repeat counts over the Broadcast's whole history.
// Machine clicks are left out. The unique click figure (Stats.Clicked) counts each clicked message
// once, from the click stamped on it.
func (v *Views) LinkClicksOf(ctx context.Context, s *ent.Scoped, id int64) ([]linkclick.Clicks, error) {
	if _, err := v.m.Get(ctx, s, id); err != nil {
		return nil, err
	}
	return v.clicks.ByLink(ctx, s, linkclick.Between{}, event.BroadcastID(id))
}
