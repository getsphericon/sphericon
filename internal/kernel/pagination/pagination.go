// Package pagination is the one page shape of every module List.
//
// Order rule: each module owns one order, used by every surface. History
// (Broadcasts, Automations runs) lists newest first, by id descending; Events by when they
// happened, then by id; catalogues (Templates, Segments, Tags, ...) list ascending by id.
//
// A list pages by number (ADR 0342): Page, List and Params. A cursor belongs to a feed (CursorPage,
// Cursor) and to the /ui-staff job list, which wraps River's cursor (IDCursor); IDPage is the keyset
// read of an internal iteration (an export, a send), never of a list.
package pagination

import (
	"context"
	"strconv"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/kernel/bounds/paginationbounds"
)

// DefaultPage and DefaultPageSize are what a caller that asks for no page gets: the contract's
// defaults (PageQuery), generated into package bounds.
const (
	DefaultPage     = paginationbounds.PageDefault
	DefaultPageSize = paginationbounds.PageSizeDefault
)

type Page[T any] struct {
	Items      []T `json:"items"`
	Page       int `json:"page"`
	PageSize   int `json:"pageSize"`
	TotalItems int `json:"totalItems"`
	TotalPages int `json:"totalPages"`
}

// NewPage is the page p of a list of total items, holding items. Items is never nil.
func NewPage[T any](items []T, p Params, total int) Page[T] {
	if items == nil {
		items = []T{}
	}
	pages := 0
	if p.PageSize != 0 {
		pages = total / p.PageSize
		if total%p.PageSize > 0 {
			pages++
		}
	}
	return Page[T]{Items: items, Page: p.Page, PageSize: p.PageSize, TotalItems: total, TotalPages: pages}
}

// Params are normalized page params: Page >= 1, PageSize >= 1.
type Params struct {
	Page     int
	PageSize int
}

// Offset is the number of rows before the page.
func (p Params) Offset() int { return (p.Page - 1) * p.PageSize }

// optional is satisfied by the generated optional integer page params of every surface.
type optional interface{ Get() (int32, bool) }

// ParamsOf is the page and the page size a list reads of the generated optional page params: the
// contract's defaults for one left out or below the contract's minimum, and a page size above the
// contract's maximum held to it.
func ParamsOf(page, pageSize optional) Params {
	p := Params{Page: DefaultPage, PageSize: DefaultPageSize}
	if v, ok := page.Get(); ok && v >= paginationbounds.PageMin {
		p.Page = int(v)
	}
	if v, ok := pageSize.Get(); ok && v >= paginationbounds.PageSizeMin {
		p.PageSize = min(int(v), paginationbounds.PageSizeMax)
	}
	return p
}

// Query is what List needs of a query: every generated ent *XQuery satisfies it, with Q the
// query itself and T its row. Limit and Offset mutate the builder and return it, so List
// starts each use from a Clone.
type Query[Q any, T any] interface {
	Clone() Q
	Limit(n int) Q
	Offset(n int) Q
	Count(ctx context.Context) (int, error)
	All(ctx context.Context) ([]T, error)
}

// List is one page of an ordered query: its total count, and its rows for the page. The order
// belongs on the query, which also serves the count: ent drops ORDER BY from a count query. The
// query given is left as it was. Items is never nil.
func List[Q Query[Q, T], T any](ctx context.Context, p Params, q Q) (Page[T], error) {
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return Page[T]{}, err
	}
	items, err := q.Clone().Limit(p.PageSize).Offset(p.Offset()).All(ctx)
	if err != nil {
		return Page[T]{}, err
	}
	return NewPage(items, p, total), nil
}

// Map is the page with each item passed through f: the handler's own mapping of the items (an
// extra a Converter cannot attach), before the page goes to the Converter. Items is never nil.
func (p Page[T]) Map[U any](f func(T) U) Page[U] {
	items := lo.Map(p.Items, func(item T, _ int) U { return f(item) })
	return Page[U]{Items: items, Page: p.Page, PageSize: p.PageSize, TotalItems: p.TotalItems, TotalPages: p.TotalPages}
}

