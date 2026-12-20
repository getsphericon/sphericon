package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) SiteSendingDomainsList(ctx context.Context, params siteapi.SiteSendingDomainsListParams) (*siteapi.SiteSendingDomainsListOK, error) {
	s := workspaceScope(ctx)

	page, err := h.SendingDomains.List(ctx, s, pagination.ParamsOf(params.Page, params.PageSize), inputs.SendingDomainsListFilter(params))
	if err != nil {
		return nil, err
	}
	return mapper.SendingDomainsListPage(page.Map(mapper.SendingDomainToResource)), nil
}

func (h *Handlers) SiteSendingDomainsCreate(ctx context.Context, req *siteapi.CreateSendingDomainInput, _ siteapi.SiteSendingDomainsCreateParams) (*siteapi.SendingDomainResource, error) {
	s := workspaceScope(ctx)

	d, err := h.SendingDomains.Create(ctx, s, inputs.SendingDomainCreate(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.SendingDomainToResource(d)), nil
}

func (h *Handlers) SiteSendingDomainsGet(ctx context.Context, params siteapi.SiteSendingDomainsGetParams) (*siteapi.SiteSendingDomainDetail, error) {
	s := workspaceScope(ctx)

	id := resources.EntityKey(params.SendingDomainId)
	d, err := h.SendingDomains.GetDetail(ctx, s, id)
	if err != nil {
		return nil, err
	}
	return new(mapper.SendingDomainToDetail(d)), nil
}

// SiteSendingDomainsUpdate changes the default Reply-To of a sending domain; verification is untouched.
func (h *Handlers) SiteSendingDomainsUpdate(ctx context.Context, req *siteapi.UpdateSiteSendingDomainInput, params siteapi.SiteSendingDomainsUpdateParams) (*siteapi.SendingDomainResource, error) {
	s := workspaceScope(ctx)

	id := resources.EntityKey(params.SendingDomainId)
	d, err := h.SendingDomains.Update(ctx, s, id, inputs.SendingDomainReplyToUpdate(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.SendingDomainToResource(d)), nil
}

// SiteSendingDomainsDelete deletes a sending domain for good (ADR 0049): it leaves the list. Live
// sends from it refuse it with 409.
func (h *Handlers) SiteSendingDomainsDelete(ctx context.Context, params siteapi.SiteSendingDomainsDeleteParams) error {
	return h.SendingDomainDeletion.Delete(ctx, workspaceScope(ctx), resources.EntityKey(params.SendingDomainId))
}

func (h *Handlers) SiteSendingDomainsVerify(ctx context.Context, params siteapi.SiteSendingDomainsVerifyParams) (*siteapi.SendingDomainResource, error) {
	s := workspaceScope(ctx)

	id := resources.EntityKey(params.SendingDomainId)
	d, err := h.SendingDomains.Verify(ctx, s, id)
	if err != nil {
		return nil, err
	}
	return new(mapper.SendingDomainToResource(d)), nil
}
