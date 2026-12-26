package service

import (
	"context"

	serviceapi "github.com/getsphericon/sphericon/ee/gen/service"
)

// ServiceTrackingHostFeedList is the Tracking domain hosts that entered or left the
// verified states since a cursor (needs domains:read).
func (h *ServiceHandlers) ServiceTrackingHostFeedList(ctx context.Context, params serviceapi.ServiceTrackingHostFeedListParams) (*serviceapi.ServiceTrackingHostFeedPage, error) {
	page, err := h.module.TrackingHostFeed(ctx, params.Cursor.Or(""), int(params.Limit.Value))
	if err != nil {
		return nil, err
	}
	return serviceMapper.TrackingHostFeedPage(page.Map(serviceMapper.TrackingHostChangeToResource)), nil
}
