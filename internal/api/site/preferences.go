package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
)

func (h *Handlers) SitePublicPreferencesRead(ctx context.Context, params siteapi.SitePublicPreferencesReadParams) (*siteapi.SitePreferencePage, error) {
	link, err := h.Tracker.ReadPreference(params.Token)
	if err != nil {
		return nil, err
	}
	page, err := h.Unsubscribe.ReadPreferences(ctx, h.Workspaces.LinkScope(link.WorkspaceID), link)
	if err != nil {
		return nil, err
	}
	return new(mapper.PreferencePageToResource(page)), nil
}

func (h *Handlers) SitePublicPreferencesOptOut(ctx context.Context, input *siteapi.SitePreferenceOptOutInput, params siteapi.SitePublicPreferencesOptOutParams) (*siteapi.SitePreferenceResult, error) {
	source, err := resources.PreferenceSourceInput(inputs, input.Source)
	if err != nil {
		return nil, err
	}
	return h.applyPreference(ctx, params.Token, unsubscriberecording.PreferenceChange{Action: unsubscriberecording.PreferenceOptOut, Source: source})
}

func (h *Handlers) SitePublicPreferencesReturnToSource(ctx context.Context, input *siteapi.SitePreferenceReturnInput, params siteapi.SitePublicPreferencesReturnToSourceParams) (*siteapi.SitePreferenceResult, error) {
	source, err := resources.PreferenceSourceInput(inputs, siteapi.NewOptSendingSourceInput(input.Source))
	if err != nil {
		return nil, err
	}
	return h.applyPreference(ctx, params.Token, unsubscriberecording.PreferenceChange{Action: unsubscriberecording.PreferenceReturn, Source: source})
}

func (h *Handlers) SitePublicPreferencesRequestFreshLink(ctx context.Context, params siteapi.SitePublicPreferencesRequestFreshLinkParams) (*siteapi.SitePreferenceResult, error) {
	return h.applyPreference(ctx, params.Token, unsubscriberecording.PreferenceChange{Action: unsubscriberecording.PreferenceRequestFreshLink})
}

func (h *Handlers) SitePublicPreferencesRequestConfirmation(ctx context.Context, params siteapi.SitePublicPreferencesRequestConfirmationParams) (*siteapi.SitePreferenceResult, error) {
	return h.applyPreference(ctx, params.Token, unsubscriberecording.PreferenceChange{Action: unsubscriberecording.PreferenceRequestConfirmation})
}

func (h *Handlers) SitePublicPreferencesRefuseTracking(ctx context.Context, params siteapi.SitePublicPreferencesRefuseTrackingParams) (*siteapi.SitePreferenceResult, error) {
	return h.applyPreference(ctx, params.Token, unsubscriberecording.PreferenceChange{Action: unsubscriberecording.PreferenceRefuseTracking})
}

func (h *Handlers) SitePublicPreferencesGrantTracking(ctx context.Context, params siteapi.SitePublicPreferencesGrantTrackingParams) (*siteapi.SitePreferenceResult, error) {
	return h.applyPreference(ctx, params.Token, unsubscriberecording.PreferenceChange{Action: unsubscriberecording.PreferenceGrantTracking})
}

func (h *Handlers) applyPreference(ctx context.Context, token string, change unsubscriberecording.PreferenceChange) (*siteapi.SitePreferenceResult, error) {
	link, err := h.Tracker.ReadPreference(token)
	if err != nil {
		return nil, err
	}
	result, err := h.Unsubscribe.ApplyPreference(ctx, h.Workspaces.LinkScope(link.WorkspaceID), link, change)
	if err != nil {
		return nil, err
	}
	return &siteapi.SitePreferenceResult{Test: result.Test}, nil
}
