package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// The operations of an Organization token (ADR 0412). OrganizationAccess has checked that the
// Organization of the path is the token's, so the handlers take it from the token.

func (h *Handlers) OrganizationWorkspacesList(ctx context.Context, params externalapi.OrganizationWorkspacesListParams) (*externalapi.OrganizationWorkspacePage, error) {
	c := auth.GetOrganizationTokenAuth(ctx).Caller
	page, err := h.OfOrganization.Organizations.WorkspacesPage(ctx, c.OrganizationID, pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return mapper.OrganizationWorkspacePage(page), nil
}

func (h *Handlers) OrganizationWorkspacesCreate(ctx context.Context, req *externalapi.CreateOrganizationWorkspaceInput, _ externalapi.OrganizationWorkspacesCreateParams) (*externalapi.CreatedOrganizationWorkspaceHeaders, error) {
	token := auth.GetOrganizationTokenAuth(ctx)
	in := inputs.OrganizationWorkspaceCreate(req)
	in.MadeByID = token.MadeByID
	created, err := h.OfOrganization.Provisioning.CreateWorkspace(ctx, token.Caller, in)
	if err != nil {
		return nil, err
	}
	return new(mapper.CreatedOrganizationWorkspaceETagged(created)), nil
}

func (h *Handlers) OrganizationWorkspacesGet(ctx context.Context, params externalapi.OrganizationWorkspacesGetParams) (*externalapi.OrganizationWorkspaceResourceHeaders, error) {
	c := auth.GetOrganizationTokenAuth(ctx).Caller
	ws, err := h.OfOrganization.Organizations.Workspace(ctx, c.OrganizationID, resources.EntityKey(params.WorkspaceID))
	if err != nil {
		return nil, err
	}
	return new(mapper.OrganizationWorkspaceETagged(ws)), nil
}

func (h *Handlers) OrganizationWorkspacesUpdate(ctx context.Context, req *externalapi.UpdateOrganizationWorkspaceInput, params externalapi.OrganizationWorkspacesUpdateParams) (*externalapi.OrganizationWorkspaceResourceHeaders, error) {
	c := auth.GetOrganizationTokenAuth(ctx).Caller
	in, err := inputs.OrganizationWorkspaceRename(req, params.IfMatch)
	if err != nil {
		return nil, err
	}
	in.WorkspaceID = resources.EntityKey(params.WorkspaceID)
	ws, err := h.WorkspaceView.RenameOfOrganization(ctx, c, in)
	if err != nil {
		return nil, err
	}
	return new(mapper.OrganizationWorkspaceETagged(ws)), nil
}
