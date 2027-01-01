// Package conditioncheck is the check of a Condition and of an Event matcher a person saves (ADR
// 0133, ADR 0153, ADR 0181): the condition module's own check, and then that the Broadcasts, the
// Automations and the On-site forms the tests name are the Workspace's, which the condition module,
// a context below, cannot ask. Rules, Automations, the Results list (ADR 0404) and the use cases that
// save and preview a Segment check through it, and each answers the refusal in its own words
// (condition.RefusalError.In).
//
// An archived Broadcast, Automation or On-site form is the Workspace's: Archive keeps its row and the
// Events that name it, so a filter naming it still matches them, and none is ever deleted by its
// owner (ADR 0100). A reference is no Definition use: the Removal check does not read it.
package conditioncheck

import (
	"context"
	"fmt"
	"slices"

	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/onsiteform"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/jsonvalue"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Same compares the action, exit scope and filter of two matchers by value (ADR 0169): a save that
// gives the stored matcher again changes nothing.
func Same(a, b eventmatcher.Matcher) bool {
	return a.Action == b.Action && slices.Equal(a.Channels, b.Channels) && a.CoversAutomationEmail == b.CoversAutomationEmail && jsonvalue.Same(a.Filter, b.Filter)
}

// Shape tells why a matcher is refused whatever the Workspace has, nil when it is not: its selection
// is not legal for use, or its filter is too big or does not compile (condition.CheckFilter).
func Shape(m eventmatcher.Matcher, use systemevent.Use) *condition.RefusalError {
	if wrong := m.Selection().Check(use); wrong != nil {
		return condition.RefuseField(validation.Nested(fieldname.Selection, selectionField(wrong.Field)), validation.SelectionReason(wrong))
	}
	return condition.CheckFilter(m)
}

// selectionField is the name of the request field of a Selection that a refusal names.
func selectionField(f eventmatcher.Field) string {
	switch f {
	case eventmatcher.FieldAction:
		return fieldname.Action
	case eventmatcher.FieldChannels:
		return fieldname.Channels
	case eventmatcher.FieldKind:
		return fieldname.Kind
	}
	return fieldname.Selection
}

// Module checks what a Condition or a matcher names against the Workspace of the scope it is given.
// Each check tells why the save is refused, nil when it is not; its error is a failure to read.
type Module struct{ conditions *condition.Module }

// New builds the check over the condition module.
func New(conditions *condition.Module) *Module { return &Module{conditions: conditions} }

// Segment checks a Segment's Condition.
func (m *Module) Segment(ctx context.Context, s *scoped.Scoped, g conditiontree.Segment) (*condition.RefusalError, error) {
	refused, err := m.conditions.CheckSegment(ctx, s, g)
	if refused != nil || err != nil {
		return refused, err
	}
	return unknown(ctx, s, condition.References(g.Group))
}

// Rule checks a Rule's Condition.
func (m *Module) Rule(ctx context.Context, s *scoped.Scoped, g conditiontree.Rule) (*condition.RefusalError, error) {
	refused, err := m.conditions.CheckRule(ctx, s, g)
	if refused != nil || err != nil {
		return refused, err
	}
	return unknown(ctx, s, condition.References(g.Group))
}

// Branch checks the Condition of a Branch's path.
func (m *Module) Branch(ctx context.Context, s *scoped.Scoped, g conditiontree.Branch) (*condition.RefusalError, error) {
	refused, err := m.conditions.CheckBranch(ctx, s, g)
	if refused != nil || err != nil {
		return refused, err
	}
	return unknown(ctx, s, condition.References(g.Group))
}

// WaitForEvent checks the Condition of a Wait for event.
func (m *Module) WaitForEvent(ctx context.Context, s *scoped.Scoped, g conditiontree.WaitForEvent) (*condition.RefusalError, error) {
	refused, err := m.conditions.CheckWaitForEvent(ctx, s, g)
	if refused != nil || err != nil {
		return refused, err
	}
	return unknown(ctx, s, condition.References(g.Group))
}

// Matcher checks what the filter of an Event matcher names: its Tags and Custom fields
// (condition.Module.CheckFilterNames) and its references. The matcher is one Shape passes.
func (m *Module) Matcher(ctx context.Context, s *scoped.Scoped, matcher eventmatcher.Matcher) (*condition.RefusalError, error) {
	refused, err := m.conditions.CheckFilterNames(ctx, s, matcher)
	if refused != nil || err != nil {
		return refused, err
	}
	return unknown(ctx, s, condition.FilterReferences(matcher))
}

// unknown is the refusal of the first of refs the Workspace of s does not have, nil when it has them
// all.
func unknown(ctx context.Context, s *scoped.Scoped, refs []condition.Reference) (*condition.RefusalError, error) {
	asked := map[condition.ReferenceKind][]int64{}
	for _, r := range refs {
		asked[r.Kind] = append(asked[r.Kind], r.ID)
	}
	had := map[condition.ReferenceKind][]int64{}
	for kind, ids := range asked {
		found, err := known(ctx, s, kind, ids)
		if err != nil {
			return nil, fmt.Errorf("read each %s a condition names: %w", kind, err)
		}
		had[kind] = found
	}
	for _, r := range refs {
		if !slices.Contains(had[r.Kind], r.ID) {
			return r.Unknown(), nil
		}
	}
	return nil, nil
}

// known is the ids among ids of the kind the Workspace of s has, archived ones included.
func known(ctx context.Context, s *scoped.Scoped, kind condition.ReferenceKind, ids []int64) ([]int64, error) {
	switch kind {
	case condition.ReferenceBroadcast:
		return s.Broadcast().QueryWithArchived().Where(broadcast.IDIn(ids...)).IDs(ctx)
	case condition.ReferenceAutomation:
		return s.Automation().QueryWithArchived().Where(automation.IDIn(ids...)).IDs(ctx)
	case condition.ReferenceForm:
		return s.OnsiteForm().QueryWithArchived().Where(onsiteform.IDIn(ids...)).IDs(ctx)
	}
	return nil, fmt.Errorf("unknown kind of reference %q", kind)
}
