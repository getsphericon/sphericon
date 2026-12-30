package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/sending/adaudiences"
)

// SiteAdAudiencesList lists the Ad audiences of a Segment and the Connections to an Ad platform
// (ADR 0402), for any Member.
func (h *Handlers) SiteAdAudiencesList(ctx context.Context, params siteapi.SiteAdAudiencesListParams) (*siteapi.SiteAdAudienceList, error) {
	listing, err := h.AdAudiences.List(ctx, workspaceScope(ctx), resources.EntityKey(params.SegmentID))
	if err != nil {
		return nil, err
	}
	return resources.AdAudienceList(mapper, listing), nil
}

// SiteAdAudiencesListOfConnection lists the Ad audiences of a Connection, for any Member as the
// Segment's list is.
func (h *Handlers) SiteAdAudiencesListOfConnection(ctx context.Context, params siteapi.SiteAdAudiencesListOfConnectionParams) ([]siteapi.SiteConnectionAdAudience, error) {
	items, err := h.AdAudiences.ListOfConnection(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID))
	if err != nil {
		return nil, err
	}
	return resources.ConnectionAdAudiences(mapper, items), nil
}

// SiteAdAudiencesTurnOn turns an Ad audience on with the statement. No /api or MCP operation does:
// only a person turns one on.
func (h *Handlers) SiteAdAudiencesTurnOn(ctx context.Context, req *siteapi.SiteTurnOnAdAudienceInput, params siteapi.SiteAdAudiencesTurnOnParams) (*siteapi.SiteAdAudienceResource, error) {
	in := inputs.AdAudienceTurnOn(req)
	in.SegmentID, in.UserID = resources.EntityKey(params.SegmentID), callerOf(ctx).Membership.UserID
	return adAudienceAnswer(h.AdAudiences.TurnOn(ctx, workspaceScope(ctx), in))
}

func (h *Handlers) SiteAdAudiencesTakeVersion(ctx context.Context, req *siteapi.SiteAdAudienceStatement, params siteapi.SiteAdAudiencesTakeVersionParams) (*siteapi.SiteAdAudienceResource, error) {
	statement := inputs.AdAudienceStatement(req)
	statement.UserID = callerOf(ctx).Membership.UserID
	return adAudienceAnswer(h.AdAudiences.TakeVersion(ctx, workspaceScope(ctx), adAudienceKey(params.SegmentID, params.AdAudienceID), statement))
}

func (h *Handlers) SiteAdAudiencesSync(ctx context.Context, params siteapi.SiteAdAudiencesSyncParams) (*siteapi.SiteAdAudienceResource, error) {
	return adAudienceAnswer(h.AdAudiences.SyncNow(ctx, workspaceScope(ctx), adAudienceKey(params.SegmentID, params.AdAudienceID)))
}

func (h *Handlers) SiteAdAudiencesTurnOff(ctx context.Context, params siteapi.SiteAdAudiencesTurnOffParams) error {
	return h.AdAudiences.TurnOff(ctx, workspaceScope(ctx), adAudienceKey(params.SegmentID, params.AdAudienceID))
}

func (h *Handlers) SiteAdAudiencesLeave(ctx context.Context, params siteapi.SiteAdAudiencesLeaveParams) error {
	return h.AdAudiences.Leave(ctx, workspaceScope(ctx), adAudienceKey(params.SegmentID, params.AdAudienceID))
}

func adAudienceKey(segmentID, id siteapi.EntityID) adaudiences.Key {
	return adaudiences.Key{SegmentID: resources.EntityKey(segmentID), ID: resources.EntityKey(id)}
}

func adAudienceAnswer(a adaudiences.Audience, err error) (*siteapi.SiteAdAudienceResource, error) {
	if err != nil {
		return nil, err
	}
	return resources.AdAudience(mapper, a), nil
}
