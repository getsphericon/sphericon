// Package siteerror renders classified refusals for the web console.
package siteerror

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/ogen-go/ogen/ogenerrors"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// New handles a refusal returned by a Site handler.
func New(ctx context.Context, err error) *siteapi.SiteErrorStatusCodeWithHeaders {
	failure := classify(ctx, err)
	return &siteapi.SiteErrorStatusCodeWithHeaders{StatusCode: failure.Status, Response: *body(failure)}
}

// ErrorHandler handles errors detected by the generated Site server.
func ErrorHandler(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	Write(ctx, w, classify(ctx, err))
}

// Replace decoder diagnostics that expose Go types. Other refusals already carry
// a message the form can display.
func decodeDetail(code validation.Code, detail string) string {
	switch code {
	case validation.CodeInvalidType:
		return "invalid value type"
	case validation.CodeInvalidValue:
		return "value does not match the allowed format"
	default:
		return detail
	}
}

func classify(ctx context.Context, err error) response.Failure {
	failure := response.Of(ctx, err)
	_, decoding := errors.AsType[*ogenerrors.DecodeRequestError](err)
	if decoding {
		for i := range failure.Fields {
			field := &failure.Fields[i]
			field.Detail = decodeDetail(field.Code, field.Detail)
		}
	}
	_, security := errors.AsType[*ogenerrors.SecurityError](err)
	// Ogen wraps early errors with operation and Go type names. The classified fields carry any
	// field reason the user can act on, and response.Of already logged the original error.
	if (decoding && failure.Status == http.StatusBadRequest) ||
		(security && failure.Status == http.StatusUnauthorized) {
		failure.Detail = nil
	}
	return failure
}

// Write sends a classified failure from middleware or the Site server.
func Write(ctx context.Context, w http.ResponseWriter, failure response.Failure) {
	response.WriteJSON(ctx, w, failure, "application/json", body(failure))
}

func body(f response.Failure) *siteapi.SiteError {
	p := &siteapi.SiteError{Fields: make(siteapi.SiteErrorFields, len(f.Fields))}
	for _, field := range f.Fields {
		if name := field.Path.FormName(); name != "" {
			prior := p.Fields[name]
			if prior != "" && prior != field.Detail {
				p.Fields[name] = prior + "\n" + field.Detail
			} else {
				p.Fields[name] = field.Detail
			}
		} else {
			p.Form = siteapi.NewOptString(field.Detail)
		}
	}
	if f.Detail != nil && *f.Detail != "" {
		// A field refusal often supplies its message as the overall detail as well.
		placed := false
		for _, field := range f.Fields {
			placed = placed || field.Detail == *f.Detail
		}
		if !placed {
			p.Form = siteapi.NewOptString(*f.Detail)
		}
	}
	if len(p.Fields) == 0 && strings.TrimSpace(p.Form.Or("")) == "" {
		p.Form = siteapi.NewOptString(http.StatusText(f.Status))
	}
	p.Code = siteCode(f.Code)
	if f.Status == http.StatusTooManyRequests && f.RetryAfter != nil {
		p.RetryAfter = siteapi.NewOptInt32(*f.RetryAfter)
	}
	if f.NextRequestAt != nil {
		p.NextRequestAt = siteapi.NewOptTimestamp(siteapi.Timestamp(*f.NextRequestAt))
	}
	if len(f.UsedBy) > 0 {
		p.UsedBy = make([]siteapi.SiteErrorUsedBy, 0, len(f.UsedBy))
	}
	for _, user := range f.UsedBy {
		used := siteapi.SiteErrorUsedBy{
			Kind: siteapi.SiteErrorUsedByKind(user.Kind),
			ID:   convert.ID[siteapi.EntityID](user.ID),
			Name: user.Name,
		}
		if user.Count > 0 {
			used.Count = siteapi.NewOptInt32(narrow.Int32(user.Count))
		}
		p.UsedBy = append(p.UsedBy, used)
	}
	if len(f.Workspaces) > 0 {
		p.Workspaces = make([]siteapi.SiteErrorWorkspace, 0, len(f.Workspaces))
	}
	for _, ws := range f.Workspaces {
		p.Workspaces = append(p.Workspaces, siteapi.SiteErrorWorkspace{
			ID: convert.ID[siteapi.EntityID](ws.ID), Name: ws.Name,
		})
	}
	return p
}

// ReviewRefusal renders one reason listed in a successful Broadcast review.
func ReviewRefusal(err error) siteapi.SiteReviewRefusal {
	f, _ := response.Refusal(i18n.Instance(), err)
	out := siteapi.SiteReviewRefusal{Code: siteCode(f.Code), Message: *f.Detail}
	if len(f.Fields) > 0 {
		if name := f.Fields[0].Path.FormName(); name != "" {
			out.Field = siteapi.NewOptString(name)
		}
	}
	return out
}

func siteCode(value validation.Code) siteapi.OptSiteErrorCode {
	var code siteapi.SiteErrorCode
	if code.UnmarshalText([]byte(value)) != nil {
		return siteapi.OptSiteErrorCode{}
	}
	return siteapi.NewOptSiteErrorCode(code)
}
