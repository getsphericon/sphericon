// Package formerror renders failures for the Forms API.
package formerror

import (
	"context"
	"net/http"

	formsapi "github.com/getsphericon/sphericon/gen/forms"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/server/formresources/formerror/mapping"
)

var mapper mapping.Converter = &mapping.ConverterImpl{}

// NewError renders a Forms handler failure.
func NewError(ctx context.Context, err error) *formsapi.ProblemDetailsStatusCodeWithHeaders {
	f := response.Of(ctx, err)
	return &formsapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: f.Status, Response: render(f)}
}

// ErrorHandler renders errors raised by the generated Forms server.
func ErrorHandler(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	Write(ctx, w, response.Of(ctx, err))
}

// Write renders a classified failure in the Forms contract.
func Write(ctx context.Context, w http.ResponseWriter, f response.Failure) {
	p := render(f)
	response.SetRetryAfter(w, f.RetryAfter)
	response.Write(ctx, w, f.Status, &p)
}

func render(f response.Failure) formsapi.ProblemDetails {
	p := formsapi.ProblemDetails{
		Code:   mapper.Code(f.Code),
		Status: formsapi.NewOptInt32(narrow.Int32(f.Status)),
		Title:  formsapi.NewOptString(http.StatusText(f.Status)),
	}
	if f.Detail != nil {
		p.Detail = formsapi.NewOptString(*f.Detail)
	}
	if f.RetryAfter != nil {
		p.RetryAfter = formsapi.NewOptInt32(*f.RetryAfter)
	}
	if f.NextRequestAt != nil {
		p.NextRequestAt = formsapi.NewOptTimestamp(formsapi.Timestamp(*f.NextRequestAt))
	}
	if f.Via != "" {
		p.Via = formsapi.NewOptString(f.Via)
	}
	if d := f.Debug; d != nil {
		debug := formsapi.ProblemDebug{Error: d.Error, Method: d.Method, Path: d.Path}
		if d.Stack != "" {
			debug.Stack = formsapi.NewOptString(d.Stack)
		}
		if d.RequestID != "" {
			debug.RequestID = formsapi.NewOptString(d.RequestID)
		}
		p.Debug = formsapi.NewOptProblemDebug(debug)
	}
	for _, field := range f.Fields {
		p.Errors = append(p.Errors, formsapi.FieldProblem{Pointer: field.Path.Pointer(), Code: mapper.Code(field.Code), Detail: field.Detail})
	}
	for _, u := range f.UsedBy {
		by := formsapi.UsedBy{Kind: mapper.UsedByKind(u.Kind), ID: convert.ID[formsapi.EntityID](u.ID), Name: u.Name}
		if u.Count > 0 {
			by.Count = formsapi.NewOptInt32(narrow.Int32(u.Count))
		}
		p.UsedBy = append(p.UsedBy, by)
	}
	if f.Workspaces != nil {
		p.Workspaces = mapper.SoleOwnedWorkspaces(f.Workspaces)
	}
	return p
}
