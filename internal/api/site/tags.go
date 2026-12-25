package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) SiteTagsList(ctx context.Context, params siteapi.SiteTagsListParams) (*siteapi.SiteTagsListOK, error) {
	scoped := workspaceScope(ctx)

	page, err := h.Tags.List(ctx, scoped, params.Search.Or(""), pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.TagsListPage(page), nil
}

func (h *Handlers) SiteTagsListForContact(ctx context.Context, params siteapi.SiteTagsListForContactParams) (*siteapi.SiteTagsListForContactOK, error) {
	scoped := workspaceScope(ctx)
	id := resources.EntityKey(params.ContactID)

	page, err := h.Tags.ForContact(ctx, scoped, id, pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.TagsListForContactPage(page), nil
}

func (h *Handlers) SiteTagsApply(ctx context.Context, req *siteapi.ApplyTagInput, params siteapi.SiteTagsApplyParams) (*siteapi.SiteTagResource, error) {
	scoped := workspaceScope(ctx)
	id := resources.EntityKey(params.ContactID)

	t, err := h.Contacts.ApplyTag(ctx, scoped, id, string(req.Name))
	if err != nil {
		return nil, err
	}
	return new(mapper.TagToResource(t)), nil
}

// SiteTagsRemove takes a Tag off a Contact by the Tag's id; the Tag stays in the catalogue.
func (h *Handlers) SiteTagsRemove(ctx context.Context, params siteapi.SiteTagsRemoveParams) error {
	scoped := workspaceScope(ctx)

	return h.Contacts.RemoveTagByID(ctx, scoped, resources.EntityKey(params.ContactID), resources.EntityKey(params.TagID))
}

// SiteTagApplicationsCreate gives a Tag to the Contacts selected in the list.
func (h *Handlers) SiteTagApplicationsCreate(ctx context.Context, req *siteapi.SiteContactsTagInput, _ siteapi.SiteTagApplicationsCreateParams) error {
	return h.Contacts.ApplyTagToAll(ctx, workspaceScope(ctx), convert.Keys(req.ContactIds), string(req.Name))
}

// SiteTagRemovalsCreate takes a Tag off the Contacts selected in the list.
func (h *Handlers) SiteTagRemovalsCreate(ctx context.Context, req *siteapi.SiteContactsTagInput, _ siteapi.SiteTagRemovalsCreateParams) error {
	return h.Contacts.RemoveTagFromAll(ctx, workspaceScope(ctx), convert.Keys(req.ContactIds), string(req.Name))
}

// SiteTagsDelete deletes a Tag from the catalogue through the Tag deletion use case, which refuses
// while a Segment, an Automation, a Rule or an armed Broadcast names it (ADR 0049).
func (h *Handlers) SiteTagsDelete(ctx context.Context, params siteapi.SiteTagsDeleteParams) error {
	scoped := workspaceScope(ctx)

	return h.TagDeletion.Delete(ctx, scoped, resources.EntityKey(params.TagID))
}
