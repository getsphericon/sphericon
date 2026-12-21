// Package collecterror renders failures for the Collect API.
package collecterror

import (
	"context"
	"net/http"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	"github.com/getsphericon/sphericon/internal/api/collect/collecterror/mapping"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	dbpkg "github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
)

// RetryAfter is the delay (seconds) of a Collect database outage.
const RetryAfter = "5"

var mapper mapping.Converter = &mapping.ConverterImpl{}

// NewError renders a Collect handler failure. A database outage or lost connection returns a
// 503 with Retry-After so the client can retry an idempotent event.
func NewError(ctx context.Context, err error) *collectapi.ProblemDetailsStatusCodeWithHeaders {
	f := response.Body(http.StatusServiceUnavailable, "database unavailable, retry later")
	if dbpkg.IsUnavailable(err) || dbpkg.IsConnectionLost(err) {
		response.SetRetryHeader(ctx, RetryAfter)
	} else {
		f = response.Of(ctx, err)
	}
	return &collectapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: f.Status, Response: render(f)}
}

// ErrorHandler renders errors raised by the generated Collect server.
func ErrorHandler(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	Write(ctx, w, response.Of(ctx, err))
}

// Write renders a classified failure in the Collect contract.
func Write(ctx context.Context, w http.ResponseWriter, f response.Failure) {
	p := render(f)
	response.SetRetryAfter(w, f.RetryAfter)
	response.Write(ctx, w, f.Status, &p)
}

func render(f response.Failure) collectapi.ProblemDetails {
	p := collectapi.ProblemDetails{
		Code:   mapper.Code(f.Code),
		Status: collectapi.NewOptInt32(narrow.Int32(f.Status)),
		Title:  collectapi.NewOptString(http.StatusText(f.Status)),
	}
	if f.Detail != nil {
		p.Detail = collectapi.NewOptString(*f.Detail)
	}
	if f.RetryAfter != nil {
		p.RetryAfter = collectapi.NewOptInt32(*f.RetryAfter)
	}
	if f.NextRequestAt != nil {
		p.NextRequestAt = collectapi.NewOptTimestamp(collectapi.Timestamp(*f.NextRequestAt))
	}
	if f.Via != "" {
		p.Via = collectapi.NewOptString(f.Via)
	}
	if d := f.Debug; d != nil {
		debug := collectapi.ProblemDebug{Error: d.Error, Method: d.Method, Path: d.Path}
		if d.Stack != "" {
			debug.Stack = collectapi.NewOptString(d.Stack)
		}
		if d.RequestID != "" {
			debug.RequestID = collectapi.NewOptString(d.RequestID)
		}
		p.Debug = collectapi.NewOptProblemDebug(debug)
	}
	for _, field := range f.Fields {
		p.Errors = append(p.Errors, collectapi.FieldProblem{Pointer: field.Path.Pointer(), Code: mapper.Code(field.Code), Detail: field.Detail})
	}
	for _, u := range f.UsedBy {
		by := collectapi.UsedBy{Kind: mapper.UsedByKind(u.Kind), ID: convert.ID[collectapi.EntityID](u.ID), Name: u.Name}
		if u.Count > 0 {
			by.Count = collectapi.NewOptInt32(narrow.Int32(u.Count))
		}
		p.UsedBy = append(p.UsedBy, by)
	}
	if f.Workspaces != nil {
		p.Workspaces = mapper.SoleOwnedWorkspaces(f.Workspaces)
	}
	return p
}
