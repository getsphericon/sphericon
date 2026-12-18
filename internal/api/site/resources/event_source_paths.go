package resources

import (
	"slices"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

func eventSourcePaths(entry providercatalog.Entry) siteapi.OptSiteEventSourcePaths {
	if !slices.Contains(entry.Categories, "eventSources") {
		return siteapi.OptSiteEventSourcePaths{}
	}
	return siteapi.NewOptSiteEventSourcePaths(siteapi.SiteEventSourcePaths{
		Delivery:     paths.EventSourceDelivery.Link(string(entry.ProviderID)).String(),
		TestAuth:     paths.EventSourceTestAuth.Link(string(entry.ProviderID)).String(),
		TestDelivery: paths.EventSourceTestDelivery.Link(string(entry.ProviderID)).String(),
	})
}
