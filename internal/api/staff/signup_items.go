package staff

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/staff/resources"

	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/api/auth"
)

// StaffSignupItemsList is every Sign-up item of the Instance that is not deleted, in the order of
// the sign-up form.
func (h *Handlers) StaffSignupItemsList(ctx context.Context) (*staffapi.StaffSignupItemList, error) {
	items, err := h.items.List(ctx)
	if err != nil {
		return nil, err
	}
	return &staffapi.StaffSignupItemList{Items: mapper.SignupItemsToResources(items)}, nil
}

// StaffSignupItemsCreate adds a Sign-up item.
func (h *Handlers) StaffSignupItemsCreate(ctx context.Context, req *staffapi.StaffSignupItemInput) (*staffapi.StaffSignupItemResource, error) {
	it, err := h.items.Add(ctx, auth.StaffMember(ctx).ID, inputs.SignupItemCreate(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.SignupItemToResource(it)), nil
}

// StaffSignupItemsGet is one Sign-up item.
func (h *Handlers) StaffSignupItemsGet(ctx context.Context, params staffapi.StaffSignupItemsGetParams) (*staffapi.StaffSignupItemResource, error) {
	it, err := h.items.Get(ctx, resources.EntityKey(params.SignupItemId))
	if err != nil {
		return nil, err
	}
	return new(mapper.SignupItemToResource(it)), nil
}

// StaffSignupItemsUpdate changes a Sign-up item.
func (h *Handlers) StaffSignupItemsUpdate(ctx context.Context, req *staffapi.StaffSignupItemUpdate, params staffapi.StaffSignupItemsUpdateParams) (*staffapi.StaffSignupItemResource, error) {
	in := inputs.SignupItemUpdate(req)
	in.ID = resources.EntityKey(params.SignupItemId)
	it, err := h.items.Update(ctx, auth.StaffMember(ctx).ID, in)
	if err != nil {
		return nil, err
	}
	return new(mapper.SignupItemToResource(it)), nil
}

// StaffSignupItemOrderingReplace puts the Sign-up items in a new order.
func (h *Handlers) StaffSignupItemOrderingReplace(ctx context.Context, req *staffapi.StaffSignupItemOrder) (*staffapi.StaffSignupItemList, error) {
	items, err := h.items.Reorder(ctx, auth.StaffMember(ctx).ID, inputs.SignupItemOrder(req.Ids))
	if err != nil {
		return nil, err
	}
	return &staffapi.StaffSignupItemList{Items: mapper.SignupItemsToResources(items)}, nil
}

// StaffSignupItemsDelete deletes a Sign-up item.
func (h *Handlers) StaffSignupItemsDelete(ctx context.Context, params staffapi.StaffSignupItemsDeleteParams) error {
	return h.items.Delete(ctx, auth.StaffMember(ctx).ID, resources.EntityKey(params.SignupItemId))
}

// StaffSignupItemsListVersions is every published version of the item's Legal document.
func (h *Handlers) StaffSignupItemsListVersions(ctx context.Context, params staffapi.StaffSignupItemsListVersionsParams) (*staffapi.StaffLegalDocumentVersionList, error) {
	versions, err := h.items.Versions(ctx, resources.EntityKey(params.SignupItemId))
	if err != nil {
		return nil, err
	}
	return &staffapi.StaffLegalDocumentVersionList{Items: mapper.VersionsToResources(versions)}, nil
}

// StaffSignupItemsSaveDraft saves the draft of the item's Legal document.
func (h *Handlers) StaffSignupItemsSaveDraft(ctx context.Context, req *staffapi.StaffLegalDocumentDraftInput, params staffapi.StaffSignupItemsSaveDraftParams) (*staffapi.StaffSignupItemResource, error) {
	it, err := h.items.SaveDraft(ctx, resources.EntityKey(params.SignupItemId), string(req.Draft))
	if err != nil {
		return nil, err
	}
	return new(mapper.SignupItemToResource(it)), nil
}

// StaffSignupItemsPublish publishes the draft as a new version, recorded with the signed-in Staff
// member.
func (h *Handlers) StaffSignupItemsPublish(ctx context.Context, req *staffapi.StaffLegalDocumentPublishInput, params staffapi.StaffSignupItemsPublishParams) (*staffapi.StaffSignupItemResource, error) {
	in := inputs.SignupItemPublish(req)
	in.ID = resources.EntityKey(params.SignupItemId)
	it, err := h.items.Publish(ctx, auth.StaffMember(ctx).ID, in)
	if err != nil {
		return nil, err
	}
	return new(mapper.SignupItemToResource(it)), nil
}
