package resources

import (
	"github.com/samber/lo"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/adaudiences"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
)

// adAudienceDefinition is what an Ad platform's catalog entry says of its lists, absent for every
// other Provider.
func adAudienceDefinition(definition *providercatalog.AdAudiences) siteapi.OptSiteAdAudienceDefinition {
	if definition == nil {
		return siteapi.OptSiteAdAudienceDefinition{}
	}
	return siteapi.NewOptSiteAdAudienceDefinition(siteapi.SiteAdAudienceDefinition{MinimumMembers: int32(definition.MinimumMembers)}) //nolint:gosec // a manifest's uint32 bound
}

// AdAudience is one Ad audience of a Segment as the contract shows it.
func AdAudience(c Converter, a adaudiences.Audience) *siteapi.SiteAdAudienceResource {
	row := a.Row
	out := &siteapi.SiteAdAudienceResource{
		ID: EntityID(row.ID), ConnectionID: EntityID(row.ConnectionID), ConnectionName: a.ConnectionName,
		ProviderID: string(a.Platform.ProviderID), ProviderName: a.Platform.Name,
		MinimumMembers: int32(a.Platform.MinimumMembers), //nolint:gosec // a manifest's uint32 bound
		Name:           row.Name, SegmentVersion: versionNumber(row.Edges.SegmentVersion.Number),
		Wanted: c.AdAudienceWantedToResource(row.WantedState), State: c.AdAudienceStateToResource(row.PlatformState),
		Issue: siteapi.NilSiteAdAudienceIssue{Null: true}, Hold: siteapi.NilSiteAdAudienceHold{Null: true},
		PeopleSent: row.PeopleSent, LastListAt: nilTimestamp(row.LastListAt), ListMayStand: a.ListMayStand(), NextSyncAt: nilTimestamp(row.NextSyncAt),
		StatedAt: timestamp(row.StatedAt), StatedBy: siteapi.NewNilStringFromPtr(addressPtrString(a.StatedBy)),
	}
	if row.Issue != nil {
		out.Issue = siteapi.NewNilSiteAdAudienceIssue(c.AdAudienceIssueToResource(*row.Issue))
	}
	if a.Hold != "" {
		out.Hold = siteapi.NewNilSiteAdAudienceHold(c.AdAudienceHoldToResource(a.Hold))
	}
	return out
}

// AdAudienceList is the Ad audiences of a Segment and the Connections to an Ad platform.
func AdAudienceList(c Converter, listing adaudiences.Listing) *siteapi.SiteAdAudienceList {
	return &siteapi.SiteAdAudienceList{
		Items: lo.Map(listing.Items, func(a adaudiences.Audience, _ int) siteapi.SiteAdAudienceResource { return *AdAudience(c, a) }),
		Connections: lo.Map(listing.Connections, func(choice adaudiences.Choice, _ int) siteapi.SiteAdAudienceConnection {
			return siteapi.SiteAdAudienceConnection{
				ConnectionID: EntityID(choice.ConnectionID), Name: choice.Name,
				ProviderID: string(choice.Platform.ProviderID), ProviderName: choice.Platform.Name,
				MinimumMembers: int32(choice.Platform.MinimumMembers), //nolint:gosec // a manifest's uint32 bound
			}
		}),
	}
}

// ConnectionAdAudiences are the Ad audiences of a Connection, each with its Segment.
func ConnectionAdAudiences(c Converter, items []adaudiences.OfSegment) []siteapi.SiteConnectionAdAudience {
	return lo.Map(items, func(a adaudiences.OfSegment, _ int) siteapi.SiteConnectionAdAudience {
		return siteapi.SiteConnectionAdAudience{
			SegmentID: EntityID(a.Row.SegmentID), SegmentName: a.SegmentName, Audience: *AdAudience(c, a.Audience),
		}
	})
}
