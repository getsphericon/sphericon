package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
)

func (h *Handlers) SiteConnectionsListTopicSubscriptions(ctx context.Context, params siteapi.SiteConnectionsListTopicSubscriptionsParams) ([]siteapi.SiteTopicSubscription, error) {
	items, err := h.Connections.TopicSubscriptions(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID))
	if err != nil {
		return nil, err
	}
	return mapper.TopicSubscriptionsToResource(items), nil
}

func (h *Handlers) SiteConnectionsPutTopicSubscription(ctx context.Context, change *siteapi.SiteTopicSubscriptionChange, params siteapi.SiteConnectionsPutTopicSubscriptionParams) (*siteapi.SiteTopicSubscription, error) {
	item, err := h.Connections.SetTopicSubscription(ctx, workspaceScope(ctx), resources.EntityKey(params.ConnectionID),
		connections.TopicSubscriptionChange{TopicID: params.TopicID, Active: change.Active, Parameters: change.Parameters, Origin: h.IngestURL})
	if err != nil {
		return nil, err
	}
	return new(mapper.TopicSubscriptionToResource(item)), nil
}
