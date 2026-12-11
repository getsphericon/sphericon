package external

import (
	"context"
	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) TagsList(ctx context.Context, params externalapi.TagsListParams) (*externalapi.TagListHeaders, error) {
	page, err := h.tags.Page(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit))
	if err != nil {
		return nil, err
	}
	return &externalapi.TagListHeaders{Response: *mapper.TagList(page)}, nil
}

func (h *Handlers) TagsListForContact(ctx context.Context, params externalapi.TagsListForContactParams) (*externalapi.TagListHeaders, error) {
	page, err := h.tags.PageForContact(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ContactId), pagination.NewestParamsOf(params.Cursor, params.Limit))
	if err != nil {
		return nil, err
	}
	return &externalapi.TagListHeaders{Response: *mapper.TagList(page)}, nil
}

func (h *Handlers) TagsApply(ctx context.Context, req *externalapi.ApplyTagInput, params externalapi.TagsApplyParams) (*externalapi.TagResourceHeaders, error) {
	id := resources.EntityKey(params.ContactId)

	scoped := auth.TokenScoped(ctx)
	t, err := h.contacts.ApplyTag(ctx, scoped, id, string(req.Name))
	if err != nil {
		return nil, err
	}
	resource := mapper.TagToResource(t)
	return &externalapi.TagResourceHeaders{Response: resource}, nil
}

// TagsRemove takes a Tag off a Contact by the Tag's id; the Tag stays in the catalogue.
func (h *Handlers) TagsRemove(ctx context.Context, params externalapi.TagsRemoveParams) (*externalapi.TagsRemoveNoContent, error) {
	scoped := auth.TokenScoped(ctx)
	err := h.contacts.RemoveTagByID(ctx, scoped, resources.EntityKey(params.ContactId), resources.EntityKey(params.TagId))
	if err != nil {
		return nil, err
	}
	return &externalapi.TagsRemoveNoContent{}, nil
}

// TagsDelete deletes a Tag from the catalogue through the Tag deletion use case, which refuses
// while a Segment, an Automation, a Rule or an armed Broadcast names it (ADR 0049).
func (h *Handlers) TagsDelete(ctx context.Context, params externalapi.TagsDeleteParams) (*externalapi.TagsDeleteNoContent, error) {
	err := h.tagDeletion.Delete(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ID))
	if err != nil {
		return nil, err
	}
	return &externalapi.TagsDeleteNoContent{}, nil
}