// MapErr is Map with a mapping that can fail: the first error is returned and no page.
func (p Page[T]) MapErr[U any](f func(T) (U, error)) (Page[U], error) {
	items, err := lo.MapErr(p.Items, func(item T, _ int) (U, error) { return f(item) })
	if err != nil {
		return Page[U]{}, err
	}
	return Page[U]{Items: items, Page: p.Page, PageSize: p.PageSize, TotalItems: p.TotalItems, TotalPages: p.TotalPages}, nil
}

// Whole is an unpaginated list as its one page: page 1 of 1, as large as the list. Items is
// never nil.
func Whole[T any](items []T) Page[T] {
	if items == nil {
		items = []T{}
	}
	return Page[T]{Items: items, Page: DefaultPage, PageSize: len(items), TotalItems: len(items), TotalPages: 1}
}

// CursorPage is one page of a feed read after a cursor: the items, the cursor to read what
// follows, and whether more items follow right now. A page method of a Converter maps it whole,
// as it maps a Page.
type CursorPage[T any] struct {
	Items []T
	// NextCursor is the cursor after the last item, or the requested one on an empty page.
	NextCursor string
	// HasMore reports whether items follow the page.
	HasMore bool
}

// Cursor is the page of the rows a feed read for a limit: up to limit+1 rows in feed order, one
// past the limit meaning that more follow. NextCursor is cursorOf the last row kept, or the
// requested cursor when no row is. Items is never nil.
func Cursor[T any](rows []T, limit int, requested string, cursorOf func(T) string) CursorPage[T] {
	items := append([]T{}, rows[:min(len(rows), limit)]...)
	page := CursorPage[T]{Items: items, NextCursor: requested, HasMore: len(rows) > limit}
	if n := len(items); n > 0 {
		page.NextCursor = cursorOf(items[n-1])
	}
	return page
}

// Map is the page with the cursor kept and each item passed through f (an extra a Converter
// cannot attach). Items is never nil.
func (p CursorPage[T]) Map[U any](f func(T) U) CursorPage[U] {
	items := lo.Map(p.Items, func(item T, _ int) U { return f(item) })
	return CursorPage[U]{Items: items, NextCursor: p.NextCursor, HasMore: p.HasMore}
}

// IDPage is one page of rows read by their id, beyond an id cursor: an internal keyset iteration (the
// Audit log export, a Segment's Members) newest first before it, or ascending after it. It holds the items and the id cursor of the next page, 0 on the last one.
type IDPage[T any] struct {
	Items []T
	Next  int64
}

// ByID is the page of the rows read by id for a limit: up to limit+1 rows in the page's order, one
// past the limit meaning that another page follows, whose cursor is idOf the last row kept. Items
// is never nil.
func ByID[T any](rows []T, limit int, idOf func(T) int64) IDPage[T] {
	items := append([]T{}, rows[:min(len(rows), limit)]...)
	page := IDPage[T]{Items: items}
	if len(rows) > limit && limit > 0 {
		page.Next = idOf(items[limit-1])
	}
	return page
}

// IDCursor is the cursor of the page after the row id, as an IDPage's Next is handed out: the
// id's public form, so a cursor names no raw id.
func IDCursor(id int64) string { return strconv.FormatInt(id, 10) }

// ParseIDCursor reads a cursor IDCursor handed out back as its row id: empty is the first page,
// 0; ok is false for a cursor no page handed out, which each reader refuses in its own words.
func ParseIDCursor(cursor string) (id int64, ok bool) {
	if cursor == "" {
		return 0, true
	}
	id, err := strconv.ParseInt(cursor, 10, 64)
	if err != nil || id < 1 {
		return 0, false
	}
	return id, true
}

// Direction is the direction of a list's order, the contract's SortDirection.
type Direction string

const (
	// Asc is the smallest first: A to Z, the oldest first.
	Asc Direction = "asc"
	// Desc is the largest first: Z to A, the newest first.
	Desc Direction = "desc"
)
