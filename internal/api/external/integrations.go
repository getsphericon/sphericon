package external

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// The Integration operations map internal/domain/sending/integrations, the module /site shares:
// validation, credential sealing, the default-per-channel rule and the View every response is
// built from live there. Credentials are write-only; every response carries the config with
// secrets redacted.

// IntegrationsList returns the Workspace's sending-provider Integrations with the Send
// rate limit as enforced and the last 24 hours of usage.
func (h *Handlers) IntegrationsList(ctx context.Context, params externalapi.IntegrationsListParams) (externalapi.IntegrationsListRes, error) {
	page, err := h.Integrations.Page(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit))
	if err != nil {
		return nil, err
	}
	return mapper.IntegrationList(page)
}

// IntegrationsCreate stores a new Integration; credentials are sealed and never returned.
func (h *Handlers) IntegrationsCreate(ctx context.Context, req *externalapi.CreateIntegrationInput, _ externalapi.IntegrationsCreateParams) (externalapi.IntegrationsCreateRes, error) {
	in, err := inputs.IntegrationCreate(req)
	if err != nil {
		return nil, err
	}
	v, err := h.Integrations.Create(ctx, auth.TokenScoped(ctx), in)
	if err != nil {
		return nil, err
	}
	res, err := mapper.IntegrationToResource(v)
	if err != nil {
		return nil, err
	}
	created := mapper.IntegrationCreated(res)
	return &created, nil
}

// IntegrationsGet returns one Integration with secrets redacted.
func (h *Handlers) IntegrationsGet(ctx context.Context, params externalapi.IntegrationsGetParams) (externalapi.IntegrationsGetRes, error) {
	v, err := h.Integrations.View(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.IntegrationID))
	if err != nil {
		return nil, err
	}
	res, err := mapper.IntegrationToResource(v)
	if err != nil {
		return nil, err
	}
	read := mapper.IntegrationETagged(res)
	return &read, nil
}

// IntegrationsUpdate edits an Integration. Omitting config keeps the stored one; a supplied
// config replaces it and names the Connection that holds the credentials.
func (h *Handlers) IntegrationsUpdate(ctx context.Context, req *externalapi.UpdateIntegrationInput, params externalapi.IntegrationsUpdateParams) (externalapi.IntegrationsUpdateRes, error) {
	in, err := inputs.IntegrationUpdate(req, params.IfMatch)
	if err != nil {
		return nil, err
	}
	v, err := h.Integrations.Update(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.IntegrationID), in)
	if err != nil {
		return nil, err
	}
	res, err := mapper.IntegrationToResource(v)
	if err != nil {
		return nil, err
	}
	read := mapper.IntegrationETagged(res)
	return &read, nil
}

// IntegrationsRegenerateKey gives the Integration a new hook key: the old hook URL stops
// working at once. Hidden from MCP, because it breaks a working URL and needs a person.
func (h *Handlers) IntegrationsRegenerateKey(ctx context.Context, params externalapi.IntegrationsRegenerateKeyParams) (externalapi.IntegrationsRegenerateKeyRes, error) {
	v, err := h.Integrations.RegenerateKey(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.IntegrationID))
	if err != nil {
		return nil, err
	}
	res, err := mapper.IntegrationToResource(v)
	if err != nil {
		return nil, err
	}
	read := mapper.IntegrationETagged(res)
	return &read, nil
}

// IntegrationsDelete deletes an Integration for good (ADR 0049): it leaves the list and gives up
// the default, unless live work uses it (409).
func (h *Handlers) IntegrationsDelete(ctx context.Context, params externalapi.IntegrationsDeleteParams) (externalapi.IntegrationsDeleteRes, error) {
	if err := h.IntegrationDeletion.Delete(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.IntegrationID)); err != nil {
		return nil, err
	}
	return &externalapi.IntegrationsDeleteNoContent{}, nil
}
