package external

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/kernel/apilinks"
	"github.com/getsphericon/sphericon/internal/kernel/etag"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) TemplatesList(ctx context.Context, params externalapi.TemplatesListParams) (*externalapi.TemplateListHeaders, error) {
	page, err := h.templates.Page(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit), "")
	if err != nil {
		return nil, err
	}
	return &externalapi.TemplateListHeaders{Response: *mapper.TemplateList(page)}, nil
}

func (h *Handlers) TemplatesCreate(ctx context.Context, req *externalapi.CreateTemplateInput, _ externalapi.TemplatesCreateParams) (*externalapi.TemplateResourceHeaders, error) {
	scoped := auth.TokenScoped(ctx)
	tpl, err := h.templates.Create(ctx, scoped, inputs.TemplateCreate(req))
	if err != nil {
		return nil, err
	}
	res := mapper.EmailTemplateToResource(tpl)
	return &externalapi.TemplateResourceHeaders{ETag: etag.Of(int64(res.Revision)), Location: apilinks.TemplatesGet(idOf(res.ID)).String(), Response: res}, nil
}

func (h *Handlers) TemplatesGet(ctx context.Context, params externalapi.TemplatesGetParams) (*externalapi.TemplatesGetOKHeaders, error) {
	id := resources.EntityKey(params.ID)

	scoped := auth.TokenScoped(ctx)
	tpl, err := h.templates.Get(ctx, scoped, id)
	if err != nil {
		return nil, err
	}
	res := mapper.EmailTemplateToResource(tpl)
	return &externalapi.TemplatesGetOKHeaders{ETag: etag.Of(int64(res.Revision)), Response: res}, nil
}

func (h *Handlers) TemplatesUpdate(ctx context.Context, req *externalapi.UpdateTemplateInput, params externalapi.TemplatesUpdateParams) (*externalapi.TemplatesGetOKHeaders, error) {
	revision, err := problem.RevisionOf(params.IfMatch)
	if err != nil {
		return nil, err
	}
	id := resources.EntityKey(params.ID)

	scoped := auth.TokenScoped(ctx)
	in := inputs.TemplateUpdate(req)
	in.Revision = &revision
	tpl, err := h.templates.Update(ctx, scoped, id, in)
	if err != nil {
		return nil, err
	}
	res := mapper.EmailTemplateToResource(tpl)
	return &externalapi.TemplatesGetOKHeaders{ETag: etag.Of(int64(res.Revision)), Response: res}, nil
}

func (h *Handlers) TemplatesDelete(ctx context.Context, params externalapi.TemplatesDeleteParams) (*externalapi.TemplatesDeleteNoContent, error) {
	id := resources.EntityKey(params.ID)

	scoped := auth.TokenScoped(ctx)
	err := h.templates.Delete(ctx, scoped, id)
	if err != nil {
		return nil, err
	}
	return &externalapi.TemplatesDeleteNoContent{}, nil
}
