package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// SiteOrganizationPeopleList is a page of everyone in the Organization's Workspaces. Access has
// checked the role the operation declares.
func (h *Handlers) SiteOrganizationPeopleList(ctx context.Context, params siteapi.SiteOrganizationPeopleListParams) (*siteapi.SiteOrganizationPeopleListOK, error) {
	in := inputs.OrganizationPeopleList(params)
	in.Page = pagination.ParamsOf(params.Page, params.PageSize)
	page, err := h.OrganizationPeople.List(ctx, organizationCaller(ctx), in)
	if err != nil {
		return nil, err
	}
	return mapper.OrganizationPeopleListPage(page), nil
}

// SiteOrganizationPeopleReactivate gives a Deactivated member of one Workspace of the Organization
// their access back (ADR 0318, ADR 0411).
func (h *Handlers) SiteOrganizationPeopleReactivate(ctx context.Context, params siteapi.SiteOrganizationPeopleReactivateParams) error {
	return h.TeamMembers.ReactivateInOrganization(ctx, organizationCaller(ctx).Owner(), inputs.OrganizationPeopleReactivate(params))
}

// SiteOrganizationPeoplePreviewDeactivation says what deactivating a person everywhere would do
// now, for the confirmation to name.
func (h *Handlers) SiteOrganizationPeoplePreviewDeactivation(ctx context.Context, params siteapi.SiteOrganizationPeoplePreviewDeactivationParams) (*siteapi.SiteOrganizationDeactivationPreview, error) {
	what, err := h.TeamMembers.PreviewEverywhere(ctx, organizationCaller(ctx), resources.EntityKey(params.UserID))
	if err != nil {
		return nil, err
	}
	return new(mapper.DeactivationPreviewToResource(what)), nil
}

// SiteOrganizationPeopleDeactivateEverywhere takes a person's access to every Workspace of the
// Organization (ADR 0411).
func (h *Handlers) SiteOrganizationPeopleDeactivateEverywhere(ctx context.Context, params siteapi.SiteOrganizationPeopleDeactivateEverywhereParams) error {
	return h.TeamMembers.DeactivateEverywhere(ctx, organizationCaller(ctx), resources.EntityKey(params.UserID))
}
