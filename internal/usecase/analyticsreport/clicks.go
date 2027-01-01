package analyticsreport

import (
	"context"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/linkclick"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// OwnerKind is what carried a clicked link, so the page can link to that report.
type OwnerKind = linkclick.OwnerKind

const (
	OwnerBroadcast  = linkclick.OwnerBroadcast
	OwnerAutomation = linkclick.OwnerAutomation
)

// OwnerClicks is how often a link was clicked in the messages of one Broadcast or Automation.
// Channel is a Broadcast's, whose pages open it; empty for an Automation.
type OwnerClicks struct {
	Kind    OwnerKind
	ID      int64
	Name    string
	Channel channels.Channel
	Clicks  int
}

// LinkClicks is one link with its clicks over the window and the Broadcasts and Automations
// that carried it, most clicked first.
type LinkClicks struct {
	URL    string
	Clicks int
	Owners []OwnerClicks
}

// ClicksByLink counts the human clicks of the window over the whole Workspace by link, each
// link split by the Broadcast or Automation that carried it (ADR 0053 leaves machine clicks
// out).
func (m *UseCase) ClicksByLink(ctx context.Context, s *scoped.Scoped, p reportday.Period) ([]LinkClicks, error) {
	return readOver(ctx, m, s, p, m.clicksByLinkIn)
}

func (m *UseCase) clicksByLinkIn(ctx context.Context, s *scoped.Scoped, days reportday.Window) ([]LinkClicks, error) {
	rows, err := m.clicks.ByOwner(ctx, s, linkclick.Between{Since: days.Since, Until: days.Until})
	if err != nil {
		return nil, err
	}
	owners, err := m.owners(ctx, s, rows)
	if err != nil {
		return nil, err
	}
	links := []LinkClicks{}
	index := map[string]int{}
	for _, r := range rows {
		i, ok := index[r.URL]
		if !ok {
			i = len(links)
			index[r.URL] = i
			links = append(links, LinkClicks{URL: r.URL})
		}
		links[i].Clicks += r.Clicks
		o, found := owners[ownerKey{r.Kind, r.ID}]
		if !found {
			// An owner the lookup misses (see owners) has no name and no Channel to link by: its
			// clicks count on the link, and it is named as none of its owners.
			continue
		}
		links[i].Owners = append(links[i].Owners, OwnerClicks{Kind: r.Kind, ID: r.ID, Name: o.name, Channel: o.channel, Clicks: r.Clicks})
	}
	return links, nil
}

type ownerKey struct {
	kind OwnerKind
	id   int64
}

// owner is what the report shows of a Broadcast or an Automation: its name, and a Broadcast's
// Channel.
type owner struct {
	name    string
	channel channels.Channel
}

// owners reads the names of the Broadcasts and Automations the clicks name from their owners, with
// each Broadcast's Channel, archived ones too: clicks are history (ADR 0099). An Event's Broadcast
// and Automation go only with the Workspace's erase, after its Events, so an owner is missed only
// when that erase lands between the clicks' read and this one: it is no key.
func (m *UseCase) owners(ctx context.Context, s *scoped.Scoped, rows []linkclick.OwnerClicks) (map[ownerKey]owner, error) {
	if len(rows) == 0 {
		return nil, nil
	}
	var broadcastIDs, automationIDs []int64
	for _, r := range rows {
		if r.Kind == OwnerBroadcast {
			broadcastIDs = append(broadcastIDs, r.ID)
		} else {
			automationIDs = append(automationIDs, r.ID)
		}
	}
	broadcasts, err := m.broadcasts.ByIDs(ctx, s, broadcastIDs)
	if err != nil {
		return nil, err
	}
	automations, err := m.automations.ByIDs(ctx, s, automationIDs)
	if err != nil {
		return nil, err
	}
	owners := map[ownerKey]owner{}
	for id, b := range broadcasts {
		owners[ownerKey{OwnerBroadcast, id}] = owner{name: b.Name, channel: b.Channel}
	}
	for id, a := range automations {
		owners[ownerKey{OwnerAutomation, id}] = owner{name: a.Name}
	}
	return owners, nil
}
