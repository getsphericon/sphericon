// Package serviceerror renders failures for the Service API.
package serviceerror

import (
	"context"
	"net/http"

	"github.com/getsphericon/sphericon/ee/api/service/serviceerror/mapping"
	serviceapi "github.com/getsphericon/sphericon/gen/service"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
)

var mapper mapping.Converter = &mapping.ConverterImpl{}

// NewError renders a Service handler failure.
func NewError(ctx context.Context, err error) *serviceapi.ProblemDetailsStatusCodeWithHeaders {
	f := response.Of(ctx, err)
	return &serviceapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: f.Status, Response: render(f)}
}

// ErrorHandler renders errors raised by the generated Service server.
func ErrorHandler(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	Write(ctx, w, response.Of(ctx, err))
}

// Write renders a classified failure in the Service contract.
func Write(ctx context.Context, w http.ResponseWriter, f response.Failure) {
	p := render(f)
	response.SetRetryAfter(w, f.RetryAfter)
	response.Write(ctx, w, f.Status, &p)
}

func render(f response.Failure) serviceapi.ProblemDetails {
	p := serviceapi.ProblemDetails{
		Code:   mapper.Code(f.Code),
		Status: serviceapi.NewOptInt32(narrow.Int32(f.Status)),
		Title:  serviceapi.NewOptString(http.StatusText(f.Status)),
	}
	if f.Detail != nil {
		p.Detail = serviceapi.NewOptString(*f.Detail)
	}
	if f.RetryAfter != nil {
		p.RetryAfter = serviceapi.NewOptInt32(*f.RetryAfter)
	}
	if f.NextRequestAt != nil {
		p.NextRequestAt = serviceapi.NewOptTimestamp(serviceapi.Timestamp(*f.NextRequestAt))
	}
	if f.Via != "" {
		p.Via = serviceapi.NewOptString(f.Via)
	}
	if d := f.Debug; d != nil {
		debug := serviceapi.ProblemDebug{Error: d.Error, Method: d.Method, Path: d.Path}
		if d.Stack != "" {
			debug.Stack = serviceapi.NewOptString(d.Stack)
		}
		if d.RequestID != "" {
			debug.RequestID = serviceapi.NewOptString(d.RequestID)
		}
		p.Debug = serviceapi.NewOptProblemDebug(debug)
	}
	for _, field := range f.Fields {
		p.Errors = append(p.Errors, serviceapi.FieldProblem{Pointer: field.Path.Pointer(), Code: mapper.Code(field.Code), Detail: field.Detail})
	}
	for _, u := range f.UsedBy {
		by := serviceapi.UsedBy{Kind: mapper.UsedByKind(u.Kind), ID: convert.ID[serviceapi.EntityID](u.ID), Name: u.Name}
		if u.Count > 0 {
			by.Count = serviceapi.NewOptInt32(narrow.Int32(u.Count))
		}
		p.UsedBy = append(p.UsedBy, by)
	}
	if f.Workspaces != nil {
		p.Workspaces = mapper.SoleOwnedWorkspaces(f.Workspaces)
	}
	return p
}
