package condition

import (
	"context"
	"encoding/json"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The checks of a Condition and of an Event matcher's filter a person saves: all this module can
// tell. What a test names above it (References) is conditioncheck's to look up.

// MaxNodes is how many groups and tests a Condition or an Event matcher's filter may have, nested
// ones and those of a filter inside it included (ADR 0054). It is checked when one is saved, never
// when a stored one is read.
const MaxNodes = 100

// CheckSegment tells why a Segment's Condition is refused, nil when it is not: it is too big, it does
// not read as its place's tree, or a leaf names a Tag or a Custom field the Workspace of s does not
// have, or tests the field by a test its type does not take.
func (m *Module) CheckSegment(ctx context.Context, s *scoped.Scoped, g conditiontree.Segment) (*RefusalError, error) {
	return m.check(ctx, s, g.Group, segmentPlace)
}

// CheckRule is CheckSegment for a Rule's Condition. A property test may name any key.
func (m *Module) CheckRule(ctx context.Context, s *scoped.Scoped, g conditiontree.Rule) (*RefusalError, error) {
	return m.check(ctx, s, g.Group, rulePlace)
}

// CheckBranch is CheckRule for a Branch path's Condition.
func (m *Module) CheckBranch(ctx context.Context, s *scoped.Scoped, g conditiontree.Branch) (*RefusalError, error) {
	return m.check(ctx, s, g.Group, branchPlace)
}

// CheckWaitForEvent is CheckRule for a Wait for event's Condition.
func (m *Module) CheckWaitForEvent(ctx context.Context, s *scoped.Scoped, g conditiontree.WaitForEvent) (*RefusalError, error) {
	return m.check(ctx, s, g.Group, waitPlace)
}

func (m *Module) check(ctx context.Context, s *scoped.Scoped, g conditiontree.Group, at place) (*RefusalError, error) {
	if size := g.Size(); size > MaxNodes {
		return position{}.refuse(i18n.Msg(i18n.ReasonsConditionTooBig, map[string]any{i18n.ArgCount: MaxNodes, "Got": size})), nil
	}
	tree, err := decode(g, at)
	if err != nil {
		return refused(err)
	}
	_, err = (&compiler{s: s, now: m.now(), trigger: json.RawMessage(`{}`)}).group(ctx, tree)
	return refused(err)
}

// CheckFilter tells why the filter of an Event matcher is refused, nil when it is not or the matcher
// has none: it is too big, or it does not compile for the matcher's action and Channels. It reads
// nothing of the Workspace: what the filter names there is CheckFilterNames'.
func CheckFilter(m eventmatcher.Matcher) *RefusalError {
	if m.Filter == nil {
		return nil
	}
	if size := m.Filter.Size(); size > MaxNodes {
		return inFilter.refuse(i18n.Msg(i18n.ReasonsFilterTooBig, map[string]any{i18n.ArgCount: MaxNodes, "Got": size}))
	}
	if _, err := CompileSelectedEventFilter(m.Action, m.Channels, *m.Filter); err != nil {
		return refusalOf(err).under(inFilter)
	}
	return nil
}

// CheckFilterNames tells why the filter of an Event matcher is refused for the Tag or the Custom field
// it names (NamedDefinitions), which the Workspace of s does not have: such a filter would never
// match. A Tag is named as the Event carries it, by its stored name, so another spelling of it is
// refused too. The filter is one CheckFilter passes.
func (m *Module) CheckFilterNames(ctx context.Context, s *scoped.Scoped, matcher eventmatcher.Matcher) (*RefusalError, error) {
	if matcher.Filter == nil {
		return nil, nil
	}
	tree, err := decodeFilter(matcher.Filter.Group)
	if err == nil {
		err = (&compiler{s: s, now: m.now()}).checkNames(ctx, matcher.Action, tree)
	}
	return refused(under(err, inFilter))
}

// checkNames refuses a filter of the Events of action that names a Tag or a Custom field the
// Workspace does not have.
func (c *compiler) checkNames(ctx context.Context, action string, tree filterGroup) error {
	switch action {
	case systemevent.ContactTagged, systemevent.ContactUntagged:
		for _, t := range testsNaming(tree, tagProperty) {
			exists, err := c.storedTag(ctx, t.name)
			if err != nil {
				return err
			}
			if !exists {
				return t.at.refuse(i18n.Msg(i18n.ConditionsUnknownTag, map[string]any{i18n.ArgName: t.name}))
			}
		}
	case systemevent.ContactFieldChanged:
		for _, t := range testsNaming(tree, customFieldProperty) {
			if _, err := c.customFieldType(ctx, t.name); err != nil {
				return under(err, t.at)
			}
		}
	}
	return nil
}
