package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
)

func (h *Handlers) SiteContactsList(ctx context.Context, params siteapi.SiteContactsListParams) (*siteapi.SiteContactsListOK, error) {
	scoped := workspaceScope(ctx)

	page, err := h.Contacts.ListWithStates(ctx, scoped, pagination.ParamsOf(params.Page, params.PageSize), contacts.ListInput{
		Filter: inputs.ContactsListFilter(params),
		Order:  inputs.ContactsListOrder(params),
	})
	if err != nil {
		return nil, err
	}

	return mapper.ContactsListPage(page), nil
}

func (h *Handlers) SiteContactsCreate(ctx context.Context, req *siteapi.SiteCreateContactInput, _ siteapi.SiteContactsCreateParams) (*siteapi.SiteCreatedContact, error) {
	scoped := workspaceScope(ctx)

	c, err := h.Contacts.Create(ctx, scoped, contactsource.Manual, inputs.ContactCreate(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.ContactCreationToResource(c)), nil
}

func (h *Handlers) SiteContactsGet(ctx context.Context, params siteapi.SiteContactsGetParams) (*siteapi.SiteContactResource, error) {
	scoped := workspaceScope(ctx)

	c, err := h.Contacts.Get(ctx, scoped, resources.EntityKey(params.ContactID))
	if err != nil {
		return nil, err
	}
	return new(mapper.ContactToResource(c)), nil
}

func (h *Handlers) SiteContactsUpdate(ctx context.Context, req *siteapi.SiteUpdateContactInput, params siteapi.SiteContactsUpdateParams) (*siteapi.SiteContactResource, error) {
	scoped := workspaceScope(ctx)

	id := resources.EntityKey(params.ContactID)
	in := inputs.ContactUpdate(req)
	in.Origin = contactsource.Manual
	c, err := h.Contacts.Update(ctx, scoped, id, in)
	if err != nil {
		return nil, err
	}
	return new(mapper.ContactToResource(c)), nil
}

// SiteContactsDelete is Erasure (ADR 0021): irreversible, so owner or admin only.
func (h *Handlers) SiteContactsDelete(ctx context.Context, params siteapi.SiteContactsDeleteParams) error {
	scoped := workspaceScope(ctx)

	id := resources.EntityKey(params.ContactID)
	return h.Erasure.Erase(ctx, scoped, contacterasure.Identifier{ContactID: id}, erasureRequester(ctx))
}
