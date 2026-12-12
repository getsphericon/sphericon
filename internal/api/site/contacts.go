package site

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/site/resources"

	"github.com/getsphericon/sphericon/ent/contact"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
)

func (h *Handlers) SiteContactsList(ctx context.Context, params siteapi.SiteContactsListParams) (*siteapi.SiteContactsListOK, error) {
	scoped := workspaceScope(ctx)

	page, err := h.Contacts.ListWithStates(ctx, scoped, pagination.ParamsOf(params.Page, params.PageSize), inputs.ContactsListFilter(params))
	if err != nil {
		return nil, err
	}

	return mapper.ContactsListPage(page), nil
}

func (h *Handlers) SiteContactsCreate(ctx context.Context, req *siteapi.SiteCreateContactInput, _ siteapi.SiteContactsCreateParams) (*siteapi.SiteContactResource, error) {
	scoped := workspaceScope(ctx)

	c, err := h.Contacts.Create(ctx, scoped, contact.SourceManual, inputs.ContactCreate(req))
	if err != nil {
		return nil, err
	}
	res := mapper.ContactToResource(c)
	return &res, nil
}

func (h *Handlers) SiteContactsGet(ctx context.Context, params siteapi.SiteContactsGetParams) (*siteapi.SiteContactResource, error) {
	scoped := workspaceScope(ctx)

	c, err := h.Contacts.Get(ctx, scoped, resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	res := mapper.ContactToResource(c)
	return &res, nil
}

func (h *Handlers) SiteContactsUpdate(ctx context.Context, req *siteapi.SiteUpdateContactInput, params siteapi.SiteContactsUpdateParams) (*siteapi.SiteContactResource, error) {
	scoped := workspaceScope(ctx)

	id := resources.EntityKey(params.ID)
	c, err := h.Contacts.Update(ctx, scoped, id, inputs.ContactUpdate(req))
	if err != nil {
		return nil, err
	}
	res := mapper.ContactToResource(c)
	return &res, nil
}

// SiteContactsDelete is Erasure (ADR 0021): irreversible, so owner or admin only.
func (h *Handlers) SiteContactsDelete(ctx context.Context, params siteapi.SiteContactsDeleteParams) error {
	scoped := workspaceScope(ctx)

	id := resources.EntityKey(params.ID)
	err := h.Erasure.Erase(ctx, scoped, contacterasure.Identifier{ContactID: id},
		contacterasure.Requester{Kind: contacterasure.RequesterUser, ID: auth.GetSiteAuth(ctx).User.ID})
	if err != nil {
		return err
	}
	return nil
}
