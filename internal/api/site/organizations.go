package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/identity/accountlink"
)

// SiteOrganizationsGet answers the caller's Organization. Access has checked the role the operation
// declares, as for every operation of an Organization.
func (h *Handlers) SiteOrganizationsGet(ctx context.Context, _ siteapi.SiteOrganizationsGetParams) (*siteapi.SiteOrganizationResource, error) {
	o, err := h.Organizations.Get(ctx, organizationCaller(ctx).OrganizationID)
	if err != nil {
		return nil, err
	}
	return mapper.OrganizationToResource(o), nil
}

// SiteOrganizationsUpdate renames the caller's Organization on the revision the form read.
func (h *Handlers) SiteOrganizationsUpdate(ctx context.Context, req *siteapi.SiteUpdateOrganizationInput, _ siteapi.SiteOrganizationsUpdateParams) (*siteapi.SiteOrganizationResource, error) {
	o, err := h.Organizations.Rename(ctx, organizationCaller(ctx), inputs.OrganizationRename(req))
	if err != nil {
		return nil, err
	}
	return mapper.OrganizationToResource(o), nil
}

// SiteOrganizationsPreviewDeletion answers what a deletion of the caller's Organization would
// meet.
func (h *Handlers) SiteOrganizationsPreviewDeletion(ctx context.Context, _ siteapi.SiteOrganizationsPreviewDeletionParams) (*siteapi.SiteOrganizationDeletion, error) {
	standing, err := h.OrganizationDeletion.Preview(ctx, organizationCaller(ctx))
	if err != nil {
		return nil, err
	}
	return new(mapper.OrganizationDeletionToResource(standing)), nil
}

// SiteOrganizationsDelete deletes the caller's Organization. The typed name is the frontend's
// confirmation, never the server's (ADR 0330).
func (h *Handlers) SiteOrganizationsDelete(ctx context.Context, _ siteapi.SiteOrganizationsDeleteParams) error {
	return h.OrganizationDeletion.Delete(ctx, organizationCaller(ctx))
}

// SiteOrganizationsListHolds answers the Staff holds on the caller's Organization, for either role
// in it.
func (h *Handlers) SiteOrganizationsListHolds(ctx context.Context, _ siteapi.SiteOrganizationsListHoldsParams) ([]siteapi.SiteOrganizationHold, error) {
	held, err := h.Holds.OfOrganization(ctx, organizationCaller(ctx).OrganizationID)
	if err != nil {
		return nil, err
	}
	return mapper.OrganizationHoldsToResources(held), nil
}

// SiteOrganizationWorkspacesList answers every Workspace of the caller's Organization.
func (h *Handlers) SiteOrganizationWorkspacesList(ctx context.Context, _ siteapi.SiteOrganizationWorkspacesListParams) ([]siteapi.SiteOrganizationWorkspaceResource, error) {
	list, err := h.Organizations.Workspaces(ctx, organizationCaller(ctx).OrganizationID)
	if err != nil {
		return nil, err
	}
	return mapper.OrganizationWorkspacesToResources(list), nil
}

// SiteOrganizationWorkspacesTakeOwnership makes the caller an Owner of a Workspace of their
// Organization.
func (h *Handlers) SiteOrganizationWorkspacesTakeOwnership(ctx context.Context, params siteapi.SiteOrganizationWorkspacesTakeOwnershipParams) error {
	return h.Organizations.TakeOwnership(ctx, organizationCaller(ctx), resources.EntityKey(params.WorkspaceID))
}

// SiteOrganizationOwnersAppoint makes a person of the caller's Organization an Organization Owner.
func (h *Handlers) SiteOrganizationOwnersAppoint(ctx context.Context, params siteapi.SiteOrganizationOwnersAppointParams) error {
	return h.Organizations.Appoint(ctx, organizationCaller(ctx), resources.EntityKey(params.UserID))
}

// SiteOrganizationOwnersRemove takes the role from an Organization Owner, the caller among them.
func (h *Handlers) SiteOrganizationOwnersRemove(ctx context.Context, params siteapi.SiteOrganizationOwnersRemoveParams) error {
	return h.OrganizationAccess.RemoveOwner(ctx, organizationCaller(ctx), resources.EntityKey(params.UserID))
}

// SiteOrganizationOwnersHandOver hands the caller's Organization over to another person.
func (h *Handlers) SiteOrganizationOwnersHandOver(ctx context.Context, params siteapi.SiteOrganizationOwnersHandOverParams) error {
	return h.OrganizationAccess.HandOver(ctx, organizationCaller(ctx), resources.EntityKey(params.UserID))
}

// SiteNewWorkspaceGet answers what the creation of a Workspace asks the signed-in User.
func (h *Handlers) SiteNewWorkspaceGet(ctx context.Context) (*siteapi.SiteNewWorkspaceResource, error) {
	offer, err := h.Organizations.CreationOffer(ctx, auth.GetSiteAuth(ctx).User)
	if err != nil {
		return nil, err
	}
	return new(mapper.NewWorkspaceToResource(offer)), nil
}

// SiteOrganizationsCreateAccountLinkToken mints the caller's Account link token, for either role in
// the Organization. Without the installation's configuration it answers 404.
func (h *Handlers) SiteOrganizationsCreateAccountLinkToken(ctx context.Context, _ siteapi.SiteOrganizationsCreateAccountLinkTokenParams) (*siteapi.SiteAccountLinkResource, error) {
	c := organizationCaller(ctx)
	token, expires, err := h.AccountLink.Token(accountlink.Subject{UserID: c.UserID, OrganizationID: c.OrganizationID, Role: c.Role}, h.Clock())
	if err != nil {
		return nil, err
	}
	return new(mapper.AccountLinkToResource(resources.AccountLink{URL: h.AccountLink.Address(), Token: token, ExpiresAt: expires})), nil
}
