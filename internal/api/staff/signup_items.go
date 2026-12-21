package staff

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/staff/resources"

	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// StaffSignUpItemsList is every Sign-up item of the Instance that is not deleted, in the order of
// the sign-up form.
func (h *Handlers) StaffSignUpItemsList(ctx context.Context) (*staffapi.StaffSignupItemList, error) {
	items, err := h.items.List(ctx)
	if err != nil {
		return nil, err
	}
	return mapper.SignupItemsListPage(pagination.Whole(items)), nil
}

// StaffSignUpItemsCreate adds a Sign-up item.
func (h *Handlers) StaffSignUpItemsCreate(ctx context.Context, req *staffapi.StaffSignupItemInput) (*staffapi.StaffSignupItemResource, error) {
	it, err := h.items.Add(ctx, auth.StaffMember(ctx).ID, inputs.SignupItemCreate(req))
	if err != nil {
		return nil, err
	}
	return new(mapper.SignupItemToResource(it)), nil
}

// StaffSignUpItemsGet is one Sign-up item.
func (h *Handlers) StaffSignUpItemsGet(ctx context.Context, params staffapi.StaffSignUpItemsGetParams) (*staffapi.StaffSignupItemResource, error) {
	it, err := h.items.Get(ctx, resources.EntityKey(params.SignUpItemID))
	if err != nil {
		return nil, err
	}
	return new(mapper.SignupItemToResource(it)), nil
}

// StaffSignUpItemsUpdate changes a Sign-up item.
func (h *Handlers) StaffSignUpItemsUpdate(ctx context.Context, req *staffapi.StaffSignupItemUpdate, params staffapi.StaffSignUpItemsUpdateParams) (*staffapi.StaffSignupItemResource, error) {
	in := inputs.SignupItemUpdate(req)
	in.ID = resources.EntityKey(params.SignUpItemID)
	it, err := h.items.Update(ctx, auth.StaffMember(ctx).ID, in)
	if err != nil {
		return nil, err
	}
	return new(mapper.SignupItemToResource(it)), nil
}

// StaffSignUpItemOrderReplace puts the Sign-up items in a new order.
func (h *Handlers) StaffSignUpItemOrderReplace(ctx context.Context, req *staffapi.StaffSignupItemOrder) (*staffapi.StaffSignupItemList, error) {
	items, err := h.items.Reorder(ctx, auth.StaffMember(ctx).ID, inputs.SignupItemOrder(req.Ids))
	if err != nil {
		return nil, err
	}
	return mapper.SignupItemsListPage(pagination.Whole(items)), nil
}

// StaffSignUpItemsDelete deletes a Sign-up item.
func (h *Handlers) StaffSignUpItemsDelete(ctx context.Context, params staffapi.StaffSignUpItemsDeleteParams) error {
	return h.items.Delete(ctx, auth.StaffMember(ctx).ID, resources.EntityKey(params.SignUpItemID))
}

// StaffSignUpItemsListVersions is every published version of the item's Legal document.
func (h *Handlers) StaffSignUpItemsListVersions(ctx context.Context, params staffapi.StaffSignUpItemsListVersionsParams) (*staffapi.StaffLegalDocumentVersionList, error) {
	versions, err := h.items.Versions(ctx, resources.EntityKey(params.SignUpItemID))
	if err != nil {
		return nil, err
	}
	return mapper.VersionsListPage(pagination.Whole(versions)), nil
}

// StaffSignUpItemsSaveDraft saves the draft of the item's Legal document.
func (h *Handlers) StaffSignUpItemsSaveDraft(ctx context.Context, req *staffapi.StaffLegalDocumentDraftInput, params staffapi.StaffSignUpItemsSaveDraftParams) (*staffapi.StaffSignupItemResource, error) {
	it, err := h.items.SaveDraft(ctx, resources.EntityKey(params.SignUpItemID), string(req.Draft))
	if err != nil {
		return nil, err
	}
	return new(mapper.SignupItemToResource(it)), nil
}

// StaffSignUpItemsCreateVersion publishes the draft as a new version, recorded with the signed-in Staff
// member.
func (h *Handlers) StaffSignUpItemsCreateVersion(ctx context.Context, req *staffapi.StaffLegalDocumentPublishInput, params staffapi.StaffSignUpItemsCreateVersionParams) (*staffapi.StaffSignupItemResource, error) {
	in := inputs.SignupItemPublish(req)
	in.ID = resources.EntityKey(params.SignUpItemID)
	it, err := h.items.Publish(ctx, auth.StaffMember(ctx).ID, in)
	if err != nil {
		return nil, err
	}
	return new(mapper.SignupItemToResource(it)), nil
}
