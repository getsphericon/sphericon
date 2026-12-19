// Package rulesuse reads the Definition use the Rules make of a row (GLOSSARY "Definition use"):
// the kept Rules whose live version or draft names a Tag, in a Condition leaf or a tag Action, or
// tests a Custom field with a leaf a type does not take or sets it with a Set field. It is a reader of the Removal check
// (internal/domain/orchestration/removalcheck), the one package easement lets import it, so every
// removal that checks a row reads every holder, and which builds its Module. The rules module does
// not import it.
package rulesuse

import (
	"context"
	"slices"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/rule"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// Module is the rules module's reader of the Definition use of a row
// (docs/architecture/modules.md).
type Module struct{}

// New builds the reader. It needs nothing: every question reads in the scope it is given.
func New() *Module { return &Module{} }

// UnfitForCustomFieldType returns the Workspace's kept Rules, in id order, whose live version or
// draft tests the Custom field key in its Condition with a leaf a field of type t does not take, so
// it would stop compiling were the field retyped, or names the field in an event test's filter (ADR
// 0153), which any retype would leave naming a field that is not there, or sets it with a Set field
// (ADR 0125), whatever the new type, since its literal and its copied value were checked against the
// type the field has. A deleted Rule acts on nothing, so it does not count.
func (m *Module) UnfitForCustomFieldType(ctx context.Context, l *ent.WorkspaceLocked, key string, t customfieldtype.Type) ([]*ent.Rule, error) {
	kept, err := keptWithVersions(ctx, l)
	if err != nil {
		return nil, err
	}
	return lo.Filter(kept, func(r *ent.Rule, _ int) bool {
		return lo.SomeBy(versions(r), func(v *ent.RuleVersion) bool {
			return condition.HoldsCustomField(v.Condition.Group, key, t) ||
				triggerNames(v, func(d condition.Definitions) bool { return slices.Contains(d.CustomFields, key) }) ||
				slices.ContainsFunc(v.Actions, func(a ruleaction.Action) bool { return a.SetsField(key) })
		})
	}), nil
}

// UsingTag returns the Workspace's kept Rules, in id order, whose live version or draft names the
// Tag by its name: in a Condition leaf or in a tag Action (spec #767, "In use"). A deleted Rule
// acts on nothing, so it does not hold the Tag.
func (m *Module) UsingTag(ctx context.Context, l *ent.WorkspaceLocked, name string) ([]*ent.Rule, error) {
	kept, err := keptWithVersions(ctx, l)
	if err != nil {
		return nil, err
	}
	return lo.Filter(kept, func(r *ent.Rule, _ int) bool {
		return lo.SomeBy(versions(r), func(v *ent.RuleVersion) bool { return namesTag(v, name) })
	}), nil
}

// keptWithVersions returns the Workspace's kept Rules in id order, each with its live version and
// its draft.
func keptWithVersions(ctx context.Context, l *ent.WorkspaceLocked) ([]*ent.Rule, error) {
	return l.Rule().Query().WithLiveAndDraftVersions(func(q *ent.RuleVersionQuery) { q.WithTriggers() }).Order(ent.Asc(rule.FieldID)).All(ctx)
}

// versions are the Rule's live and draft versions that exist.
func versions(r *ent.Rule) []*ent.RuleVersion { return versioneddefinition.Versions(r) }

// namesTag reports whether the version names the Tag in its Condition or in a tag Action.
func namesTag(v *ent.RuleVersion, name string) bool {
	return condition.NamesTag(v.Condition.Group, name) ||
		triggerNames(v, func(d condition.Definitions) bool { return slices.Contains(d.Tags, name) }) ||
		slices.ContainsFunc(v.Actions, func(a ruleaction.Action) bool { return a.NamesTag(name) })
}

func triggerNames(v *ent.RuleVersion, names func(condition.Definitions) bool) bool {
	return slices.ContainsFunc(v.Edges.Triggers, func(trigger *ent.RuleVersionTrigger) bool {
		return trigger.Filter != nil && names(condition.NamedDefinitions(trigger.Action, *trigger.Filter))
	})
}
