package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) TagsList(ctx context.Context, params externalapi.TagsListParams) (*externalapi.TagList, error) {
	page, err := h.tags.Page(ctx, auth.TokenScoped(ctx), pagination.NewestParamsOf(params.Cursor, params.Limit))
	if err != nil {
		return nil, err
	}
	return mapper.TagList(page), nil
}

func (h *Handlers) TagsListForContact(ctx context.Context, params externalapi.TagsListForContactParams) (*externalapi.TagList, error) {
	page, err := h.tags.PageForContact(ctx, auth.TokenScoped(ctx), int64(params.ContactId), pagination.NewestParamsOf(params.Cursor, params.Limit))
	if err != nil {
		return nil, err
	}
	return mapper.TagList(page), nil
}

func (h *Handlers) TagsApply(ctx context.Context, req *externalapi.ApplyTagInput, params externalapi.TagsApplyParams) (*externalapi.TagResource, error) {
	id := int64(params.ContactId)

	scoped := auth.TokenScoped(ctx)
	t, err := h.contacts.ApplyTag(ctx, scoped, id, string(req.Name))
	if err != nil {
		return nil, err
	}
	resource := mapper.TagToResource(t)
	return &resource, nil
}

// TagsRemove takes a Tag off a Contact by the Tag's id; the Tag stays in the catalogue.
func (h *Handlers) TagsRemove(ctx context.Context, params externalapi.TagsRemoveParams) error {
	scoped := auth.TokenScoped(ctx)
	err := h.contacts.RemoveTagByID(ctx, scoped, int64(params.ContactId), int64(params.TagId))
	if err != nil {
		return err
	}
	return nil
}

// TagsDelete deletes a Tag from the catalogue through the Tag deletion use case, which refuses
// while a Segment, an Automation, a Rule or an armed Broadcast names it (ADR 0049).
func (h *Handlers) TagsDelete(ctx context.Context, params externalapi.TagsDeleteParams) error {
	err := h.tagDeletion.Delete(ctx, auth.TokenScoped(ctx), int64(params.ID))
	if err != nil {
		return err
	}
	return nil
}
