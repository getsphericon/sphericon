// Package staff is the handlers of the Enterprise Staff surfaces (ADR 0026, ADR 0063): the Staff
// console's Enterprise sections under /staff, with the core Staff member's session check
// (internal/domain/identity/staffmembers), and the service endpoints under /service, with the Service credential's.
// A handler receives the request, calls the module ee/domain/insights/workspaceoversight and maps what it returns; the
// Edition (ee) builds the surfaces and the composition root mounts them.
//
// Governed by ee/LICENSE, not the AGPL.
package staff

import (
	"context"
	"github.com/getsphericon/sphericon/ee/api/staff/resources"
	"net/http"

	"github.com/getsphericon/sphericon/ee/domain/insights/abusedetector"
	"github.com/getsphericon/sphericon/ee/domain/insights/workspaceoversight"
	"github.com/getsphericon/sphericon/ent"
	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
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

// Server builds the ogen server under the /staff prefix. opts carry what the
// composition root owns (the RFC 7807 error handler).
func (s *Surface) Server(opts ...staffeeapi.ServerOption) (http.Handler, error) {
	return staffeeapi.NewServer(s.handlers, s.security,
		append([]staffeeapi.ServerOption{staffeeapi.WithPathPrefix(paths.Staff)}, opts...)...)
}

// Handlers implements staffeeapi.Handler.
type Handlers struct {
	module *workspaceoversight.Module
}

var _ staffeeapi.Handler = (*Handlers)(nil)

// NewError answers a refused or failed request with the contract's Problem: the status and
// the body are decided once for every surface (internal/api/problem).
func (*Handlers) NewError(ctx context.Context, err error) *staffeeapi.ProblemDetailsStatusCodeWithHeaders {
	return problem.Staffee(ctx, err)
}

// SecurityHandler implements staffeeapi.SecurityHandler: the core Staff member cookie.
type SecurityHandler struct{ sessions *staffmembers.Sessions }

var _ staffeeapi.SecurityHandler = (*SecurityHandler)(nil)

// HandleApiKeyAuth authenticates the Staff member cookie and puts the Staff member in the
// context.
func (h *SecurityHandler) HandleApiKeyAuth(ctx context.Context, operation staffeeapi.OperationName, t staffeeapi.ApiKeyAuth) (context.Context, error) {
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
	d, err := h.module.GetWorkspace(ctx, resources.StaffeeEntityKey(params.WorkspaceId))
	if err != nil {
		return nil, err
	}
	w := d.Workspace
	res := staffMapper.WorkspaceDetailToResource(w)
	res.Holds = staffMapper.HoldsToResources(d.Holds)
	memberID := auth.StaffMember(ctx).ID
	for i, hold := range d.Holds {
		if hold.StaffMemberID != nil && *hold.StaffMemberID == memberID {
			res.Holds[i].SetByCurrentStaff.SetTo(true)
		}
	}
	res.Abuse = staffMapper.AbuseToResource(w)
	res.Abuse.Warning = staffeeapi.NilAbuseWarning{Null: true}
	if d.Breach.Tier != abusedetector.TierNone {
		res.Abuse.Warning = staffeeapi.NewNilAbuseWarning(staffMapper.BreachToWarning(d.Breach))
	}
	res.Deliverability = staffMapper.DeliverabilityToResource(d.Deliverability)
	if d.SentLast24h != nil {
		res.SendCap = staffeeapi.NewOptStaffSendCap(sendCap(w, *d.SentLast24h))
	}
	return &res, nil
}

// StaffWorkspacesSetSendCap sets a Workspace's Send cap as the signed-in Staff member.
func (h *Handlers) StaffWorkspacesSetSendCap(ctx context.Context, req *staffeeapi.StaffSendCapInput, params staffeeapi.StaffWorkspacesSetSendCapParams) (*staffeeapi.StaffWorkspaceChange, error) {
	return h.setSendCap(ctx, params.WorkspaceId, staffInputs.SendCapSet(req))
}

// StaffWorkspacesClearSendCap removes a Workspace's Send cap as the signed-in Staff member.
func (h *Handlers) StaffWorkspacesClearSendCap(ctx context.Context, params staffeeapi.StaffWorkspacesClearSendCapParams) (*staffeeapi.StaffWorkspaceChange, error) {
	return h.setSendCap(ctx, params.WorkspaceId, staffInputs.SendCapClear(params))
}

// setSendCap is the change both Send cap operations make.
func (h *Handlers) setSendCap(ctx context.Context, wsID staffeeapi.EntityId, in workspaceoversight.SetSendCapInput) (*staffeeapi.StaffWorkspaceChange, error) {
	in.By = auth.StaffMember(ctx)
	changed, err := h.module.SetSendCap(ctx, resources.StaffeeEntityKey(wsID), in)
	if err != nil {
		return nil, err
	}
	return &staffeeapi.StaffWorkspaceChange{Changed: changed}, nil
}

// sendCap is the Workspace's Send cap with its sends over the last 24 hours.
func sendCap(w *ent.Workspace, sent int) staffeeapi.StaffSendCap {
	res := staffMapper.SendCapToResource(w)
	res.SentLast24h = narrow.Int32(sent)
	return res
}

// StaffWorkspacesSuspend freezes a Workspace's outbound sending as the signed-in
// Staff member, whose id the audit trail keeps while customers see "Sphericon staff".
func (h *Handlers) StaffWorkspacesSuspend(ctx context.Context, req *staffeeapi.StaffSuspendInput, params staffeeapi.StaffWorkspacesSuspendParams) (*staffeeapi.StaffWorkspaceChange, error) {
	in := staffInputs.WorkspaceSuspend(req)
	in.By = auth.StaffMember(ctx)
	changed, err := h.module.SuspendWorkspace(ctx, resources.StaffeeEntityKey(params.WorkspaceId), in)
	if err != nil {
		return nil, err
	}
	return &staffeeapi.StaffWorkspaceChange{Changed: changed}, nil
}

// StaffWorkspacesUnsuspend lifts a Workspace's suspension as the signed-in Staff member.
func (h *Handlers) StaffWorkspacesUnsuspend(ctx context.Context, params staffeeapi.StaffWorkspacesUnsuspendParams) (*staffeeapi.StaffWorkspaceChange, error) {
	changed, err := h.module.UnsuspendWorkspace(ctx, resources.StaffeeEntityKey(params.WorkspaceId), auth.StaffMember(ctx))
	if err != nil {
		return nil, err
	}
	return &staffeeapi.StaffWorkspaceChange{Changed: changed}, nil
}

// StaffWorkspacesExempt exempts a Workspace from the abuse detector as the signed-in
// Staff member.
func (h *Handlers) StaffWorkspacesExempt(ctx context.Context, params staffeeapi.StaffWorkspacesExemptParams) (*staffeeapi.StaffWorkspaceChange, error) {
	in := staffInputs.AbuseExempt(params)
	in.Exempt = true
	return h.setExempt(ctx, params.WorkspaceId, in)
}

// StaffWorkspacesUnexempt puts a Workspace back under the abuse detector.
func (h *Handlers) StaffWorkspacesUnexempt(ctx context.Context, params staffeeapi.StaffWorkspacesUnexemptParams) (*staffeeapi.StaffWorkspaceChange, error) {
	in := staffInputs.AbuseUnexempt(params)
	in.Exempt = false
	return h.setExempt(ctx, params.WorkspaceId, in)
}

// setExempt is the change both exemption operations make.
func (h *Handlers) setExempt(ctx context.Context, wsID staffeeapi.EntityId, in workspaceoversight.SetAbuseExemptInput) (*staffeeapi.StaffWorkspaceChange, error) {
	in.By = auth.StaffMember(ctx)
	changed, err := h.module.SetAbuseExempt(ctx, resources.StaffeeEntityKey(wsID), in)
	if err != nil {
		return nil, err
	}
	return &staffeeapi.StaffWorkspaceChange{Changed: changed}, nil
}
