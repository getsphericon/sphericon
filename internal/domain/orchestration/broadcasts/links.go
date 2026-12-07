package broadcasts

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/domain/sending/linkclick"
)

// LinkClicksOf counts a Broadcast's click Events (`email.clicked`, `telegram.clicked`, `sms.clicked`) by link, most clicked first. Every
// click is an Event (ADR 0053), so these are repeat counts over the Broadcast's whole history.
// Machine clicks are left out. The unique click figure (Stats.Clicked) counts each clicked message
// once, from the click stamped on it.
func (m *Module) LinkClicksOf(ctx context.Context, s *ent.Scoped, id int64) ([]linkclick.Clicks, error) {
	if _, err := m.Get(ctx, s, id); err != nil {
		return nil, err
	}
	return m.clicks.ByLink(ctx, s, linkclick.Between{}, event.BroadcastID(id))
}
