// Package staffeeerror renders failures for the Enterprise Staff API.
package staffeeerror

import (
	"context"
	"net/http"

	"github.com/getsphericon/sphericon/ee/api/staff/staffeeerror/mapping"
	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
)

var mapper mapping.Converter = &mapping.ConverterImpl{}

// NewError renders a Enterprise Staff handler failure.
func NewError(ctx context.Context, err error) *staffeeapi.ProblemDetailsStatusCodeWithHeaders {
	f := response.Of(ctx, err)
	return &staffeeapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: f.Status, Response: render(f)}
}

// ErrorHandler renders errors raised by the generated Enterprise Staff server.
func ErrorHandler(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	Write(ctx, w, response.Of(ctx, err))
}

// Write renders a classified failure in the Enterprise Staff contract.
func Write(ctx context.Context, w http.ResponseWriter, f response.Failure) {
	p := render(f)
	response.SetRetryAfter(w, f.RetryAfter)
	response.Write(ctx, w, f.Status, &p)
}

func render(f response.Failure) staffeeapi.ProblemDetails {
	p := staffeeapi.ProblemDetails{
		Code:   mapper.Code(f.Code),
		Status: staffeeapi.NewOptInt32(narrow.Int32(f.Status)),
		Title:  staffeeapi.NewOptString(http.StatusText(f.Status)),
	}
	if f.Detail != nil {
		p.Detail = staffeeapi.NewOptString(*f.Detail)
	}
	if f.RetryAfter != nil {
		p.RetryAfter = staffeeapi.NewOptInt32(*f.RetryAfter)
	}
	if f.NextRequestAt != nil {
		p.NextRequestAt = staffeeapi.NewOptTimestamp(staffeeapi.Timestamp(*f.NextRequestAt))
	}
	if f.Via != "" {
		p.Via = staffeeapi.NewOptString(f.Via)
	}
	if d := f.Debug; d != nil {
		debug := staffeeapi.ProblemDebug{Error: d.Error, Method: d.Method, Path: d.Path}
		if d.Stack != "" {
			debug.Stack = staffeeapi.NewOptString(d.Stack)
		}
		if d.RequestID != "" {
			debug.RequestID = staffeeapi.NewOptString(d.RequestID)
		}
		p.Debug = staffeeapi.NewOptProblemDebug(debug)
	}
	for _, field := range f.Fields {
		p.Errors = append(p.Errors, staffeeapi.FieldProblem{Pointer: field.Path.Pointer(), Code: mapper.Code(field.Code), Detail: field.Detail})
	}
	for _, u := range f.UsedBy {
		by := staffeeapi.UsedBy{Kind: mapper.UsedByKind(u.Kind), ID: convert.ID[staffeeapi.EntityID](u.ID), Name: u.Name}
		if u.Count > 0 {
			by.Count = staffeeapi.NewOptInt32(narrow.Int32(u.Count))
		}
		p.UsedBy = append(p.UsedBy, by)
	}
	if f.Workspaces != nil {
		p.Workspaces = mapper.SoleOwnedWorkspaces(f.Workspaces)
	}
	return p
}
