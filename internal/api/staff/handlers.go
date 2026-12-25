// Package staff is the core /ui-staff surface (ADR 0026, ADR 0063): the Staff member's sign-in, the
// signed-in Staff member and the Instance's own settings (its Sign-up items and its Telemetry
// report), served on every Instance in both Modes and without a License key.
// The Enterprise sections of the console are a contract of their own (ee/gen/staffee, ee/api/staff),
// served under the same prefix: Server falls through to them for every path this surface does
// not route.
package staff

import (
	"context"
	"fmt"
	"net/http"

	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/staff/resources"
	"github.com/getsphericon/sphericon/internal/api/staff/stafferror"
	"github.com/getsphericon/sphericon/internal/domain/identity/login"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupitems"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/infra/jobqueue"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

var (
	mapper = &resources.ConverterImpl{}
	inputs = &resources.InputsImpl{}
)

// Surface is the core /ui-staff API: the handlers and the security handler over the Staff member
// module, for the composition root to mount.
type Surface struct {
	handlers *Handlers
	security *SecurityHandler
}

// NewSurface builds the surface over the Staff member module, the Sign-up items and the Instance
// state with its Telemetry report, or nil while the Staff sign-in is off (no Staff member secret),
// in which case nothing under /ui-staff is served.
func NewSurface(m *staffmembers.Module, items *signupitems.Module, inst *instancestates.Settings, telemetry *instancestates.Telemetry, activity *instancestates.Activity, queue *jobqueue.Queue) *Surface {
	if m.Sessions() == nil {
		return nil
	}
	return &Surface{
		handlers: &Handlers{module: m, sessions: m.Sessions(), items: items, instance: inst, telemetry: telemetry, activity: activity, jobs: queue},
		security: &SecurityHandler{sessions: m.Sessions()},
	}
}

// Server builds the ogen server under the /ui-staff prefix. opts carry what the composition root
// owns, including the not-found handler that serves the Enterprise sections.
func (s *Surface) Server(opts ...staffapi.ServerOption) (http.Handler, error) {
	return staffapi.NewServer(s.handlers, s.security,
		append([]staffapi.ServerOption{staffapi.WithPathPrefix(paths.Staff), staffapi.WithErrorHandler(stafferror.ErrorHandler)}, opts...)...)
}

// Handlers implements staffapi.Handler.
type Handlers struct {
	module    *staffmembers.Module
	sessions  *staffmembers.Sessions
	items     *signupitems.Module
	instance  *instancestates.Settings
	telemetry *instancestates.Telemetry
	activity  *instancestates.Activity
	jobs      *jobqueue.Queue
}

var _ staffapi.Handler = (*Handlers)(nil)

// NewError answers a handler failure with this surface’s Problem Details.
func (*Handlers) NewError(ctx context.Context, err error) *staffapi.ProblemDetailsStatusCodeWithHeaders {
	return stafferror.NewError(ctx, err)
}

// StaffSessionCreate is the password step, run by the login module: it answers a challenge
// (or, at first login, an enrolment) and never a session. An unknown email and a wrong
// password answer the same 401.
func (h *Handlers) StaffSessionCreate(ctx context.Context, req *staffapi.StaffLoginInput) (*staffapi.StaffLoginResult, error) {
	res, err := h.module.CheckPassword(ctx, req.Email, req.Password)
	if err != nil {
		return nil, err
	}
	switch res.Outcome {
	case login.SecondFactor:
		return new(mapper.StaffLoginToResult(res)), nil
	case login.Authenticated, login.Gated:
		// The Staff login always has a second step and sets no Gate.
	}
	return nil, fmt.Errorf("staff: unhandled login outcome %d", res.Outcome)
}

// StaffSessionSecondFactorCreate is the second step: a valid challenge and a current TOTP
// code start the session. A bad challenge and a wrong code answer the same 401.
func (h *Handlers) StaffSessionSecondFactorCreate(ctx context.Context, req *staffapi.StaffSecondFactorInput) (*staffapi.StaffResourceHeaders, error) {
	res, err := h.module.Complete(ctx, req.Challenge, req.Code)
	if err != nil {
		return nil, err
	}
	// No audit entry: the Staff member belongs to no Workspace.
	cookie, err := h.sessions.Issue(res.Principal)
	if err != nil {
		return nil, err
	}
	return &staffapi.StaffResourceHeaders{SetCookie: cookie.String(), Response: mapper.StaffMemberToResource(res.Principal)}, nil
}

// StaffSessionTotpConfirmationCreate updates the confirmation of the calling session.
func (h *Handlers) StaffSessionTotpConfirmationCreate(ctx context.Context, req *staffapi.StaffReconfirmTOTPInput) (*staffapi.StaffSessionTotpConfirmationCreateNoContent, error) {
	cookie, err := h.module.ReconfirmTOTP(ctx, auth.StaffSession(ctx), req.Code)
	if err != nil {
		return nil, err
	}
	return &staffapi.StaffSessionTotpConfirmationCreateNoContent{SetCookie: cookie.String()}, nil
}

// StaffSessionDelete ends the Staff member's sessions server-side (the session epoch is
// bumped, so a token copied elsewhere stops verifying too) and clears the cookie.
func (h *Handlers) StaffSessionDelete(ctx context.Context) (*staffapi.StaffSessionDeleteNoContent, error) {
	if err := h.module.EndSessions(ctx, auth.StaffMember(ctx).ID); err != nil {
		return nil, err
	}
	return &staffapi.StaffSessionDeleteNoContent{SetCookie: h.sessions.Cleared().String()}, nil
}

// StaffMeGet is the current Staff member.
func (h *Handlers) StaffMeGet(ctx context.Context) (*staffapi.StaffMeResource, error) {
	res := mapper.StaffMemberToMeResource(auth.StaffSession(ctx))
	return &res, nil
}

func (h *Handlers) StaffMeChangePassword(ctx context.Context, req *staffapi.StaffChangePasswordInput) (*staffapi.StaffMeChangePasswordNoContent, error) {
	if err := h.module.ChangePassword(ctx, auth.StaffMember(ctx), inputs.ChangePassword(req)); err != nil {
		return nil, err
	}
	return &staffapi.StaffMeChangePasswordNoContent{SetCookie: h.sessions.Cleared().String()}, nil
}

func (h *Handlers) StaffMeStartAuthenticatorReplacement(ctx context.Context) (*staffapi.StaffAuthenticatorReplacementHeaders, error) {
	key, challenge, err := h.module.StartAuthenticatorReplacement(auth.StaffMember(ctx))
	if err != nil {
		return nil, err
	}
	return new(mapper.AuthenticatorReplacementHeaders(resources.AuthenticatorReplacement{Key: key, Challenge: challenge})), nil
}

func (h *Handlers) StaffMeReplaceAuthenticator(ctx context.Context, req *staffapi.StaffReplaceAuthenticatorInput) (*staffapi.StaffMeReplaceAuthenticatorNoContent, error) {
	if err := h.module.ReplaceAuthenticator(ctx, auth.StaffMember(ctx), inputs.ReplaceAuthenticator(req)); err != nil {
		return nil, err
	}
	return &staffapi.StaffMeReplaceAuthenticatorNoContent{SetCookie: h.sessions.Cleared().String()}, nil
}

// SecurityHandler implements staffapi.SecurityHandler: the Staff member cookie.
type SecurityHandler struct{ sessions *staffmembers.Sessions }

var _ staffapi.SecurityHandler = (*SecurityHandler)(nil)

// HandleAPIKeyAuth authenticates the Staff member cookie and puts the Staff member in the
// context.
func (h *SecurityHandler) HandleAPIKeyAuth(ctx context.Context, operation staffapi.OperationName, t staffapi.APIKeyAuth) (context.Context, error) {
	ctx, err := auth.AuthenticateStaff(ctx, h.sessions, t.APIKey)
	if err != nil {
		return ctx, err
	}
	return ctx, staffmembers.RequireOperation(auth.StaffMember(ctx), permissions, operation)
}
