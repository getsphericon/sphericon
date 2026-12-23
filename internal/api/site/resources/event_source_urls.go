package resources

import (
	"slices"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

// eventSourceURLs is where a platform that sends events posts them, for an entry that has such a source.
//
// goverter:context ingest
func eventSourceURLs(entry providercatalog.Entry, ingest origin.Origin) siteapi.OptSiteEventSourceUrls {
	if !slices.Contains(entry.Categories, "eventSources") {
		return siteapi.OptSiteEventSourceUrls{}
	}
	platform := string(entry.ProviderID)
	return siteapi.NewOptSiteEventSourceUrls(siteapi.SiteEventSourceUrls{
		Delivery:     paths.EventSourceDelivery.Link(platform).On(ingest),
		TestAuth:     paths.EventSourceTestAuth.Link(platform).On(ingest),
		TestDelivery: paths.EventSourceTestDelivery.Link(platform).On(ingest),
	})
}
