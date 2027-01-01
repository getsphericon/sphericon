package events

import (
	"context"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/workspace"
)

// OfOrganization is embedded in a WorkspaceEvent that also tells the Organization of its Workspace
// (ADR 0411). Publishing fills it in, in the publisher's transaction, so it is the Organization at
// the time of the fact, whatever becomes of the Workspace before the event is handled.
type OfOrganization struct {
	// OrganizationID is 0 for a Workspace that has no Organization yet
	// (organizations.Module.PlaceWorkspaces).
	OrganizationID int64 `json:"organizationId,omitempty"`
}

func (o *OfOrganization) setOrganization(id int64) { o.OrganizationID = id }

// organizationTeller is an event that embeds OfOrganization.
type organizationTeller interface{ setOrganization(id int64) }

// fillOrganization fills in the Organization of an event that tells it (OfOrganization).
func (p *txPublisher) fillOrganization(ctx context.Context, ev DomainEvent) error {
	of, tells := ev.(organizationTeller)
	in, ok := ev.(WorkspaceEvent)
	if !tells || !ok {
		return nil
	}
	ws, err := p.client.Workspace.Query().Where(workspace.ID(in.Workspace())).
		Select(workspace.FieldOrganizationID).Only(ctx)
	if err != nil {
		return fmt.Errorf("organization of the workspace of %q: %w", ev.EventName(), err)
	}
	of.setOrganization(lo.FromPtr(ws.OrganizationID))
	return nil
}
