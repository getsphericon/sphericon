package site

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/site/resources"

	"github.com/samber/lo"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
)

// SiteIntegrationsList returns the workspace's sending-provider integrations
// with secrets redacted.
func (h *Handlers) SiteIntegrationsList(ctx context.Context, _ siteapi.SiteIntegrationsListParams) ([]siteapi.SiteIntegrationResource, error) {
	views, err := h.Integrations.All(ctx, workspaceScope(ctx))
	if err != nil {
		return nil, err
	}
	return lo.Map(views, func(v integrations.View, _ int) siteapi.SiteIntegrationResource { return integrationResource(v) }), nil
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
	return new(integrationResource(v)), nil
}

// SiteIntegrationsGet returns one integration with secrets redacted.
func (h *Handlers) SiteIntegrationsGet(ctx context.Context, params siteapi.SiteIntegrationsGetParams) (*siteapi.SiteIntegrationResource, error) {
	v, err := h.Integrations.View(ctx, workspaceScope(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	return new(integrationResource(v)), nil
}

// SiteIntegrationsUpdate edits an integration's settings, its credentials aside
// (SiteIntegrationsSaveCredentials). It takes the integration as read (ADR 0206).
func (h *Handlers) SiteIntegrationsUpdate(ctx context.Context, req *siteapi.SiteUpdateIntegrationInput, params siteapi.SiteIntegrationsUpdateParams) (*siteapi.SiteIntegrationResource, error) {
	in, err := inputs.IntegrationUpdate(req)
	if err != nil {
		return nil, err
	}
	v, err := h.Integrations.Update(ctx, workspaceScope(ctx), resources.EntityKey(params.ID), in)
	if err != nil {
		return nil, err
	}
	return new(integrationResource(v)), nil
}

// SiteIntegrationsSaveCredentials saves an integration's credentials: a config of its own kind,
// whose blank secrets keep the stored ones (they are never read back), which the provider checks
// anew. It takes the integration as read (ADR 0206).
func (h *Handlers) SiteIntegrationsSaveCredentials(ctx context.Context, req *siteapi.SiteSaveIntegrationCredentialsInput, params siteapi.SiteIntegrationsSaveCredentialsParams) (*siteapi.SiteIntegrationResource, error) {
	in, err := inputs.IntegrationCredentials(req)
	if err != nil {
		return nil, err
	}
	v, err := h.Integrations.Update(ctx, workspaceScope(ctx), resources.EntityKey(params.ID), in)
	if err != nil {
		return nil, err
	}
	return new(integrationResource(v)), nil
}

// SiteIntegrationsRegenerateKey gives the integration a new hook key; the old hook URL
// stops working at once. Owners and admins only.
func (h *Handlers) SiteIntegrationsRegenerateKey(ctx context.Context, params siteapi.SiteIntegrationsRegenerateKeyParams) (*siteapi.SiteIntegrationResource, error) {
	v, err := h.Integrations.RegenerateKey(ctx, workspaceScope(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	return new(integrationResource(v)), nil
}

// SitePresetsList returns the Presets the Instance offers with their params schemas.
func (h *Handlers) SitePresetsList(_ context.Context) ([]siteapi.PresetResource, error) {
	return mapper.PresetsToResources(h.Integrations.Choosable()), nil
}

// SiteIntegrationsDelete deletes an integration for good (ADR 0049): it leaves the list and gives
// up the default, unless live work uses it (409). Owners and admins only.
func (h *Handlers) SiteIntegrationsDelete(ctx context.Context, params siteapi.SiteIntegrationsDeleteParams) error {
	return h.IntegrationDeletion.Delete(ctx, workspaceScope(ctx), resources.EntityKey(params.ID))
}

// integrationResource maps the Integration's View.
func integrationResource(v integrations.View) siteapi.SiteIntegrationResource {
	return mapper.IntegrationToResource(v)
}
