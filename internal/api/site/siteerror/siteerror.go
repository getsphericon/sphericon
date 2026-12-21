// Package siteerror renders classified refusals for the web console.
package siteerror

import (
	"context"
	"net/http"
	"strings"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
)

// New handles a refusal returned by a Site handler.
func New(ctx context.Context, err error) *siteapi.SiteErrorStatusCodeWithHeaders {
	failure := response.Of(ctx, err)
	return &siteapi.SiteErrorStatusCodeWithHeaders{StatusCode: failure.Status, Response: *body(failure)}
}

// ErrorHandler handles errors detected by the generated Site server.
func ErrorHandler(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	Write(ctx, w, response.Of(ctx, err))
}

// Write sends a classified failure from middleware or the Site server.
func Write(ctx context.Context, w http.ResponseWriter, failure response.Failure) {
	response.SetRetryAfter(w, failure.RetryAfter)
	response.WriteJSON(ctx, w, failure.Status, "application/json", body(failure))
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
	var code siteapi.SiteErrorCode
	if code.UnmarshalText([]byte(f.Code)) == nil {
		p.Code = siteapi.NewOptSiteErrorCode(code)
	}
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
			ID:   convert.ID[siteapi.EntityId](user.ID),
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
			ID: convert.ID[siteapi.EntityId](ws.ID), Name: ws.Name,
		})
	}
	return p
}
