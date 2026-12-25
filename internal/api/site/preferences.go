package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
)

func (h *Handlers) SitePublicPreferencesRead(ctx context.Context, params siteapi.SitePublicPreferencesReadParams) (*siteapi.SitePreferencePage, error) {
	link, err := h.Tracker.ReadPreference(params.Token)
	if err != nil {
		return nil, err
	}
	page, err := h.PreferencePage.ReadPreferences(ctx, h.Workspaces.LinkScope(link.WorkspaceID), link)
	if err != nil {
		return nil, err
	}
	return new(mapper.PreferencePageToResource(page)), nil
}

func (h *Handlers) SitePublicPreferencesCreateOptOut(ctx context.Context, input *siteapi.SitePreferenceOptOutInput, params siteapi.SitePublicPreferencesCreateOptOutParams) (*siteapi.SitePreferenceResult, error) {
	source, err := resources.PreferenceSourceInput(inputs, input.Source)
	if err != nil {
		return nil, err
	}
	return h.applyPreference(ctx, params.Token, unsubscriberecording.PreferenceChange{Action: unsubscriberecording.PreferenceOptOut, Source: source})
}

func (h *Handlers) SitePublicPreferencesCreateReturn(ctx context.Context, input *siteapi.SitePreferenceReturnInput, params siteapi.SitePublicPreferencesCreateReturnParams) (*siteapi.SitePreferenceResult, error) {
	source, err := resources.PreferenceSourceInput(inputs, siteapi.NewOptSendingSourceInput(input.Source))
	if err != nil {
		return nil, err
	}
	return h.applyPreference(ctx, params.Token, unsubscriberecording.PreferenceChange{Action: unsubscriberecording.PreferenceReturn, Source: source})
}

func (h *Handlers) SitePublicPreferencesCreateFreshLink(ctx context.Context, params siteapi.SitePublicPreferencesCreateFreshLinkParams) (*siteapi.SitePreferenceResult, error) {
	return h.applyPreference(ctx, params.Token, unsubscriberecording.PreferenceChange{Action: unsubscriberecording.PreferenceRequestFreshLink})
}

func (h *Handlers) SitePublicPreferencesCreateConfirmationRequest(ctx context.Context, params siteapi.SitePublicPreferencesCreateConfirmationRequestParams) (*siteapi.SitePreferenceResult, error) {
	return h.applyPreference(ctx, params.Token, unsubscriberecording.PreferenceChange{Action: unsubscriberecording.PreferenceRequestConfirmation})
}

func (h *Handlers) SitePublicPreferencesCreateEngagementTrackingRefusal(ctx context.Context, params siteapi.SitePublicPreferencesCreateEngagementTrackingRefusalParams) (*siteapi.SitePreferenceResult, error) {
	return h.applyPreference(ctx, params.Token, unsubscriberecording.PreferenceChange{Action: unsubscriberecording.PreferenceRefuseTracking})
}

func (h *Handlers) SitePublicPreferencesCreateEngagementTrackingGrant(ctx context.Context, params siteapi.SitePublicPreferencesCreateEngagementTrackingGrantParams) (*siteapi.SitePreferenceResult, error) {
	return h.applyPreference(ctx, params.Token, unsubscriberecording.PreferenceChange{Action: unsubscriberecording.PreferenceGrantTracking})
}

func (h *Handlers) applyPreference(ctx context.Context, token string, change unsubscriberecording.PreferenceChange) (*siteapi.SitePreferenceResult, error) {
	link, err := h.Tracker.ReadPreference(token)
	if err != nil {
		return nil, err
	}
	change.Language = i18n.Of(ctx)
	result, err := h.PreferencePage.ApplyPreference(ctx, h.Workspaces.LinkScope(link.WorkspaceID), link, change)
	if err != nil {
		return nil, err
	}
	return &siteapi.SitePreferenceResult{Test: result.Test}, nil
}
