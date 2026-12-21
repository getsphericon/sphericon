package problem

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// details is the RFC 9457 body owned by handwritten endpoints and HTTP middleware.
type details struct {
	Code          validation.Code  `json:"code"`
	Title         string           `json:"title"`
	Status        int              `json:"status"`
	Detail        *string          `json:"detail,omitempty"`
	Errors        []refusedField   `json:"errors,omitempty"`
	RetryAfter    *int32           `json:"retryAfter,omitempty"`
	NextRequestAt *time.Time       `json:"nextRequestAt,omitempty"`
	Via           string           `json:"via,omitempty"`
	Debug         *diagnostics     `json:"debug,omitempty"`
	UsedBy        []blockingUse    `json:"usedBy,omitempty"`
	Workspaces    []ownedWorkspace `json:"workspaces,omitempty"`
}

type refusedField struct {
	Pointer string          `json:"pointer"`
	Code    validation.Code `json:"code"`
	Detail  string          `json:"detail"`
}

type blockingUse struct {
	Kind  liveuse.Kind `json:"kind"`
	ID    string       `json:"id"`
	Name  string       `json:"name"`
	Count *int32       `json:"count,omitempty"`
}

type ownedWorkspace struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type diagnostics struct {
	Error     string `json:"error"`
	Stack     string `json:"stack,omitempty"`
	RequestID string `json:"requestId,omitempty"`
	Method    string `json:"method"`
	Path      string `json:"path"`
}

func (p *details) MarshalJSON() ([]byte, error) {
	type body details
	return json.Marshal((*body)(p))
}

func problemDetails(f response.Failure) details {
	p := details{
		Status: f.Status, Code: f.Code, Title: http.StatusText(f.Status), Detail: f.Detail,
		RetryAfter: f.RetryAfter, NextRequestAt: f.NextRequestAt, Via: f.Via,
	}
	if d := f.Debug; d != nil {
		p.Debug = &diagnostics{Error: d.Error, Stack: d.Stack, RequestID: d.RequestID, Method: d.Method, Path: d.Path}
	}
	for _, field := range f.Fields {
		p.Errors = append(p.Errors, refusedField{Pointer: field.Path.Pointer(), Code: field.Code, Detail: field.Detail})
	}
	for _, by := range f.UsedBy {
		u := blockingUse{Kind: by.Kind, ID: convert.ID[string](by.ID), Name: by.Name}
		if by.Count > 0 {
			u.Count = new(narrow.Int32(by.Count))
		}
		p.UsedBy = append(p.UsedBy, u)
	}
	for _, ws := range f.Workspaces {
		p.Workspaces = append(p.Workspaces, ownedWorkspace{ID: convert.ID[string](ws.ID), Name: ws.Name})
	}
	return p
}
