// Package onsiteformsuse reads the Definition use the On-site forms make of a row (GLOSSARY
// "Definition use"): the forms whose published version pins a Segment version, ADR 0316, that names
// a Tag or tests a Custom field with a leaf a type does not take. It is a reader of the Removal
// check (internal/domain/orchestration/removalcheck), the one package easement lets import it, and
// which builds its Module, so every removal that checks a row reads every holder. The onsiteforms
// module does not import it.
package onsiteformsuse

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/onsiteform"
	"github.com/getsphericon/sphericon/ent/onsiteformversion"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
)

// Module is the On-site forms' reader of their Definition use (docs/architecture/modules.md, the
// <module>use readers).
type Module struct{}

// New builds the reader.
func New() *Module { return &Module{} }

// UsingTag returns the Workspace's On-site forms, in id order, whose live version pins a Segment
// version whose Condition names the Tag by its name. The pinned version is immutable, so a later
// edit of the Segment does not release the Tag; a draft pins nothing and follows the Segment's
// latest version, which the Segment's own reader answers for. An archived form counts: restoring
// it brings back the live version and its pin.
func (m *Module) UsingTag(ctx context.Context, l *ent.WorkspaceLocked, name string) ([]*ent.OnsiteForm, error) {
	return m.pinning(ctx, l, func(c conditiontree.Group) bool { return condition.NamesTag(c, name) })
}

// UnfitForCustomFieldType returns the Workspace's On-site forms, in id order, whose live version
// pins a Segment version whose Condition tests the Custom field key with a leaf a field of type t
// does not take, or names the field in an event test's filter (ADR 0153), as a Segment does.
func (m *Module) UnfitForCustomFieldType(ctx context.Context, l *ent.WorkspaceLocked, key string, t customfieldtype.Type) ([]*ent.OnsiteForm, error) {
	return m.pinning(ctx, l, func(c conditiontree.Group) bool { return condition.HoldsCustomField(c, key, t) })
}

// pinning returns the forms whose live version pins a Segment version whose Condition's root group
// holds.
func (m *Module) pinning(ctx context.Context, l *ent.WorkspaceLocked, holds func(conditiontree.Group) bool) ([]*ent.OnsiteForm, error) {
	pins, err := l.OnsiteFormVersion().Query().
		Where(
			onsiteformversion.PublicationStateEQ(definitionstate.PublicationStateLive),
			onsiteformversion.SegmentIDNotNil(), onsiteformversion.SegmentVersionNotNil(),
		).All(ctx)
	if err != nil || len(pins) == 0 {
		return nil, err
	}
	pinOf := func(p *ent.OnsiteFormVersion) segments.Pin {
		return segments.Pin{SegmentID: *p.SegmentID, Number: *p.SegmentVersion}
	}
	conditions, err := segments.NewVersions().PinnedConditions(ctx, l.Scope(), lo.Uniq(lo.Map(pins, func(p *ent.OnsiteFormVersion, _ int) segments.Pin { return pinOf(p) })))
	if err != nil {
		return nil, err
	}
	var ids []int64
	for _, p := range pins {
		if c, ok := conditions[pinOf(p)]; ok && holds(c.Group) {
			ids = append(ids, p.OnsiteFormID)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	return l.OnsiteForm().QueryWithArchived().Where(onsiteform.IDIn(ids...)).Order(ent.Asc(onsiteform.FieldID)).All(ctx)
}
