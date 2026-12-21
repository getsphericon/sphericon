// Package mapping projects classified refusals into Problem Details members.
package mapping

import (
	"fmt"
	"net/http"
	"time"

	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Members are the values used by the generated Problem Details converters.
type Members struct {
	Code          validation.Code
	Title         OptionalString
	Status        OptionalInt32
	Type          OptionalString
	Instance      OptionalString
	Detail        OptionalString
	Errors        []Field
	RetryAfter    OptionalInt32
	NextRequestAt OptionalTime
	Via           OptionalString
	Debug         OptionalDebug
	UsedBy        []UsedBy
	Workspaces    []Workspace
}

// Field records a refused input and its JSON Pointer.
type Field struct {
	Pointer string
	Code    validation.Code
	Detail  string
}

// UsedBy identifies a row that blocks a removal.
type UsedBy struct {
	Kind  string
	ID    string
	Name  string
	Count OptionalInt32
}

// Workspace identifies a Workspace whose sole Owner is the departing User.
type Workspace struct {
	ID   string
	Name string
}

// Debug carries the details shown by the development instance.
type Debug struct {
	Error     string
	Stack     OptionalString
	RequestID OptionalString
	Method    string
	Path      string
}

// Optional distinguishes an omitted response member from a present zero value.
type Optional[T any] struct {
	Value T
	Set   bool
}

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

func entityID(key int64) string { return convert.ID[string](key) }

// ProblemMembers prepares a classified failure for a Problem Details converter.
func ProblemMembers(f response.Failure) *Members {
	p := &Members{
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
		by := UsedBy{Kind: string(u.Kind), ID: entityID(u.ID), Name: u.Name}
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

// UsedByKind validates the projection against the destination contract's enum.
func UsedByKind[T ~string, P interface {
	*T
	UnmarshalText([]byte) error
}](kind string) T {
	value, ok := convert.ParseEnum[T, P](kind)
	if !ok {
		panic(fmt.Sprintf("invalid Problem Details use kind %q", kind))
	}
	return value
}
