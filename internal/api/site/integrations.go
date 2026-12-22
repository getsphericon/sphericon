package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteIntegrationsList returns the workspace's sending-provider integrations
// with secrets redacted.
func (h *Handlers) SiteIntegrationsList(ctx context.Context, _ siteapi.SiteIntegrationsListParams) ([]siteapi.SiteIntegrationResource, error) {
	views, err := h.SenderAttention.List(ctx, workspaceScope(ctx))
	if err != nil {
		return nil, err
	}
	return mapper.IntegrationsToResources(views, canManageIntegrations(ctx))
}

// SiteIntegrationsCreate stores a new provider integration; credentials are
// encrypted at rest and never returned. Owners and admins only.
func (h *Handlers) SiteIntegrationsCreate(ctx context.Context, req *siteapi.SiteCreateIntegrationInput, _ siteapi.SiteIntegrationsCreateParams) (*siteapi.SiteIntegrationResource, error) {
	in, err := inputs.IntegrationCreate(req)
	if err != nil {
		return nil, err
	}
	v, err := h.SenderAttention.Create(ctx, workspaceScope(ctx), in)
	if err != nil {
		return nil, err
	}
	return h.senderResource(v, true)
}

// SiteIntegrationsGet returns one integration with secrets redacted.
func (h *Handlers) SiteIntegrationsGet(ctx context.Context, params siteapi.SiteIntegrationsGetParams) (*siteapi.SiteIntegrationResource, error) {
	v, err := h.SenderAttention.Get(ctx, workspaceScope(ctx), resources.EntityKey(params.IntegrationID))
	if err != nil {
		return nil, err
	}
	return h.senderResource(v, canManageIntegrations(ctx))
}

// senderResource is a sender's View as the contract shows it.
func (h *Handlers) senderResource(v integrations.View, canManage bool) (*siteapi.SiteIntegrationResource, error) {
	res, err := mapper.IntegrationToResource(v, canManage)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func canManageIntegrations(ctx context.Context) bool {
	return memberships.Require(callerOf(ctx).Role(), memberships.PermIntegrationsManage) == nil
}

// SiteIntegrationsUpdate edits an integration's settings, its credentials aside
// (SiteIntegrationsSaveCredentials). It takes the integration as read (ADR 0206).
func (h *Handlers) SiteIntegrationsUpdate(ctx context.Context, req *siteapi.SiteUpdateIntegrationInput, params siteapi.SiteIntegrationsUpdateParams) (*siteapi.SiteIntegrationResource, error) {
	in, err := inputs.IntegrationUpdate(req)
	if err != nil {
		return nil, err
	}
	v, err := h.SenderAttention.Update(ctx, workspaceScope(ctx), resources.EntityKey(params.IntegrationID), in)
	if err != nil {
		return nil, err
	}
	return h.senderResource(v, true)
}

// SiteIntegrationsSaveCredentials updates the Connection and settings of an existing sender.
func (h *Handlers) SiteIntegrationsSaveCredentials(ctx context.Context, req *siteapi.SiteSaveIntegrationCredentialsInput, params siteapi.SiteIntegrationsSaveCredentialsParams) (*siteapi.SiteIntegrationResource, error) {
	in, err := inputs.IntegrationCredentials(req)
	if err != nil {
		return nil, err
	}
	v, err := h.SenderAttention.Update(ctx, workspaceScope(ctx), resources.EntityKey(params.IntegrationID), in)
	if err != nil {
		return nil, err
	}
	return h.senderResource(v, true)
}

func (h *Handlers) SiteIntegrationsInspectHook(ctx context.Context, params siteapi.SiteIntegrationsInspectHookParams) (*siteapi.HookStatus, error) {
	status, err := h.Integrations.InspectHook(ctx, workspaceScope(ctx), resources.EntityKey(params.IntegrationID))
	if err != nil {
		return nil, err
	}
	return new(mapper.HookStatusToResource(status)), nil
}

func (h *Handlers) SiteIntegrationsConfigureHook(ctx context.Context, req *siteapi.HookActionInput, params siteapi.SiteIntegrationsConfigureHookParams) (*siteapi.HookStatus, error) {
	status, err := h.Integrations.ConfigureHook(ctx, workspaceScope(ctx), resources.EntityKey(params.IntegrationID), mapper.HookActionToChange(req.Action))
	if err != nil {
		return nil, err
	}
	return new(mapper.HookStatusToResource(status)), nil
}

// SiteIntegrationsCreateKeyRotation gives the integration a new hook key; the previous hook URL
// keeps accepting callbacks for 24 hours (ADR 0344). Owners and admins only.
func (h *Handlers) SiteIntegrationsCreateKeyRotation(ctx context.Context, params siteapi.SiteIntegrationsCreateKeyRotationParams) (*siteapi.SiteIntegrationKeyRotationResponse, error) {
	rotation, err := h.SenderAttention.RotateKey(ctx, workspaceScope(ctx), resources.EntityKey(params.IntegrationID))
	if err != nil {
		return nil, err
	}
	res, err := h.senderResource(rotation.View, true)
	if err != nil {
		return nil, err
	}
	return &siteapi.SiteIntegrationKeyRotationResponse{
		ID:                   resources.EntityID(rotation.ID),
		StartedAt:            siteapi.Timestamp(rotation.StartedAt),
		PreviousKeyExpiresAt: siteapi.Timestamp(rotation.PreviousKeyExpiresAt),
		Integration:          *res,
	}, nil
}

// SiteIntegrationsDelete deletes an integration for good (ADR 0049): it leaves the list and gives
// up the default, unless live work uses it (409). Owners and admins only.
func (h *Handlers) SiteIntegrationsDelete(ctx context.Context, params siteapi.SiteIntegrationsDeleteParams) error {
	return h.IntegrationDeletion.Delete(ctx, workspaceScope(ctx), resources.EntityKey(params.IntegrationID))
}

// SiteIntegrationsTestSend sends a test email through this sender to the signed-in User.
func (h *Handlers) SiteIntegrationsTestSend(ctx context.Context, params siteapi.SiteIntegrationsTestSendParams) (*siteapi.TestSendEmailBroadcastResult, error) {
	res, err := h.Outbound.SendEmailSetupTest(ctx, workspaceScope(ctx), resources.EntityKey(params.IntegrationID), auth.GetSiteAuth(ctx).User.Email.String())
	if err != nil {
		return nil, err
	}
	return new(mapper.EmailTestSendResultToResource(res)), nil
}
