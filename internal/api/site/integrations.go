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
	views, err := h.Integrations.All(ctx, workspaceScope(ctx))
	if err != nil {
		return nil, err
	}
	if err := h.Outbound.MarkSetupAttention(ctx, workspaceScope(ctx), views); err != nil {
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
	v, err := h.Integrations.Create(ctx, workspaceScope(ctx), in)
	if err != nil {
		return nil, err
	}
	return h.senderResource(ctx, v, true)
}

// SiteIntegrationsGet returns one integration with secrets redacted.
func (h *Handlers) SiteIntegrationsGet(ctx context.Context, params siteapi.SiteIntegrationsGetParams) (*siteapi.SiteIntegrationResource, error) {
	v, err := h.Integrations.View(ctx, workspaceScope(ctx), resources.EntityKey(params.IntegrationId))
	if err != nil {
		return nil, err
	}
	return h.senderResource(ctx, v, canManageIntegrations(ctx))
}

// senderResource is a sender's View as the contract shows it, with the setup attention only the
// Workspace knows (outboundmessages.Module.MarkSetupAttention).
func (h *Handlers) senderResource(ctx context.Context, v integrations.View, canManage bool) (*siteapi.SiteIntegrationResource, error) {
	views := []integrations.View{v}
	if err := h.Outbound.MarkSetupAttention(ctx, workspaceScope(ctx), views); err != nil {
		return nil, err
	}
	res, err := mapper.IntegrationToResource(views[0], canManage)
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
	v, err := h.Integrations.Update(ctx, workspaceScope(ctx), resources.EntityKey(params.IntegrationId), in)
	if err != nil {
		return nil, err
	}
	return h.senderResource(ctx, v, true)
}

// SiteIntegrationsSaveCredentials updates the Connection and settings of an existing sender.
func (h *Handlers) SiteIntegrationsSaveCredentials(ctx context.Context, req *siteapi.SiteSaveIntegrationCredentialsInput, params siteapi.SiteIntegrationsSaveCredentialsParams) (*siteapi.SiteIntegrationResource, error) {
	in, err := inputs.IntegrationCredentials(req)
	if err != nil {
		return nil, err
	}
	v, err := h.Integrations.Update(ctx, workspaceScope(ctx), resources.EntityKey(params.IntegrationId), in)
	if err != nil {
		return nil, err
	}
	return h.senderResource(ctx, v, true)
}

// SiteIntegrationsRegenerateKey gives the integration a new hook key; the old hook URL
// stops working at once. Owners and admins only.
func (h *Handlers) SiteIntegrationsRegenerateKey(ctx context.Context, params siteapi.SiteIntegrationsRegenerateKeyParams) (*siteapi.SiteIntegrationResource, error) {
	v, err := h.Integrations.RegenerateKey(ctx, workspaceScope(ctx), resources.EntityKey(params.IntegrationId))
	if err != nil {
		return nil, err
	}
	return h.senderResource(ctx, v, true)
}

// SiteIntegrationsDelete deletes an integration for good (ADR 0049): it leaves the list and gives
// up the default, unless live work uses it (409). Owners and admins only.
func (h *Handlers) SiteIntegrationsDelete(ctx context.Context, params siteapi.SiteIntegrationsDeleteParams) error {
	return h.IntegrationDeletion.Delete(ctx, workspaceScope(ctx), resources.EntityKey(params.IntegrationId))
}

// SiteIntegrationsTestSend sends a test email through this sender to the signed-in User.
func (h *Handlers) SiteIntegrationsTestSend(ctx context.Context, params siteapi.SiteIntegrationsTestSendParams) (*siteapi.TestSendEmailBroadcastResult, error) {
	res, err := h.Outbound.SendEmailSetupTest(ctx, workspaceScope(ctx), resources.EntityKey(params.IntegrationId), auth.GetSiteAuth(ctx).User.Email.String())
	if err != nil {
		return nil, err
	}
	return new(mapper.EmailTestSendResultToResource(res)), nil
}
