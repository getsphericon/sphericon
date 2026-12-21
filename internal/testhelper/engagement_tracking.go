package testhelper

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// RecordTracking records an Engagement tracking observation on /api through the operation its
// state names: a grant or a refusal.
func RecordTracking(ctx context.Context, c *externalapi.Client, state externalapi.EngagementTrackingState, in *externalapi.RecordEngagementTrackingInput) (*externalapi.RecordedEngagementTrackingConsentHeaders, error) {
	if state == externalapi.EngagementTrackingStateGranted {
		// test writes: the helper exists to record the observation; each caller names why that write is its subject
		return c.EngagementTrackingGrantsCreate(ctx, in, externalapi.EngagementTrackingGrantsCreateParams{})
	}
	// test writes: the helper exists to record the observation; each caller names why that write is its subject
	return c.EngagementTrackingRefusalsCreate(ctx, in, externalapi.EngagementTrackingRefusalsCreateParams{})
}

// RecordSiteTracking records a member's Engagement tracking observation of a Contact's Destination
// on /site through the operation its state names: a grant or a refusal.
func RecordSiteTracking(ctx context.Context, c *siteapi.Client, state siteapi.EngagementTrackingState, in *siteapi.SiteRecordEngagementTrackingInput, workspaceID, contactID siteapi.EntityID) (*siteapi.EngagementTrackingObservationResult, error) {
	if state == siteapi.EngagementTrackingStateGranted {
		// test writes: the helper exists to record the observation; each caller names why that write is its subject
		return c.SiteEngagementTrackingGrantsCreate(ctx, in, siteapi.SiteEngagementTrackingGrantsCreateParams{WorkspaceID: workspaceID, ContactID: contactID})
	}
	// test writes: the helper exists to record the observation; each caller names why that write is its subject
	return c.SiteEngagementTrackingRefusalsCreate(ctx, in, siteapi.SiteEngagementTrackingRefusalsCreateParams{WorkspaceID: workspaceID, ContactID: contactID})
}
