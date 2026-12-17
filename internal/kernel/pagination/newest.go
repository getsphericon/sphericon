package pagination

import (
	"bytes"
	"context"
	"encoding/base64"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// The columns a list read newest first orders by: every entity's created_at (TimeMixin) and id.
const (
	columnCreatedAt = "created_at"
	columnID        = "id"
)

// ErrBadCursor is a cursor of a list read newest first that no page handed out: refused as an
// unknown reference, never read as the first page.
var ErrBadCursor = validation.InvalidReference("pagination: invalid cursor", i18n.ErrorsListCursorInvalid)

// Newest is the position of a row in a list read newest first (ADR 0222): its creation instant
// and its id, which breaks a tie between rows created at one instant. The zero Newest is the
// start of the list.
type Newest struct {
	At time.Time
	ID int64
}

// NewestOf is the position of the row with the id that was created at the instant given. It is cut to
// microseconds, the precision Postgres stores.
func NewestOf(at time.Time, id int64) Newest {
	return Newest{At: at.Truncate(time.Microsecond), ID: id}
}

// Cursor is the opaque cursor of the page after n.
func (n Newest) Cursor() string {
	raw := strconv.FormatInt(n.At.UnixMicro(), 10) + ":" + strconv.FormatInt(n.ID, 10)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// ParseNewest reads back a cursor Cursor handed out: empty is the start of the list, and any
// other value Cursor could not have written is ErrBadCursor.
func ParseNewest(cursor string) (Newest, error) {
	if cursor == "" {
		return Newest{}, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return Newest{}, ErrBadCursor
	}
	micros, id, ok := strings.Cut(string(raw), ":")
	if !ok {
		return Newest{}, ErrBadCursor
	}
	at, err := strconv.ParseInt(micros, 10, 64)
	if err != nil {
		return Newest{}, ErrBadCursor
	}
	n, err := strconv.ParseInt(id, 10, 64)
	if err != nil || n < 1 {
		return Newest{}, ErrBadCursor
	}
	return Newest{At: time.UnixMicro(at).UTC(), ID: n}, nil
}

// Before is the keyset predicate of the page after n: the rows older than n, or created at its
// instant with a lower id. Pass it to an ent query as a predicate of the entity
// (`predicate.Contact(n.Before())`); it keeps every row for the start of the list.
func (n Newest) Before() func(*sql.Selector) {
	return func(s *sql.Selector) {
		if n == (Newest{}) {
			return
		}
		s.Where(sql.CompositeLT([]string{s.C(columnCreatedAt), s.C(columnID)}, n.At, n.ID))
	}
}

// NewestFirst is the order of a list read newest first: by creation, newest first, then by id,
// highest first. Pass it to an ent query's Order as an option of the entity
// (`contact.OrderOption(pagination.NewestFirst)`).
func NewestFirst(s *sql.Selector) {
	s.OrderBy(sql.Desc(s.C(columnCreatedAt)), sql.Desc(s.C(columnID)))
}

// NewestPage is one page of a list read newest first: its items and the cursor of the page after
// it, empty on the last.
type NewestPage[T any] struct {
	Items []T
	Next  string
}

// NewestPageOf is the page of the rows a list read for a limit: up to limit+1 rows newest first,
// one past the limit meaning that another page follows, whose cursor is the position of the last
// row kept. Items is never nil.
func NewestPageOf[T any](rows []T, limit int, positionOf func(T) Newest) NewestPage[T] {
	items := append([]T{}, rows[:min(len(rows), limit)]...)
	page := NewestPage[T]{Items: items}
	if len(rows) > limit && limit > 0 {
		page.Next = positionOf(items[limit-1]).Cursor()
	}
	return page
}

// NewestQuery is the query of an ent entity a list read newest first runs: its Where, Order and Limit
// answer the query itself, and All reads the rows. P is the entity's predicate and O its order
// option, both `func(*sql.Selector)`; every generated query has these methods.
type NewestQuery[Q any, P ~func(*sql.Selector), O ~func(*sql.Selector), T any] interface {
	Where(predicates ...P) Q
	Order(options ...O) Q
	Limit(n int) Q
	All(ctx context.Context) ([]T, error)
}

// ReadNewest is the page p names of the rows q selects, newest first (ADR 0222): the rows after the
// cursor, ordered by creation and id, one past the limit to tell whether another page follows.
// positionOf is where a row stands in the list. A cursor no page handed out is ErrBadCursor.
func ReadNewest[Q NewestQuery[Q, P, O, T], P ~func(*sql.Selector), O ~func(*sql.Selector), T any](
	ctx context.Context, q Q, p NewestParams, positionOf func(T) Newest,
) (NewestPage[T], error) {
	after, limit, err := p.Window()
	if err != nil {
		return NewestPage[T]{}, err
	}
	rows, err := q.Where(P(after.Before())).Order(O(NewestFirst)).Limit(limit + 1).All(ctx)
	if err != nil {
		return NewestPage[T]{}, err
	}
	return NewestPageOf(rows, limit, positionOf), nil
}

// NewestParams names a page of a list read newest first: the cursor the page before handed out,
// empty for the first, and the most rows on the page, the contract's default page size when below 1.
type NewestParams struct {
	Cursor string
	Limit  int
}

// optionalString is satisfied by the generated optional string cursor of every surface.
type optionalString interface{ Get() (string, bool) }

// NewestParamsOf is the page a list read newest first reads of the generated optional `cursor` and
// `limit` params; a limit left out is the module's default.
func NewestParamsOf(cursor optionalString, limit optional) NewestParams {
	p := NewestParams{}
	if v, ok := cursor.Get(); ok {
		p.Cursor = v
	}
	if v, ok := limit.Get(); ok {
		p.Limit = int(v)
	}
	return p
}

// Window is where the page starts and how many rows it holds: the keyset position its Cursor names
// (ErrBadCursor for one no page handed out) and its limit, the default page size when below 1.
func (p NewestParams) Window() (Newest, int, error) {
	after, err := ParseNewest(p.Cursor)
	if err != nil {
		return Newest{}, 0, err
	}
	limit := p.Limit
	if limit < 1 {
		limit = DefaultPageSize
	}
	return after, limit, nil
}

// Map is the page with each item passed through f (an extra a Converter cannot attach), its cursor
// kept. Items is never nil.
func (p NewestPage[T]) Map[U any](f func(T) U) NewestPage[U] {
	return NewestPage[U]{Items: lo.Map(p.Items, func(item T, _ int) U { return f(item) }), Next: p.Next}
}

// MapErr is Map with a mapping that can fail: the first error is returned and no page.
func (p NewestPage[T]) MapErr[U any](f func(T) (U, error)) (NewestPage[U], error) {
	items, err := lo.MapErr(p.Items, func(item T, _ int) (U, error) { return f(item) })
	if err != nil {
		return NewestPage[U]{}, err
	}
	return NewestPage[U]{Items: items, Next: p.Next}, nil
}

// NameCursor is the opaque cursor of the page after the row named name, for a list of names read
// in alphabetical order (a distinct value is not a row with a creation instant).
func NameCursor(name string) string { return base64.RawURLEncoding.EncodeToString([]byte(name)) }

// ParseNameCursor reads back a cursor NameCursor handed out: empty is the start of the list, and
// any other value NameCursor could not have written is ErrBadCursor.
func ParseNameCursor(cursor string) (string, error) {
	if cursor == "" {
		return "", nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil || len(raw) == 0 || !utf8.Valid(raw) || bytes.IndexByte(raw, 0) >= 0 {
		return "", ErrBadCursor
	}
	return string(raw), nil
}
