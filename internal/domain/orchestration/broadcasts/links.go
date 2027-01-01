package broadcasts

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults"
	"github.com/getsphericon/sphericon/internal/domain/sending/linkclick"
)

// LinkFigures is one clicked link of a Broadcast: its clicks and the Results credited to them.
type LinkFigures struct {
	linkclick.Clicks

	Results []workspaceresults.LinkCount
}

// LinkClicksOf counts a Broadcast's click Events (message.clicked) by link, most clicked first. Every
// click is an Event (ADR 0053), so these are repeat counts over the Broadcast's whole history.
// Machine clicks are left out. The unique click figure (Stats.Clicked) counts each clicked message
// once, from the click stamped on it. Each link carries the Results credited to a click of it (ADR 0404).
func (v *Views) LinkClicksOf(ctx context.Context, s *scoped.Scoped, id int64) ([]LinkFigures, error) {
	if _, err := v.m.Get(ctx, s, id); err != nil {
		return nil, err
	}
	links, err := v.clicks.ByLink(ctx, s, linkclick.Between{}, event.BroadcastID(id))
	if err != nil {
		return nil, err
	}
	credited, err := v.results.BroadcastLinkCounts(ctx, s, id)
	if err != nil {
		return nil, err
	}
	return lo.Map(links, func(l linkclick.Clicks, _ int) LinkFigures {
		return LinkFigures{Clicks: l, Results: credited[l.URL]}
	}), nil
}
