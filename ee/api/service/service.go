// Package service serves the internal Service API (ADR 0026).
//
// Governed by ee/LICENSE.
package service

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"slices"

	"github.com/getsphericon/sphericon/ee/api/service/serviceerror"
	"github.com/getsphericon/sphericon/ee/domain/identity/servicecredentials"
	"github.com/getsphericon/sphericon/ee/domain/insights/workspaceoversight"
	"github.com/getsphericon/sphericon/ent"
	serviceapi "github.com/getsphericon/sphericon/gen/service"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// ServiceSurface is the service endpoints of the Staff surface (ADR 0026): what a
// service calls with a Service credential. It is a surface of its own, so the public
// Staff member server has no route for any of it; the composition root mounts it only on
// the internal listener (ADR 0018).
type ServiceSurface struct {
	handlers *ServiceHandlers
	security *ServiceSecurityHandler
}

// NewServiceSurface builds the surface over the module that serves and audits its operations
// and the module that checks credentials.
func NewServiceSurface(m *workspaceoversight.Module, creds *servicecredentials.Module) *ServiceSurface {
	return &ServiceSurface{
		handlers: &ServiceHandlers{module: m},
		security: NewServiceSecurity(creds, ServiceOperationScopes),
	}
}

// Server builds the ogen server under the /service prefix.
func (s *ServiceSurface) Server(opts ...serviceapi.ServerOption) (http.Handler, error) {
	return serviceapi.NewServer(s.handlers, s.security,
		append([]serviceapi.ServerOption{serviceapi.WithPathPrefix(paths.Service), serviceapi.WithErrorHandler(serviceerror.ErrorHandler)}, opts...)...)
}

// WriteFailure renders the internal listener's refusals in the Service contract.
func (s *ServiceSurface) WriteFailure(ctx context.Context, w http.ResponseWriter, failure response.Failure) {
	serviceerror.Write(ctx, w, failure)
}

// ServiceOperations lists every operation the service endpoints serve, from the
// generated handler contract. The contract's NewError, which answers the default Problem
// response of every operation (ADR 0103), is a method of that handler but no operation.
func ServiceOperations() []serviceapi.OperationName {
	t := reflect.TypeFor[serviceapi.Handler]()
	names := make([]serviceapi.OperationName, 0, t.NumMethod())
	for method := range t.Methods() {
		names = append(names, method.Name)
	}
	return slices.DeleteFunc(names, func(name string) bool { return name == "NewError" })
}

type serviceContextKey struct{}

// CurrentService is the Service credential an authenticated request belongs to.
func CurrentService(ctx context.Context) *ent.ServiceCredential {
	c, _ := ctx.Value(serviceContextKey{}).(*ent.ServiceCredential)
	return c
}

// ServiceSecurityHandler implements serviceapi.SecurityHandler: the bearer credential,
// its scopes and its rate limit.
type ServiceSecurityHandler struct {
	module   *servicecredentials.Module
	requires map[serviceapi.OperationName][]serviceapi.ServiceScope
}

var _ serviceapi.SecurityHandler = (*ServiceSecurityHandler)(nil)

// NewServiceSecurity builds the handler over a map of the scopes each operation needs.
func NewServiceSecurity(m *servicecredentials.Module, requires map[serviceapi.OperationName][]serviceapi.ServiceScope) *ServiceSecurityHandler {
	return &ServiceSecurityHandler{module: m, requires: requires}
}

// HandleBearerAuth authenticates the Service credential, refuses one whose scopes do
// not cover the operation (ErrScopeNotCovered), and applies the rate limits (ADR 0025): a
// client address that spent its failed-authentication budget is refused before the
// value is looked at, a failure counts against it, and a success charges the
// credential's own budget.
func (h *ServiceSecurityHandler) HandleBearerAuth(ctx context.Context, op serviceapi.OperationName, t serviceapi.BearerAuth) (context.Context, error) {
	limits := ratelimit.FromContext(ctx)
	if err := limits.AuthBlocked(ctx); err != nil {
		return ctx, err
	}
	cred, err := h.module.AuthenticateService(ctx, t.Token)
	if errors.Is(err, servicecredentials.ErrUnauthorized) {
		if limited := limits.AuthFailed(ctx); limited != nil {
			return ctx, limited
		}
		return ctx, err
	}
	if err != nil {
		return ctx, err
	}
	required, known := h.requires[op]
	if !known || !covers(cred.Scopes, required) {
		return ctx, ErrScopeNotCovered
	}
	if err := limits.ChargeService(cred.ID); err != nil {
		return ctx, err
	}
	return context.WithValue(ctx, serviceContextKey{}, cred), nil
}

// ErrScopeNotCovered refuses a valid Service credential whose scopes do not cover the operation (403).
var ErrScopeNotCovered = validation.Denied("staff: the credential's scopes do not allow this", i18n.ErrorsServiceCredentialForbidden)

func covers(have []string, need []serviceapi.ServiceScope) bool {
	return !slices.ContainsFunc(need, func(s serviceapi.ServiceScope) bool { return !slices.Contains(have, string(s)) })
}

// ServiceHandlers implements serviceapi.Handler.
type ServiceHandlers struct {
	module *workspaceoversight.Module
}

var _ serviceapi.Handler = (*ServiceHandlers)(nil)

// NewError answers a handler failure with this surface’s Problem Details.
func (*ServiceHandlers) NewError(ctx context.Context, err error) *serviceapi.ProblemDetailsStatusCodeWithHeaders {
	return serviceerror.NewError(ctx, err)
}

// ServiceIdentityGet is the calling credential's own name, scopes and expiry: the
// first endpoint on the internal listener, which proves the path end to end.
func (*ServiceHandlers) ServiceIdentityGet(ctx context.Context) (*serviceapi.ServiceIdentityResource, error) {
	res := serviceMapper.IdentityToResource(CurrentService(ctx))
	return &res, nil
}
