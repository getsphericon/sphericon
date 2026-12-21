package mapping

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Legacy is the common Problem Details wire format still used by Staff, forms, collection, and
// service endpoints. No generated driver type participates in rendering it.
type Legacy struct {
	Code          validation.Code `json:"code"`
	Title         OptionalString  `json:"title,omitzero"`
	Status        OptionalInt32   `json:"status,omitzero"`
	Type          OptionalString  `json:"type,omitzero"`
	Instance      OptionalString  `json:"instance,omitzero"`
	Detail        OptionalString  `json:"detail,omitzero"`
	Errors        []Field         `json:"errors,omitempty"`
	RetryAfter    OptionalInt32   `json:"retryAfter,omitzero"`
	NextRequestAt OptionalTime    `json:"nextRequestAt,omitzero"`
	Via           OptionalString  `json:"via,omitzero"`
	Debug         OptionalDebug   `json:"debug,omitzero"`
	UsedBy        []UsedBy        `json:"usedBy,omitempty"`
	Workspaces    []Workspace     `json:"workspaces,omitempty"`
}

// Field records a refused input and its JSON Pointer.
type Field struct {
	Pointer string          `json:"pointer"`
	Code    validation.Code `json:"code"`
	Detail  string          `json:"detail"`
}

// UsedBy identifies a row that blocks a removal.
type UsedBy struct {
	Kind  liveuse.Kind  `json:"kind"`
	ID    string        `json:"id"`
	Name  string        `json:"name"`
	Count OptionalInt32 `json:"count,omitzero"`
}

// Workspace identifies a Workspace whose sole Owner is the departing User.
type Workspace struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Debug carries the details shown by the development instance.
type Debug struct {
	Error     string         `json:"error"`
	Stack     OptionalString `json:"stack,omitzero"`
	RequestID OptionalString `json:"requestId,omitzero"`
	Method    string         `json:"method"`
	Path      string         `json:"path"`
}

// Optional distinguishes an omitted response member from a present zero value.
type Optional[T any] struct {
	Value T
	Set   bool
}

// IsZero reports whether the response should omit this member.
func (o Optional[T]) IsZero() bool { return !o.Set }

// MarshalJSON encodes a present member in its wire format.
func (o Optional[T]) MarshalJSON() ([]byte, error) { return json.Marshal(o.Value) }

type (
	OptionalString = Optional[string]
	OptionalInt32  = Optional[int32]
	OptionalTime   = Optional[time.Time]
	OptionalDebug  = Optional[Debug]
)

func optional[T any](p *T) Optional[T] {
	if p == nil {
		return Optional[T]{}
	}
	return Optional[T]{Value: *p, Set: true}
}

// NewLegacy renders the shared legacy envelope from a classified failure.
func NewLegacy(f response.Failure) *Legacy {
	p := &Legacy{
		Code: f.Code, Status: optional(new(narrow.Int32(f.Status))),
		Title: optional(new(http.StatusText(f.Status))), Detail: optional(f.Detail),
		RetryAfter: optional(f.RetryAfter), NextRequestAt: optional(f.NextRequestAt),
	}
	if f.Via != "" {
		p.Via = optional(&f.Via)
	}
	if f.Debug != nil {
		d := Debug{Error: f.Debug.Error, Method: f.Debug.Method, Path: f.Debug.Path}
		if f.Debug.Stack != "" {
			d.Stack = optional(&f.Debug.Stack)
		}
		if f.Debug.RequestID != "" {
			d.RequestID = optional(&f.Debug.RequestID)
		}
		p.Debug = optional(&d)
	}
	if len(f.Fields) > 0 {
		p.Errors = make([]Field, 0, len(f.Fields))
	}
	for _, field := range f.Fields {
		p.Errors = append(p.Errors, Field{Pointer: field.Path.Pointer(), Code: field.Code, Detail: field.Detail})
	}
	if len(f.UsedBy) > 0 {
		p.UsedBy = make([]UsedBy, 0, len(f.UsedBy))
	}
	for _, u := range f.UsedBy {
		by := UsedBy{Kind: u.Kind, ID: entityID(u.ID), Name: u.Name}
		if u.Count > 0 {
			by.Count = optional(new(narrow.Int32(u.Count)))
		}
		p.UsedBy = append(p.UsedBy, by)
	}
	if len(f.Workspaces) > 0 {
		p.Workspaces = make([]Workspace, 0, len(f.Workspaces))
	}
	for _, ws := range f.Workspaces {
		p.Workspaces = append(p.Workspaces, Workspace{ID: entityID(ws.ID), Name: ws.Name})
	}
	return p
}

// MarshalJSON encodes the legacy Problem Details body.
func (p Legacy) MarshalJSON() ([]byte, error) {
	type wire Legacy
	return json.Marshal(wire(p))
}
