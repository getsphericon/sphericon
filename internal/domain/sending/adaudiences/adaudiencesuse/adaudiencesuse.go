// Package adaudiencesuse reads the Definition use the Ad audiences make of a row (GLOSSARY
// "Definition use"): those whose pinned Segment version names a Tag or tests a Custom field with a
// leaf a type does not take. It is a reader of the Removal check
// (internal/domain/orchestration/removalcheck), the one package easement lets import it.
package adaudiencesuse

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/adaudience"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/vocabulary/adaudiencestate"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
)

// Module is the Ad audiences' reader of their Definition use.
type Module struct{}

// New builds the reader.
func New() *Module { return &Module{} }

// UsingTag returns the Ad audiences at work whose pinned Segment version names the Tag, in id order:
// the version stays as it is, so deleting the Tag would change who their lists hold.
func (m *Module) UsingTag(ctx context.Context, l *scoped.WorkspaceLocked, name string) ([]*ent.AdAudience, error) {
	return holding(ctx, l, func(c conditiontree.Segment) bool { return condition.NamesTag(c.Group, name) })
}

// UnfitForCustomFieldType returns the Ad audiences at work, in id order, whose pinned Segment version
// tests the Custom field key with a leaf a field of type t does not take, or names it in an event
// test's filter.
func (m *Module) UnfitForCustomFieldType(ctx context.Context, l *scoped.WorkspaceLocked, key string, t customfieldtype.Type) ([]*ent.AdAudience, error) {
	return holding(ctx, l, func(c conditiontree.Segment) bool { return condition.HoldsCustomField(c.Group, key, t) })
}

// holding returns the Ad audiences at work whose pinned Segment version's Condition satisfies holds.
// One being turned off sends no list.
func holding(ctx context.Context, l *scoped.WorkspaceLocked, holds func(conditiontree.Segment) bool) ([]*ent.AdAudience, error) {
	rows, err := l.AdAudience().Query().Where(adaudience.WantedStateEQ(adaudiencestate.WantedOn)).
		WithSegmentVersion().Order(ent.Asc(adaudience.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	pinOf := func(a *ent.AdAudience, _ int) segments.Pin {
		return segments.Pin{SegmentID: a.SegmentID, Number: a.Edges.SegmentVersion.Number}
	}
	held, err := segments.NewVersions().Holding(ctx, l.Scope(), lo.Map(rows, pinOf), holds)
	if err != nil {
		return nil, err
	}
	return lo.Filter(rows, func(a *ent.AdAudience, i int) bool { return held[pinOf(a, i)] }), nil
}
