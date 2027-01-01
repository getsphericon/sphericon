// Package workspaceresultsuse reads the use the Results list makes of a row: the Definition use of
// a Result whose matcher's filter names a Tag or a Custom field (ADR 0404). It is a reader of the
// Removal check (internal/domain/orchestration/removalcheck), the one package easement lets import
// it. The workspaceresults module does not import it.
package workspaceresultsuse

import (
	"context"
	"slices"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/workspaceresult"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/vocabulary/tagname"
)

// Module is the Results list's reader of the use of a row.
type Module struct{}

// New builds the reader. It needs nothing: every question reads in the scope it is given.
func New() *Module { return &Module{} }

// UsingTag returns the Results whose matcher's filter names the Tag, in the list's order.
func (m *Module) UsingTag(ctx context.Context, l *scoped.WorkspaceLocked, name string) ([]*ent.WorkspaceResult, error) {
	return using(ctx, l, func(d condition.Definitions) bool {
		return slices.ContainsFunc(d.Tags, func(n string) bool { return tagname.Same(n, name) })
	})
}

// UsingCustomField returns the Results whose matcher's filter names the Custom field key, a
// contact.field_changed matcher that tests its `customFieldKey` too, in the list's order: any
// retype breaks it, as it does an Automation's matcher.
func (m *Module) UsingCustomField(ctx context.Context, l *scoped.WorkspaceLocked, key string) ([]*ent.WorkspaceResult, error) {
	return using(ctx, l, func(d condition.Definitions) bool { return slices.Contains(d.CustomFields, key) })
}

// using returns the Results whose matcher's filter names what holds reports, in the list's order.
func using(ctx context.Context, l *scoped.WorkspaceLocked, holds func(condition.Definitions) bool) ([]*ent.WorkspaceResult, error) {
	all, err := l.WorkspaceResult().Query().Order(ent.Asc(workspaceresult.FieldPosition, workspaceresult.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Filter(all, func(r *ent.WorkspaceResult, _ int) bool {
		return r.Matcher.Filter != nil && holds(condition.NamedDefinitions(r.Matcher.Action, *r.Matcher.Filter))
	}), nil
}
