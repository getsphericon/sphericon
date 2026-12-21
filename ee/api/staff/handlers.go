// Package staff is the handlers of the Staff console's Enterprise sections under /staff (ADR 0026, ADR 0063),
// with the core Staff member's session check (internal/domain/identity/staffmembers).
// A handler receives the request, calls the module ee/domain/insights/workspaceoversight and maps what it returns; the
// Edition (ee) builds the surfaces and the composition root mounts them.
//
// Governed by ee/LICENSE.
package staff

import (
	"context"
	"net/http"

	"github.com/getsphericon/sphericon/ee/api/staff/resources"

	"github.com/getsphericon/sphericon/ee/api/staff/staffeeerror"
	"github.com/getsphericon/sphericon/ee/domain/insights/workspaceoversight"
	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

// Surface is the Enterprise part of the /staff API: the handlers and the security handler
// over one Module, for the composition root to mount behind the core /staff surface. The
// session is the core Staff member's (internal/domain/identity/staffmembers).
type Surface struct {
	handlers *Handlers
	security *SecurityHandler
}

// NewSurface builds the surface.
func NewSurface(m *workspaceoversight.Module, s *staffmembers.Sessions) *Surface {
	return &Surface{handlers: &Handlers{module: m}, security: &SecurityHandler{sessions: s}}
}

// Server builds the ogen server under the /staff prefix.
func (s *Surface) Server(opts ...staffeeapi.ServerOption) (http.Handler, error) {
	return staffeeapi.NewServer(s.handlers, s.security,
		append([]staffeeapi.ServerOption{staffeeapi.WithPathPrefix(paths.Staff), staffeeapi.WithErrorHandler(staffeeerror.ErrorHandler)}, opts...)...)
}

// Handlers implements staffeeapi.Handler.
type Handlers struct {
	module *workspaceoversight.Module
}

var _ staffeeapi.Handler = (*Handlers)(nil)

// NewError answers a handler failure with this surface’s Problem Details.
func (*Handlers) NewError(ctx context.Context, err error) *staffeeapi.ProblemDetailsStatusCodeWithHeaders {
	return staffeeerror.NewError(ctx, err)
}

// SecurityHandler implements staffeeapi.SecurityHandler: the core Staff member cookie.
type SecurityHandler struct{ sessions *staffmembers.Sessions }

var _ staffeeapi.SecurityHandler = (*SecurityHandler)(nil)

// HandleAPIKeyAuth authenticates the Staff member cookie and puts the Staff member in the
// context.
func (h *SecurityHandler) HandleAPIKeyAuth(ctx context.Context, operation staffeeapi.OperationName, t staffeeapi.APIKeyAuth) (context.Context, error) {
	ctx, err := auth.AuthenticateStaff(ctx, h.sessions, t.APIKey)
	if err != nil {
		return ctx, err
	}
	return ctx, staffmembers.RequireOperation(auth.StaffMember(ctx), permissions, operation)
}

// StaffWorkspacesList is a page of Workspaces, newest first, narrowed by an id or name
// search. Metadata only: no Contacts, content or Events.
func (h *Handlers) StaffWorkspacesList(ctx context.Context, params staffeeapi.StaffWorkspacesListParams) (*staffeeapi.StaffWorkspacesListOK, error) {
	page, err := h.module.ListWorkspaces(ctx, staffInputs.WorkspacesList(params), pagination.ParamsOf(params.Page, params.PageSize))
	if err != nil {
		return nil, err
	}
	return staffMapper.WorkspacesListPage(page), nil
}

// StaffWorkspacesGet is one Workspace's metadata and suspension state.
func (h *Handlers) StaffWorkspacesGet(ctx context.Context, params staffeeapi.StaffWorkspacesGetParams) (*staffeeapi.StaffWorkspaceDetailResource, error) {
	d, err := h.module.GetWorkspace(ctx, resources.StaffeeEntityKey(params.WorkspaceID))
	if err != nil {
		return nil, err
	}
	res := staffMapper.WorkspaceDetailToResource(d, auth.StaffMember(ctx).ID)
	return &res, nil
}

// StaffWorkspacesGetSendCap is a Workspace's Send cap and its sends over the last 24 hours.
func (h *Handlers) StaffWorkspacesGetSendCap(ctx context.Context, params staffeeapi.StaffWorkspacesGetSendCapParams) (*staffeeapi.StaffSendCap, error) {
	d, err := h.module.GetSendCap(ctx, resources.StaffeeEntityKey(params.WorkspaceID))
	if err != nil {
		return nil, err
	}
	return new(staffMapper.SendCapToResource(d)), nil
}

// StaffWorkspacesSetSendCap sets a Workspace's Send cap as the signed-in Staff member.
func (h *Handlers) StaffWorkspacesSetSendCap(ctx context.Context, req *staffeeapi.StaffSendCapInput, params staffeeapi.StaffWorkspacesSetSendCapParams) (*staffeeapi.StaffWorkspaceChange, error) {
	return h.setSendCap(ctx, params.WorkspaceID, staffInputs.SendCapSet(req))
}

// StaffWorkspacesClearSendCap removes a Workspace's Send cap as the signed-in Staff member.
func (h *Handlers) StaffWorkspacesClearSendCap(ctx context.Context, params staffeeapi.StaffWorkspacesClearSendCapParams) (*staffeeapi.StaffWorkspaceChange, error) {
	return h.setSendCap(ctx, params.WorkspaceID, staffInputs.SendCapClear(params))
}

// setSendCap is the change both Send cap operations make.
func (h *Handlers) setSendCap(ctx context.Context, wsID staffeeapi.EntityID, in workspaceoversight.SetSendCapInput) (*staffeeapi.StaffWorkspaceChange, error) {
	in.By = auth.StaffMember(ctx)
	changed, err := h.module.SetSendCap(ctx, resources.StaffeeEntityKey(wsID), in)
	if err != nil {
		return nil, err
	}
	return new(staffMapper.WorkspaceChangeToResult(resources.WorkspaceChange{Changed: changed})), nil
}

// StaffWorkspacesSuspend freezes a Workspace's outbound sending as the signed-in
// Staff member, whose id the audit trail keeps while customers see "Sphericon staff".
func (h *Handlers) StaffWorkspacesSuspend(ctx context.Context, req *staffeeapi.StaffSuspendInput, params staffeeapi.StaffWorkspacesSuspendParams) (*staffeeapi.StaffWorkspaceChange, error) {
	in := staffInputs.WorkspaceSuspend(req)
	in.By = auth.StaffMember(ctx)
	changed, err := h.module.SuspendWorkspace(ctx, resources.StaffeeEntityKey(params.WorkspaceID), in)
	if err != nil {
		return nil, err
	}
	return new(staffMapper.WorkspaceChangeToResult(resources.WorkspaceChange{Changed: changed})), nil
}

// StaffWorkspacesUnsuspend lifts a Workspace's suspension as the signed-in Staff member.
func (h *Handlers) StaffWorkspacesUnsuspend(ctx context.Context, params staffeeapi.StaffWorkspacesUnsuspendParams) (*staffeeapi.StaffWorkspaceChange, error) {
	changed, err := h.module.UnsuspendWorkspace(ctx, resources.StaffeeEntityKey(params.WorkspaceID), auth.StaffMember(ctx))
	if err != nil {
		return nil, err
	}
	return new(staffMapper.WorkspaceChangeToResult(resources.WorkspaceChange{Changed: changed})), nil
}

// StaffWorkspacesExempt exempts a Workspace from the abuse detector as the signed-in
// Staff member.
func (h *Handlers) StaffWorkspacesExempt(ctx context.Context, params staffeeapi.StaffWorkspacesExemptParams) (*staffeeapi.StaffWorkspaceChange, error) {
	in := staffInputs.AbuseExempt(params)
	in.Exempt = true
	return h.setExempt(ctx, params.WorkspaceID, in)
}

// StaffWorkspacesUnexempt puts a Workspace back under the abuse detector.
func (h *Handlers) StaffWorkspacesUnexempt(ctx context.Context, params staffeeapi.StaffWorkspacesUnexemptParams) (*staffeeapi.StaffWorkspaceChange, error) {
	in := staffInputs.AbuseUnexempt(params)
	in.Exempt = false
	return h.setExempt(ctx, params.WorkspaceID, in)
}

// setExempt is the change both exemption operations make.
func (h *Handlers) setExempt(ctx context.Context, wsID staffeeapi.EntityID, in workspaceoversight.SetAbuseExemptInput) (*staffeeapi.StaffWorkspaceChange, error) {
	in.By = auth.StaffMember(ctx)
	changed, err := h.module.SetAbuseExempt(ctx, resources.StaffeeEntityKey(wsID), in)
	if err != nil {
		return nil, err
	}
	return new(staffMapper.WorkspaceChangeToResult(resources.WorkspaceChange{Changed: changed})), nil
}
