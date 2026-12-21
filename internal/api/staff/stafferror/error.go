// Package stafferror renders failures for the Staff API.
package stafferror

import (
	"context"
	"net/http"

	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/api/staff/stafferror/mapping"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
)

var mapper mapping.Converter = &mapping.ConverterImpl{}

// NewError renders a Staff handler failure.
func NewError(ctx context.Context, err error) *staffapi.ProblemDetailsStatusCodeWithHeaders {
	f := response.Of(ctx, err)
	return &staffapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: f.Status, Response: render(f)}
}

// ErrorHandler renders errors raised by the generated Staff server.
func ErrorHandler(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	Write(ctx, w, response.Of(ctx, err))
}

// Write renders a classified failure in the Staff contract.
func Write(ctx context.Context, w http.ResponseWriter, f response.Failure) {
	p := render(f)
	response.SetRetryAfter(w, f.RetryAfter)
	response.Write(ctx, w, f.Status, &p)
}

func render(f response.Failure) staffapi.ProblemDetails {
	p := staffapi.ProblemDetails{
		Code:   mapper.Code(f.Code),
		Status: staffapi.NewOptInt32(narrow.Int32(f.Status)),
		Title:  staffapi.NewOptString(http.StatusText(f.Status)),
	}
	if f.Detail != nil {
		p.Detail = staffapi.NewOptString(*f.Detail)
	}
	if f.RetryAfter != nil {
		p.RetryAfter = staffapi.NewOptInt32(*f.RetryAfter)
	}
	if f.NextRequestAt != nil {
		p.NextRequestAt = staffapi.NewOptTimestamp(staffapi.Timestamp(*f.NextRequestAt))
	}
	if f.Via != "" {
		p.Via = staffapi.NewOptString(f.Via)
	}
	if d := f.Debug; d != nil {
		debug := staffapi.ProblemDebug{Error: d.Error, Method: d.Method, Path: d.Path}
		if d.Stack != "" {
			debug.Stack = staffapi.NewOptString(d.Stack)
		}
		if d.RequestID != "" {
			debug.RequestID = staffapi.NewOptString(d.RequestID)
		}
		p.Debug = staffapi.NewOptProblemDebug(debug)
	}
	for _, field := range f.Fields {
		p.Errors = append(p.Errors, staffapi.FieldProblem{Pointer: field.Path.Pointer(), Code: mapper.Code(field.Code), Detail: field.Detail})
	}
	for _, u := range f.UsedBy {
		by := staffapi.UsedBy{Kind: mapper.UsedByKind(u.Kind), ID: convert.ID[staffapi.EntityID](u.ID), Name: u.Name}
		if u.Count > 0 {
			by.Count = staffapi.NewOptInt32(narrow.Int32(u.Count))
		}
		p.UsedBy = append(p.UsedBy, by)
	}
	if f.Workspaces != nil {
		p.Workspaces = mapper.SoleOwnedWorkspaces(f.Workspaces)
	}
	return p
}
