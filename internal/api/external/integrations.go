package external

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
	"maps"
	"strconv"

	"github.com/go-faster/jx"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/kernel/apilinks"
	"github.com/getsphericon/sphericon/internal/kernel/etag"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// The Integration operations map internal/domain/sending/integrations, the module /site shares:
// validation, credential sealing, the default-per-channel rule and the View every response is
// built from live there. Credentials are write-only; every response carries the config with
// secrets redacted.

// IntegrationsList returns the Workspace's sending-provider Integrations with the Send
// rate limit as enforced and the last 24 hours of usage.
func (h *Handlers) IntegrationsList(ctx context.Context, params externalapi.IntegrationsListParams) (*externalapi.IntegrationListHeaders, error) {
	page, err := h.integrations.Page(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit))
	if err != nil {
		return nil, err
	}
	return &externalapi.IntegrationListHeaders{Response: *mapper.IntegrationList(page.Map(integrationResource))}, nil
}

// IntegrationsCreate stores a new Integration; credentials are sealed and never returned.
func (h *Handlers) IntegrationsCreate(ctx context.Context, req *externalapi.CreateIntegrationInput, _ externalapi.IntegrationsCreateParams) (*externalapi.IntegrationResourceHeaders, error) {
	in, err := inputs.IntegrationCreate(req)
	if err != nil {
		return nil, err
	}
	v, err := h.integrations.Create(ctx, auth.TokenScoped(ctx), in)
	if err != nil {
		return nil, err
	}
	res := integrationResource(v)
	return &externalapi.IntegrationResourceHeaders{ETag: etag.Of(int64(res.Revision)), Location: apilinks.IntegrationsGet(idOf(res.ID)).String(), Response: res}, nil
}

// IntegrationsGet returns one Integration with secrets redacted.
func (h *Handlers) IntegrationsGet(ctx context.Context, params externalapi.IntegrationsGetParams) (*externalapi.IntegrationsGetOKHeaders, error) {
	v, err := h.integrations.View(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	res := integrationResource(v)
	return &externalapi.IntegrationsGetOKHeaders{ETag: etag.Of(int64(res.Revision)), Response: res}, nil
}

// IntegrationsUpdate edits an Integration. Omitting config keeps the stored credentials;
// blank secret fields inside a supplied config keep the stored secret.
func (h *Handlers) IntegrationsUpdate(ctx context.Context, req *externalapi.UpdateIntegrationInput, params externalapi.IntegrationsUpdateParams) (*externalapi.IntegrationsGetOKHeaders, error) {
	revision, err := problem.RevisionOf(params.IfMatch)
	if err != nil {
		return nil, err
	}
	in, err := inputs.IntegrationUpdate(req)
	if err != nil {
		return nil, err
	}
	in.Revision = &revision
	v, err := h.integrations.Update(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID), in)
	if err != nil {
		return nil, err
	}
	res := integrationResource(v)
	return &externalapi.IntegrationsGetOKHeaders{ETag: etag.Of(int64(res.Revision)), Response: res}, nil
}

// IntegrationsRegenerateKey gives the Integration a new hook key: the old hook URL stops
// working at once. Hidden from MCP, because it breaks a working URL and needs a person.
func (h *Handlers) IntegrationsRegenerateKey(ctx context.Context, params externalapi.IntegrationsRegenerateKeyParams) (*externalapi.IntegrationsGetOKHeaders, error) {
	v, err := h.integrations.RegenerateKey(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	res := integrationResource(v)
	return &externalapi.IntegrationsGetOKHeaders{ETag: etag.Of(int64(res.Revision)), Response: res}, nil
}

// PresetsList returns the Presets the Instance offers with the params schema of each:
// how an agent learns what an Integration's `params` takes.
func (h *Handlers) PresetsList(_ context.Context) (*externalapi.PresetListHeaders, error) {
	choosable := h.integrations.Choosable()
	items := make([]externalapi.PresetResource, 0, len(choosable))
	for _, p := range choosable {
		items = append(items, externalapi.PresetResource{
			Name: p.Name(), Description: p.Description(),
			ParamsSchema: externalapi.JsonObject(integrations.RawOf(p.ParamsSchema())),
		})
	}
	return &externalapi.PresetListHeaders{Response: *mapper.PresetList(pagination.NewestPage[externalapi.PresetResource]{Items: items})}, nil
}

// IntegrationsDelete deletes an Integration for good (ADR 0049): it leaves the list and gives up
// the default, unless live work uses it (409).
func (h *Handlers) IntegrationsDelete(ctx context.Context, params externalapi.IntegrationsDeleteParams) (*externalapi.IntegrationsDeleteNoContent, error) {
	if err := h.integrationDeletion.Delete(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID)); err != nil {
		return nil, err
	}
	return &externalapi.IntegrationsDeleteNoContent{}, nil
}

// integrationResource maps the Integration's View: the row with goverter, then what the module
// built beside it (the redacted config and params, the hook URL and the Provider limit).
func integrationResource(v integrations.View) externalapi.IntegrationResource {
	res := mapper.IntegrationToResource(v.Row)
	res.ProviderLimit = mapper.ProviderLimitToStatus(v.ProviderLimit)
	res.Params = externalapi.JsonObject(maskedParams(v))
	res.SecretsRetiring = v.SecretsRetiring
	res.HookUrl = v.HookURL
	// The config is a oneOf per provider, which goverter cannot express: only the wrapper
	// is hand-written, the members are mapped by goverter.
	cfg := v.Config
	switch cfg.Kind() {
	case integrations.KindSMTP:
		res.Config = externalapi.IntegrationConfig{OneOf: externalapi.NewSmtpConfigIntegrationConfigSum(mapper.SmtpConfigToResource(*cfg.SMTP))}
	case integrations.KindSESCompatible:
		res.Config = externalapi.IntegrationConfig{OneOf: externalapi.NewSesCompatibleConfigIntegrationConfigSum(mapper.SesCompatibleConfigToResource(*cfg.SES))}
	case integrations.KindSES:
		res.Config = externalapi.IntegrationConfig{OneOf: externalapi.NewSesConfigIntegrationConfigSum(mapper.SesConfigToResource(*cfg.SES))}
	case integrations.KindInbox:
		res.Config = externalapi.IntegrationConfig{OneOf: externalapi.NewInboxConfigIntegrationConfigSum(externalapi.InboxConfig{Kind: externalapi.InboxConfigKindInbox})}
	case integrations.KindTelegram:
		res.Config = externalapi.IntegrationConfig{OneOf: externalapi.NewTelegramConfigIntegrationConfigSum(mapper.TelegramConfigToResource(*cfg.Telegram))}
	case integrations.KindTwilioAPIKey:
		res.Config = externalapi.IntegrationConfig{OneOf: externalapi.NewTwilioApiKeyConfigIntegrationConfigSum(mapper.TwilioApiKeyConfigToResource(*cfg.Twilio))}
	case integrations.KindTwilioAuthToken:
		res.Config = externalapi.IntegrationConfig{OneOf: externalapi.NewTwilioAuthTokenConfigIntegrationConfigSum(mapper.TwilioAuthTokenConfigToResource(*cfg.Twilio))}
	}
	return res
}

// maskedParams is an Integration's params as /api reads them: each secret with a stored value shown
// as the mask, which a write may send back to keep it.
func maskedParams(v integrations.View) map[string]jx.Raw {
	out := maps.Clone(v.Params)
	if out == nil {
		out = map[string]jx.Raw{}
	}
	for _, name := range v.SecretsSet {
		out[name] = jx.Raw(strconv.Quote(integrations.SecretMask))
	}
	return out
}
