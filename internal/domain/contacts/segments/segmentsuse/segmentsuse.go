// Package segmentsuse reads the Definition use the Segments make of a row (GLOSSARY "Definition
// use"): the Segments whose Condition names a Tag or tests a Custom field with a leaf a type does
// not take, and, apart, the Segments whose running or stopping erasure's pinned version does. It is a reader
// of the Removal check (internal/domain/orchestration/removalcheck), the one package easement lets import it, and which builds its Module, so every removal that checks a
// row reads every holder. It imports its owner's context only; the segments module does not import
// it.
package segmentsuse

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/segment"
	"github.com/getsphericon/sphericon/ent/segmenterasure"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bulkerasure"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
)

// Module is the Segments' reader of their Definition use (docs/architecture/modules.md, the
// <module>use readers).
type Module struct{}

// New builds the reader.
func New() *Module { return &Module{} }

// UsingTag returns the Workspace's Segments whose Condition names the Tag by its name, in id order.
// Archived ones count: restoring one must not leave it naming a missing Tag. A Condition keeps the
// name, not an id, so deleting the Tag would leave it matching nothing.
func (m *Module) UsingTag(ctx context.Context, l *scoped.WorkspaceLocked, name string) ([]*ent.Segment, error) {
	return m.holding(ctx, l, func(g conditiontree.Group) bool { return condition.NamesTag(g, name) })
}

// UnfitForCustomFieldType returns the Workspace's Segments, in id order, whose Condition tests the
// Custom field key with a leaf a field of type t does not take, so they would stop compiling were
// the field retyped, or names the field in an event test's filter (ADR 0153), which any retype
// would leave naming a field that is not there. Archived ones count, as for a Tag: restoring one
// must not bring back a Condition that no longer compiles.
func (m *Module) UnfitForCustomFieldType(ctx context.Context, l *scoped.WorkspaceLocked, key string, t customfieldtype.Type) ([]*ent.Segment, error) {
	return m.holding(ctx, l, func(g conditiontree.Group) bool { return condition.HoldsCustomField(g, key, t) })
}

// ErasingWithTag returns the Segments, in id order, of a running or stopping erasure whose pinned
// version's Condition names the Tag (ADR 0316, ADR 0283): the erasure keeps re-checking each
// candidate against that version, even after the Segment was edited, so the erasure holds what the
// version names until it ends, whatever the Segment's own Condition names now.
func (m *Module) ErasingWithTag(ctx context.Context, l *scoped.WorkspaceLocked, name string) ([]*ent.Segment, error) {
	return m.erasing(ctx, l, func(g conditiontree.Group) bool { return condition.NamesTag(g, name) })
}

// ErasingUnfitForCustomFieldType is UnfitForCustomFieldType for the version a running or stopping
// erasure pinned, as ErasingWithTag reads it.
func (m *Module) ErasingUnfitForCustomFieldType(ctx context.Context, l *scoped.WorkspaceLocked, key string, t customfieldtype.Type) ([]*ent.Segment, error) {
	return m.erasing(ctx, l, func(g conditiontree.Group) bool { return condition.HoldsCustomField(g, key, t) })
}

// holding returns the Workspace's Segments, in id order, whose current Condition holds.
func (m *Module) holding(ctx context.Context, l *scoped.WorkspaceLocked, holds func(conditiontree.Group) bool) ([]*ent.Segment, error) {
	all, err := l.Segment().QueryWithArchived().Order(ent.Asc(segment.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Filter(all, func(seg *ent.Segment, _ int) bool { return holds(seg.Condition.Group) }), nil
}

// erasing returns the Segments, in id order, of a running or stopping erasure whose pinned
// version's Condition holds.
func (m *Module) erasing(ctx context.Context, l *scoped.WorkspaceLocked, holds func(conditiontree.Group) bool) ([]*ent.Segment, error) {
	// An erasure of selected Contacts re-checks no Condition.
	jobs, err := l.SegmentErasure().Query().Where(bulkerasure.Unsettled(), segmenterasure.SegmentIDNotNil()).All(ctx)
	if err != nil {
		return nil, err
	}
	pins := lo.Map(jobs, func(job *ent.SegmentErasure, _ int) segments.Pin {
		return segments.Pin{SegmentID: *job.SegmentID, Number: *job.SegmentVersion}
	})
	conditions, err := segments.NewVersions().PinnedConditions(ctx, l.Scope(), pins)
	if err != nil {
		return nil, err
	}
	pinned := map[int64]bool{}
	for _, pin := range pins {
		pinned[pin.SegmentID] = pinned[pin.SegmentID] || holds(conditions[pin].Group)
	}
	all, err := l.Segment().QueryWithArchived().Where(segment.IDIn(lo.Keys(pinned)...)).Order(ent.Asc(segment.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.Filter(all, func(seg *ent.Segment, _ int) bool { return pinned[seg.ID] }), nil
}
