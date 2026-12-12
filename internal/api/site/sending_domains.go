package site

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) SiteSendingDomainsList(ctx context.Context, params siteapi.SiteSendingDomainsListParams) (*siteapi.SiteSendingDomainsListOK, error) {
	s := workspaceScope(ctx)

	page, err := h.sendingDomains.List(ctx, s, pagination.ParamsOf(params.Page, params.PageSize), params.Search.Or(""))
	if err != nil {
		return nil, err
	}
	return mapper.SendingDomainsListPage(page.Map(mapper.SendingDomainToResource)), nil
}

func (h *Handlers) SiteSendingDomainsCreate(ctx context.Context, req *siteapi.CreateSendingDomainInput, _ siteapi.SiteSendingDomainsCreateParams) (*siteapi.SendingDomainResource, error) {
	s := workspaceScope(ctx)

	d, err := h.sendingDomains.Create(ctx, s, inputs.SendingDomainCreate(req))
	if err != nil {
		return nil, err
	}
	res := mapper.SendingDomainToResource(d)
	return &res, nil
}

func (h *Handlers) SiteSendingDomainsGet(ctx context.Context, params siteapi.SiteSendingDomainsGetParams) (*siteapi.SendingDomainResource, error) {
	s := workspaceScope(ctx)

	id := resources.EntityKey(params.ID)
	d, err := h.sendingDomains.Get(ctx, s, id)
	if err != nil {
		return nil, err
	}
	res := mapper.SendingDomainToResource(d)
	return &res, nil
}

// SiteSendingDomainsDelete deletes a sending domain for good (ADR 0049): it leaves the list. Live
// sends from it refuse it with 409.
func (h *Handlers) SiteSendingDomainsDelete(ctx context.Context, params siteapi.SiteSendingDomainsDeleteParams) error {
	return h.sendingDomainDeletion.Delete(ctx, workspaceScope(ctx), resources.EntityKey(params.ID))
}

func (h *Handlers) SiteSendingDomainsVerify(ctx context.Context, params siteapi.SiteSendingDomainsVerifyParams) (*siteapi.SendingDomainResource, error) {
	s := workspaceScope(ctx)

	id := resources.EntityKey(params.ID)
	d, err := h.sendingDomains.Verify(ctx, s, id)
	if err != nil {
		return nil, err
	}
	res := mapper.SendingDomainToResource(d)
	return &res, nil
}
