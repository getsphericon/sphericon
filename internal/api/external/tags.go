package external

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/external/resources"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

func (h *Handlers) TagsList(ctx context.Context, params externalapi.TagsListParams) (externalapi.TagsListRes, error) {
	// The module's one list of the catalogue, the one /site's Tags list reads, with no search.
	page, err := h.Tags.List(ctx, auth.TokenScoped(ctx), "", pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.TagPage(page), nil
}

func (h *Handlers) TagsListForContact(ctx context.Context, params externalapi.TagsListForContactParams) (externalapi.TagsListForContactRes, error) {
	// The module's one list of a Contact's Tags, the one /site reads.
	page, err := h.Tags.ForContact(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.ContactID), pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.ContactTagPage(page), nil
}

func (h *Handlers) TagsApply(ctx context.Context, req *externalapi.ApplyTagInput, params externalapi.TagsApplyParams) (externalapi.TagsApplyRes, error) {
	id := resources.EntityKey(params.ContactID)

	scoped := auth.TokenScoped(ctx)
	t, err := h.Contacts.ApplyTag(ctx, scoped, id, string(req.Name))
	if err != nil {
		return nil, err
	}
	resource := mapper.TagToResource(t)
	return &resource, nil
}

// TagsRemove takes a Tag off a Contact by the Tag's id; the Tag stays in the catalogue.
func (h *Handlers) TagsRemove(ctx context.Context, params externalapi.TagsRemoveParams) (externalapi.TagsRemoveRes, error) {
	scoped := auth.TokenScoped(ctx)
	err := h.Contacts.RemoveTagByID(ctx, scoped, resources.EntityKey(params.ContactID), resources.EntityKey(params.TagID))
	if err != nil {
		return nil, err
	}
	return &externalapi.TagsRemoveNoContent{}, nil
}

// TagsDelete deletes a Tag from the catalogue through the Tag deletion use case, which refuses
// while a Segment, an Automation, a Rule or an armed Broadcast names it (ADR 0049).
func (h *Handlers) TagsDelete(ctx context.Context, params externalapi.TagsDeleteParams) (externalapi.TagsDeleteRes, error) {
	err := h.TagDeletion.Delete(ctx, auth.TokenScoped(ctx), resources.EntityKey(params.TagID))
	if err != nil {
		return nil, err
	}
	return &externalapi.TagsDeleteNoContent{}, nil
}
