package rules

import (
	"context"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/rule"
	"github.com/getsphericon/sphericon/ent/rulefiring"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
)

// State is where a Rule is in its life, as the list shows it: a draft until it is first published,
// then active or inactive (docs/standards/ui.md, "Status and its details").
type State string

const (
	// StateDraft is a Rule never published: it has no live version.
	StateDraft State = "draft"
	// StateActive is a published Rule that fires.
	StateActive State = "active"
	// StateInactive is a published Rule that fires on nothing.
	StateInactive State = "inactive"
)

// Sort is what the list is ordered by.
type Sort string

const (
	// SortUpdatedAt orders by the last change.
	SortUpdatedAt Sort = "updatedAt"
	// SortName orders by name.
	SortName Sort = "name"
)

// ListFilter narrows and orders the Rule list; the zero value is every kept Rule, ascending
// by id (ADR 0342).
type ListFilter struct {
	// Search keeps the Rules whose name contains it, ignoring case.
	Search string
	// States keeps the Rules in one of them; empty keeps every one.
	States []State
	// Sort is what the list is ordered by; empty is the id, the catalogue's order (ADR 0342).
	Sort Sort
	// Direction of the order; empty is ascending by id, the newest first by a time, A to Z by name.
	Direction pagination.Direction
}

// Listed is a Rule of the list with what the list shows beside it.
type Listed struct {
	Rule *ent.Rule
	// LastFiredAt is when the Rule last fired; nil for a Rule that never fired.
	LastFiredAt *time.Time
}

// where is the predicate of the State.
func (s State) where() predicate.Rule {
	switch s {
	case StateDraft:
		return rule.Not(rule.HasLiveVersion())
	case StateActive:
		return rule.ActivityStateEQ(definitionstate.ActivityStateActive)
	case StateInactive:
		return rule.And(rule.ActivityStateEQ(definitionstate.ActivityStateInactive), rule.HasLiveVersion())
	}
	return rule.Or()
}

// terms is the ORDER BY of the filter. The id breaks every tie in the same direction, so a page is
// stable.
func (f ListFilter) terms() []rule.OrderOption {
	dir := f.Direction
	if dir == "" {
		dir = pagination.Desc
		if f.Sort == "" || f.Sort == SortName {
			dir = pagination.Asc
		}
	}
	term := sql.OrderAsc()
	if dir == pagination.Desc {
		term = sql.OrderDesc()
	}
	if f.Sort == SortName {
		return []rule.OrderOption{rule.ByName(term), rule.ByID(term)}
	}
	if f.Sort == "" {
		return []rule.OrderOption{rule.ByID(term)}
	}
	return []rule.OrderOption{rule.ByUpdatedAt(term), rule.ByID(term)}
}

// List returns one page of the Workspace's Rules that f lets through, in its order, each with its
// live and draft versions and when it last fired.
func (m *Module) List(ctx context.Context, s *scoped.Scoped, p pagination.Params, f ListFilter) (pagination.Page[Listed], error) {
	page, err := pagination.List(ctx, p, listQuery(s, f).Order(f.terms()...))
	if err != nil {
		return pagination.Page[Listed]{}, err
	}
	last, err := lastFirings(ctx, s, lo.Map(page.Items, func(r *ent.Rule, _ int) int64 { return r.ID }))
	if err != nil {
		return pagination.Page[Listed]{}, err
	}
	return page.Map(func(r *ent.Rule) Listed { return Listed{Rule: r, LastFiredAt: last[r.ID]} }), nil
}

// listQuery is the Rules f lets through, with their versions; its sort is not read.
func listQuery(s *scoped.Scoped, f ListFilter) *ent.RuleQuery {
	q := s.Rule().Query()
	if f.Search != "" {
		q.Where(rule.NameContainsFold(f.Search))
	}
	if len(f.States) > 0 {
		q.Where(rule.Or(lo.Map(f.States, func(s State, _ int) predicate.Rule { return s.where() })...))
	}
	return withVersions(q)
}

// lastFiring is when one Rule last fired; At is null for a Rule that never fired.
type lastFiring struct {
	ID int64      `sql:"id"`
	At *time.Time `sql:"last_fired_at"`
}

// lastFiringColumn is the column lastFirings selects each Rule's last Firing time as.
const lastFiringColumn = "last_fired_at"

// lastFirings reads when each Rule of ids last fired, keyed by id, in one query: per Rule, its newest
// Firing found through the (workspace_id, rule_id, id) index, so a Rule that fired often costs
// no more than one that fired once. A Rule that never fired is absent.
func lastFirings(ctx context.Context, s *scoped.Scoped, ids []int64) (map[int64]*time.Time, error) {
	if len(ids) == 0 {
		return map[int64]*time.Time{}, nil
	}
	var rows []lastFiring
	err := s.Rule().Query().Where(rule.IDIn(ids...)).
		Modify(func(sel *sql.Selector) {
			f := sql.Table(rulefiring.Table)
			newest := sql.Select(f.C(rulefiring.FieldCreatedAt)).From(f).
				Where(sql.And(
					sql.ColumnsEQ(f.C(rulefiring.FieldWorkspaceID), sel.C(rule.FieldWorkspaceID)),
					sql.ColumnsEQ(f.C(rulefiring.FieldRuleID), sel.C(rule.FieldID)),
				)).
				OrderBy(sql.Desc(f.C(rulefiring.FieldID))).
				Limit(1)
			sel.Select(sel.C(rule.FieldID)).AppendSelectExprAs(newest, lastFiringColumn)
		}).Scan(ctx, &rows)
	if err != nil {
		return nil, err
	}
	return lo.SliceToMap(rows, func(r lastFiring) (int64, *time.Time) { return r.ID, r.At }), nil
}
