package site

import (
	"context"

	"github.com/getsphericon/sphericon/internal/api/site/resources"

	"github.com/ogen-go/ogen/middleware"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/admission"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

// access is what an operation of /ui declares in the contract (ADR 0061); tools/scopegen
// generates one per operation into operationAccess.
type access struct {
	// workspace is an operation of the Workspace its workspaceId path parameter names.
	workspace bool
	// permissions are what the caller's Role must hold there; none means any member.
	permissions []memberships.Permission
	// whileWithheld lets a caller the Two-factor requirement withholds through (ADR 0020): only
	// switching the requirement off.
	whileWithheld bool
	// organization is the role an operation of the Organization its organizationId path parameter
	// names needs (ADR 0411); empty for any other operation.
	organization organizationrole.Role
}

// errUndeclared refuses an operation the generated table has no entry for: refused to everyone.
var errUndeclared = validation.Denied("site: the operation declares no access", i18n.ErrorsPermissionUnknown).Coded(validation.CodePermissionRequired)

// Access is the ogen middleware of /ui (ADR 0061), and the site's construction point of the
// scoped client (ADR 0017). It admits the signed-in User to the operation (admission.Module.Admit:
// for an operation of a Workspace, the caller's Membership of the Workspace its workspaceId names,
// then the Workspace's Two-factor requirement, unless the operation lets it through), checks the
// Permissions the operation declares and puts the Workspace's *scoped.Scoped (acting as the caller,
// ADR 0022) and the Membership in the context, where the handler reads them with workspaceScope
// and callerMembership. A request without a session passes to an operation of no Workspace (an
// anonymous operation, or an optional session not given). A Workspace that does not exist or of
// which the caller is not a member is workspaces.ErrNotFound (404); a Role without a Permission is
// its refusal (403 permission_required). Every refusal is rendered by the server's error handler.
func (h *Handlers) Access(req middleware.Request, next middleware.Next) (middleware.Response, error) {
	a, ok := operationAccess[req.OperationName]
	if !ok {
		return middleware.Response{}, errUndeclared
	}
	session := auth.GetSiteAuth(req.Context)
	if a.organization != "" {
		return h.admitToOrganization(req, next, session, a.organization)
	}
	if session == nil {
		if a.workspace {
			return middleware.Response{}, workspaces.ErrNotFound
		}
		return next(req)
	}
	r := h.admissionOf(req.Context, session)
	r.WhileWithheld = a.whileWithheld
	if a.workspace {
		id, _ := req.Params.Path("workspaceId")
		workspaceID, _ := id.(siteapi.EntityID)
		if workspaceID == "" {
			// No Workspace is named: never the operation of no Workspace.
			return middleware.Response{}, workspaces.ErrNotFound
		}
		r.WorkspaceID = resources.EntityKey(workspaceID)
	}
	admitted, err := h.Admission.Admit(req.Context, r)
	if err != nil {
		return middleware.Response{}, err
	}
	c := caller{scoped: admitted.Scoped, Caller: admitted.Caller}
	if !a.workspace {
		return next(req)
	}
	for _, p := range a.permissions {
		if err := memberships.Require(c.Role(), p); err != nil {
			return middleware.Response{}, err
		}
	}
	req.SetContext(context.WithValue(req.Context, workspaceKey{}, c))
	return next(req)
}

// admitToOrganization admits the signed-in User to an operation of an Organization: a role in the
// one its organizationId names, which allows what the operation needs, put in the context for the
// handler (organizationCaller). A Workspace's Two-factor requirement is no rule of it.
func (h *Handlers) admitToOrganization(req middleware.Request, next middleware.Next, session *auth.SiteAuth, needs organizationrole.Role) (middleware.Response, error) {
	id, _ := req.Params.Path("organizationId")
	organizationID, _ := id.(siteapi.EntityID)
	var userID int64
	if session != nil {
		userID = session.User.ID
	}
	caller, err := h.Organizations.Admit(req.Context, userID, resources.EntityKey(organizationID))
	if err != nil {
		return middleware.Response{}, err
	}
	if err := caller.Require(needs); err != nil {
		return middleware.Response{}, err
	}
	caller.Actor = h.actor(req.Context)
	req.SetContext(context.WithValue(req.Context, organizationKey{}, caller))
	return next(req)
}

// organizationKey is the context key of the Organization's caller Access resolved.
type organizationKey struct{}

// organizationCaller is who acts in the Organization the operation addresses, put in the context by
// Access. Only an operation of an Organization has one.
func organizationCaller(ctx context.Context) organizations.Caller {
	c, _ := ctx.Value(organizationKey{}).(organizations.Caller)
	return c
}

// admissionOf is the admission request of the session's User, before it names a Workspace.
func (h *Handlers) admissionOf(ctx context.Context, session *auth.SiteAuth) admission.Request {
	return admission.Request{User: session.User, Actor: h.actor(ctx), StrongSession: session.Method.Strong(), At: h.Clock()}
}

// workspaceKey is the context key of the caller Access resolved.
type workspaceKey struct{}

// caller is the Workspace an operation addresses, as Access resolved it.
type caller struct {
	memberships.Caller

	scoped *scoped.Scoped
}

// workspaceScope is the scoped client of the Workspace the operation addresses, put in the
// context by Access. Only an operation of a Workspace has one.
func workspaceScope(ctx context.Context) *scoped.Scoped {
	c, _ := ctx.Value(workspaceKey{}).(caller)
	return c.scoped
}

// callerMembership is the caller's Membership of the Workspace the operation addresses (its User
// and Workspace loaded), put in the context by Access.
func callerMembership(ctx context.Context) *ent.Membership {
	c, _ := ctx.Value(workspaceKey{}).(caller)
	return c.Membership
}

// callerOf is who acts in the Workspace the operation addresses, as the Admission decided it, put
// in the context by Access.
func callerOf(ctx context.Context) memberships.Caller {
	c, _ := ctx.Value(workspaceKey{}).(caller)
	return c.Caller
}

// callerWorkspace is the Workspace the operation addresses, loaded with the caller's Membership
// by Access: a handler that only needs its row reads it here, not again.
func callerWorkspace(ctx context.Context) (*ent.Workspace, error) {
	return callerMembership(ctx).Edges.WorkspaceOrErr()
}
