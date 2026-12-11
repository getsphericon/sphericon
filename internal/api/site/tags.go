package site

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/site/resources"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) SiteTagsList(ctx context.Context, params siteapi.SiteTagsListParams) (*siteapi.SiteTagsListOK, error) {
	scoped := workspaceScope(ctx)

	all, err := h.tags.List(ctx, scoped, params.Search.Or(""))
	if err != nil {
		return nil, err
	}
	return mapper.TagsListPage(pagination.Paginate(all, pagination.ParamsOf(params.Page, params.PageSize))), nil
}

func (h *Handlers) SiteTagsListForContact(ctx context.Context, params siteapi.SiteTagsListForContactParams) (*siteapi.SiteTagsListForContactOK, error) {
	scoped := workspaceScope(ctx)
	id := resources.EntityKey(params.ContactId)

	mine, err := h.tags.ForContact(ctx, scoped, id)
	if err != nil {
		return nil, err
	}
	return mapper.TagsListForContactPage(pagination.Paginate(mine, pagination.ParamsOf(params.Page, params.PageSize))), nil
}

func (h *Handlers) SiteTagsApply(ctx context.Context, req *siteapi.ApplyTagInput, params siteapi.SiteTagsApplyParams) (*siteapi.SiteTagResource, error) {
	scoped := workspaceScope(ctx)
	id := resources.EntityKey(params.ContactId)

	t, err := h.contacts.ApplyTag(ctx, scoped, id, string(req.Name))
	if err != nil {
		return nil, err
	}
	resource := mapper.TagToResource(t)
	return &resource, nil
}

func (h *Handlers) SiteTagsRemove(ctx context.Context, params siteapi.SiteTagsRemoveParams) error {
	scoped := workspaceScope(ctx)
	id := resources.EntityKey(params.ContactId)

	err := h.contacts.RemoveTag(ctx, scoped, id, params.Name)
	if err != nil {
		return err
	}
	return nil
}

// SiteTagsDelete deletes a Tag from the catalogue through the Tag deletion use case, which refuses
// while a Segment, an Automation, a Rule or an armed Broadcast names it (ADR 0049).
func (h *Handlers) SiteTagsDelete(ctx context.Context, params siteapi.SiteTagsDeleteParams) error {
	scoped := workspaceScope(ctx)

	err := h.tagDeletion.Delete(ctx, scoped, resources.EntityKey(params.ID))
	if err != nil {
		return err
	}
	return nil
}
