package external

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/kernel/apilinks"
	"github.com/getsphericon/sphericon/internal/kernel/etag"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// webhookResource maps the endpoint; the signing secret is deliberately never part of an
// /api response.
func webhookResource(e webhookendpoints.Endpoint) externalapi.WebhookResource {
	return mapper.WebhookToResource(e.WebhookEndpoint)
}

func (h *Handlers) WebhooksList(ctx context.Context, params externalapi.WebhooksListParams) (*externalapi.WebhookListHeaders, error) {
	page, err := h.webhooks.Page(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit), "")
	if err != nil {
		return nil, err
	}
	return &externalapi.WebhookListHeaders{Response: *mapper.WebhookList(page.Map(webhookResource))}, nil
}

func (h *Handlers) WebhooksCreate(ctx context.Context, req *externalapi.CreateWebhookInput, _ externalapi.WebhooksCreateParams) (*externalapi.WebhookResourceHeaders, error) {
	// The signing secret is generated server-side and kept sealed; it is shown
	// only in the app, never through /api.
	e, err := h.webhooks.Create(ctx, auth.TokenScoped(ctx), inputs.WebhookCreate(req))
	if err != nil {
		return nil, err
	}
	res := webhookResource(e)
	return &externalapi.WebhookResourceHeaders{ETag: etag.Of(int64(res.Revision)), Location: apilinks.WebhooksGet(idOf(res.ID)).String(), Response: res}, nil
}

func (h *Handlers) WebhooksGet(ctx context.Context, params externalapi.WebhooksGetParams) (*externalapi.WebhooksGetOKHeaders, error) {
	id := resources.EntityKey(params.ID)

	e, err := h.webhooks.Get(ctx, auth.TokenScoped(ctx), id)
	if err != nil {
		return nil, err
	}
	res := webhookResource(e)
	return &externalapi.WebhooksGetOKHeaders{ETag: etag.Of(int64(res.Revision)), Response: res}, nil
}

func (h *Handlers) WebhooksUpdate(ctx context.Context, req *externalapi.UpdateWebhookInput, params externalapi.WebhooksUpdateParams) (*externalapi.WebhooksGetOKHeaders, error) {
	revision, err := problem.RevisionOf(params.IfMatch)
	if err != nil {
		return nil, err
	}
	id := resources.EntityKey(params.ID)

	in := inputs.WebhookUpdate(req)
	in.Revision = &revision
	e, err := h.webhooks.Update(ctx, auth.TokenScoped(ctx), id, in)
	if err != nil {
		return nil, err
	}
	res := webhookResource(e)
	return &externalapi.WebhooksGetOKHeaders{ETag: etag.Of(int64(res.Revision)), Response: res}, nil
}

func (h *Handlers) WebhooksDelete(ctx context.Context, params externalapi.WebhooksDeleteParams) (*externalapi.WebhooksDeleteNoContent, error) {
	id := resources.EntityKey(params.ID)

	err := h.webhooks.Delete(ctx, auth.TokenScoped(ctx), id)
	if err != nil {
		return nil, err
	}
	return &externalapi.WebhooksDeleteNoContent{}, nil
}
