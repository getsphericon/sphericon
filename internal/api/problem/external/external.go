// Package external renders the external API's Problem Details.
package external

import (
	"context"
	"net/http"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/problem/external/mapping"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/apiversion"
)

var mapper mapping.Converter = &mapping.ConverterImpl{}

// NewError is the ogen error response for /api.
func NewError(ctx context.Context, err error) *externalapi.ProblemDetailsStatusCodeWithHeaders {
	f := response.Of(ctx, err)
	return &externalapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: f.Status, Response: render(f)}
}

// Item renders a failed batch item and locates its field errors within the request.
func Item(ctx context.Context, err error, at string) externalapi.ProblemDetails {
	p := render(response.Of(ctx, err))
	for i := range p.Errors {
		p.Errors[i].Pointer = at + p.Errors[i].Pointer
	}
	return p
}

// ReviewRefusal is the refusal as a Broadcast review lists it (ADR 0272).
func ReviewRefusal(err error) externalapi.ReviewRefusal {
	f, _ := response.Refusal(err)
	out := externalapi.ReviewRefusal{Code: mapper.Code(f.Code), Message: *f.Detail}
	if len(f.Fields) > 0 {
		out.Field = externalapi.NewOptString(f.Fields[0].Path.Pointer())
	}
	return out
}

// ErrorHandler renders errors from middleware or from ogen outside its NewError path.
func ErrorHandler(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	Write(ctx, w, response.Of(ctx, err))
}

// Write renders a classified failure directly to the response writer.
func Write(ctx context.Context, w http.ResponseWriter, f response.Failure) {
	p := render(f)
	response.SetRetryAfter(w, f.RetryAfter)
	response.Write(ctx, w, f.Status, &p)
}

func render(f response.Failure) externalapi.ProblemDetails {
	p := externalapi.ProblemDetails{
		Code:   mapper.Code(f.Code),
		Status: externalapi.NewOptInt32(narrow.Int32(f.Status)),
		Title:  externalapi.NewOptString(http.StatusText(f.Status)),
	}
	if f.Code == validation.CodeUnknownAPIVersion {
		p.ServedVersions = make([]externalapi.APIVersion, len(apiversion.Versions))
		for i, version := range apiversion.Versions {
			p.ServedVersions[i] = externalapi.APIVersion(version)
		}
	}
	if f.Detail != nil {
		p.Detail = externalapi.NewOptString(*f.Detail)
	}
	if f.RetryAfter != nil {
		p.RetryAfter = externalapi.NewOptInt32(*f.RetryAfter)
	}
	if f.NextRequestAt != nil {
		p.NextRequestAt = externalapi.NewOptTimestamp(externalapi.Timestamp(*f.NextRequestAt))
	}
	if f.Via != "" {
		p.Via = externalapi.NewOptString(f.Via)
	}
	if r := f.KeyRotation; r != nil {
		p.KeyRotation = externalapi.NewOptKeyRotationRefusal(externalapi.KeyRotationRefusal{
			StartedAt: externalapi.Timestamp(r.StartedAt), PreviousKeyExpiresAt: externalapi.Timestamp(r.PreviousKeyExpiresAt),
		})
	}
	if d := f.Debug; d != nil {
		debug := externalapi.ProblemDebug{Error: d.Error, Method: d.Method, Path: d.Path}
		if d.Stack != "" {
			debug.Stack = externalapi.NewOptString(d.Stack)
		}
		if d.RequestID != "" {
			debug.RequestID = externalapi.NewOptString(d.RequestID)
		}
		p.Debug = externalapi.NewOptProblemDebug(debug)
	}
	for _, field := range f.Fields {
		p.Errors = append(p.Errors, externalapi.FieldProblem{Pointer: field.Path.Pointer(), Code: mapper.Code(field.Code), Detail: field.Detail})
	}
	for _, u := range f.UsedBy {
		by := externalapi.UsedBy{Kind: mapper.UsedByKind(u.Kind), ID: convert.ID[externalapi.EntityID](u.ID), Name: u.Name}
		if u.Count > 0 {
			by.Count = externalapi.NewOptInt32(narrow.Int32(u.Count))
		}
		p.UsedBy = append(p.UsedBy, by)
	}
	if f.Workspaces != nil {
		p.Workspaces = mapper.SoleOwnedWorkspaces(f.Workspaces)
	}
	return p
}
