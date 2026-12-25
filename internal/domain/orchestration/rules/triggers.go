package rules

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/onsiteform"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/reactions"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/rulebounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/jsonvalue"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/fieldpath"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// TriggerMatchers is the ordered list of Event selections of a loaded Rule version.
func TriggerMatchers(v *ent.RuleVersion) []eventmatcher.Matcher {
	return lo.Map(v.Edges.Triggers, func(row *ent.RuleVersionTrigger, _ int) eventmatcher.Matcher {
		selected := row.ChannelSnapshot
		if len(selected) == 0 {
			selected = row.Channels
		}
		return eventmatcher.Matcher{Action: row.Action, Channels: selected, Filter: row.Filter}
	})
}

func saveTriggers(ctx context.Context, s *ent.Scoped, versionID int64, triggers []eventmatcher.Matcher) error {
	creates := lo.Map(triggers, func(m eventmatcher.Matcher, _ int) *ent.RuleVersionTriggerScopedCreate {
		return s.RuleVersionTrigger().Create().SetVersionID(versionID).SetAction(m.Action).
			SetChannels(m.Channels).SetFilter(m.Filter)
	})
	return s.RuleVersionTrigger().CreateBulk(creates...).Exec(ctx)
}

// Published freezes the Channel set of every System selection that used the default set.
func (versioned) Published(ctx context.Context, l *ent.WorkspaceLocked, v, _ *ent.RuleVersion, _ bool) error {
	for _, row := range v.Edges.Triggers {
		if len(row.Channels) != 0 || len(row.ChannelSnapshot) != 0 {
			continue
		}
		policy, ok := systemevent.ForAction(row.Action)
		if !ok {
			continue
		}
		if applicable := policy.ApplicableChannels(); len(applicable) != 0 {
			if err := l.RuleVersionTrigger().UpdateOneID(row.ID).SetChannelSnapshot(applicable).Exec(ctx); err != nil {
				return err
			}
		}
	}
	return nil
}

func (m *Module) cleanTriggers(ctx context.Context, s *ent.Scoped, in []eventmatcher.Matcher) ([]eventmatcher.Matcher, error) {
	if err := validation.MinItems(fieldname.TriggerEvents, len(in), rulebounds.TriggerEventsMinItems); err != nil {
		return nil, err
	}
	out := make([]eventmatcher.Matcher, 0, len(in))
	for i := range in {
		t := in[i]
		at := fieldpath.Index(fieldname.TriggerEvents, i)
		selection := t.Selection()
		if selection.Kind == eventmatcher.SelectionCustomer {
			t.Action = strings.TrimSpace(t.Action)
			if t.Action == "" {
				continue
			}
		}
		if !t.Selection().Valid(systemevent.UseRule) {
			field := at + ".selection.action"
			if selection.Kind == eventmatcher.SelectionSystem {
				policy, _ := systemevent.ForAction(t.Action)
				if slices.ContainsFunc(policy.ApplicableChannels(), func(c channels.Channel) bool {
					return policy.Allows(systemevent.UseRule, []channels.Channel{c})
				}) {
					field = at + ".selection.channels"
				}
			}
			return nil, ErrInvalid.Reason(field, i18n.Msg(i18n.ReasonsTriggerNotPermitted, nil), nil)
		}
		t.Channels = slices.Clone(t.Channels)
		slices.Sort(t.Channels)
		if len(t.Channels) != len(slices.Compact(slices.Clone(t.Channels))) {
			return nil, ErrInvalid.Reason(at+".selection.channels", i18n.Msg(i18n.ReasonsChannelOnce, nil), nil)
		}
		if err := m.checkTriggerFilter(ctx, s, t, at+".filter"); err != nil {
			return nil, err
		}
		// The storage key and the API both identify one Trigger per action.
		t.Kind = ""
		if previous := slices.IndexFunc(out, func(other eventmatcher.Matcher) bool { return other.Action == t.Action }); previous >= 0 {
			if !jsonvalue.Same(out[previous], t) {
				return nil, ErrInvalid.Reason(at+".selection.action", i18n.Msg(i18n.ReasonsActionOnce, nil), nil)
			}
			continue
		}
		out = append(out, t)
	}
	if err := validation.MinItems(fieldname.TriggerEvents, len(out), rulebounds.TriggerEventsMinItems); err != nil {
		return nil, err
	}
	return out, nil
}

func (m *Module) checkTriggerFilter(ctx context.Context, s *ent.Scoped, t eventmatcher.Matcher, at string) error {
	if t.Filter == nil {
		return nil
	}
	if t.Filter.Size() > MaxConditionNodes {
		return ErrInvalid.Reason(at, i18n.Msg(i18n.ReasonsFilterMax, map[string]any{i18n.ArgCount: MaxConditionNodes}), nil)
	}
	_, err := condition.CompileSelectedEventFilter(t.Action, t.Channels, *t.Filter)
	if fields, ok := errors.AsType[*validation.FieldsError](err); ok {
		return errors.Join(fields.Under(at), ErrInvalid)
	}
	if err != nil {
		return ErrInvalid.Reason(at, validation.TextOf(err), nil)
	}
	unknown, err := m.senders.Unknown(ctx, s, condition.FilterSenders(*t.Filter))
	if err != nil {
		return err
	}
	if unknown != nil {
		return ErrInvalid.Reason(at, unknown.Missing(), nil)
	}
	named := condition.NamedDefinitions(t.Action, *t.Filter)
	for _, tag := range named.Tags {
		ok, err := m.tagCatalogue.Stored(ctx, s, tag)
		if err != nil {
			return err
		}
		if !ok {
			return ErrInvalid.Reason(at, i18n.Msg(i18n.ReasonsNoTag, map[string]any{i18n.ArgName: tag}), nil)
		}
	}
	for _, key := range named.CustomFields {
		ok, err := m.tags.HasCustomField(ctx, s, key)
		if err != nil {
			return err
		}
		if !ok {
			return ErrInvalid.Reason(at, i18n.Msg(i18n.ReasonsNoRuleCustomField, map[string]any{i18n.ArgName: key}), nil)
		}
	}
	for _, form := range named.Forms {
		id, err := strconv.ParseInt(form, 10, 64)
		if err != nil || id <= 0 || strconv.FormatInt(id, 10) != form {
			return ErrInvalid.Reason(at, i18n.Msg(i18n.ReasonsFormId, nil), nil)
		}
		ok, err := s.OnsiteForm().Query().Where(onsiteform.ID(id)).Exist(ctx)
		if err != nil {
			return err
		}
		if !ok {
			return ErrInvalid.Reason(at, i18n.Msg(i18n.ReasonsNoForm, map[string]any{i18n.ArgName: form}), nil)
		}
	}
	return nil
}

// Fires tells whether the published event p fires the Workspace's Rules: an Event orchestration
// reacts to (reactions.Reactive), except one a Rule's Action published (its envelope carries
// CausedBy): Rules never chain (ADR 0054); and one a write through an Agent connection without
// mcp:send published (its envelope carries SendLocked), which starts nothing that sends (ADR 0132);
// and only an occurrence the Rule policy permits (PermitsOccurrence).
func Fires(p events.Published) bool {
	return p.Envelope.CausedBy == "" && !p.Envelope.SendLocked && reactions.Reactive(p) &&
		PermitsOccurrence(p.Projection.Action, p.Projection.Properties) &&
		(!systemevent.IsInstanceActivity(p.Projection.Action) || p.FromInstance())
}

// PermitsOccurrence gates the consumer and the stored occurrence check by the same Rule policy.
func PermitsOccurrence(action string, properties map[string]any) bool {
	if reactions.NonreactiveOutcome(action, properties) {
		return false
	}
	if policy, ok := systemevent.ForAction(action); ok {
		if policy.Uses != nil {
			return policy.Allows(systemevent.UseRule, nil)
		}
		channel := systemevent.ChannelOf(action, properties["channel"])
		return channel != "" && policy.Allows(systemevent.UseRule, []channels.Channel{channel})
	}
	return systemevent.IsInstanceActivity(action) || !systemevent.ReservedAction(action)
}

// triggerMatch is whether an Event is a Trigger event of one Rule version: err is a filter that does
// not compile, for which matched means nothing.
type triggerMatch struct {
	matched bool
	err     error
}

// matchTriggers reports, for each of versions in their order, whether ev is one of its Trigger events.
// The filters run on the stored Event in one statement, whatever the number of versions.
func matchTriggers(ctx context.Context, s *ent.Scoped, versions []*ent.RuleVersion, ev Event) ([]triggerMatch, error) {
	out := make([]triggerMatch, len(versions))
	var filters []predicate.Event
	var at []int
	for i, v := range versions {
		matched, filter, err := triggerOn(v, ev)
		out[i] = triggerMatch{matched: matched, err: err}
		if filter != nil {
			filters, at = append(filters, filter), append(at, i)
		}
	}
	passed, err := events.MatchEach(ctx, s, event.ID(ev.RowID), filters)
	if err != nil {
		return nil, err
	}
	for k, i := range at {
		out[i].matched = passed[k]
	}
	return out, nil
}

// triggerOn reports whether ev is a Trigger event of v by its action and Channel. filter is the
// Trigger's own, which the stored Event decides; nil when there is none to run.
func triggerOn(v *ent.RuleVersion, ev Event) (matched bool, filter predicate.Event, err error) {
	if !PermitsOccurrence(ev.Action, ev.Properties) {
		return false, nil, nil
	}
	for _, t := range TriggerMatchers(v) {
		if t.Action != ev.Action || !t.Selection().Valid(systemevent.UseRule) {
			continue
		}
		if len(t.Channels) > 0 && !slices.Contains(t.Channels, systemevent.ChannelOf(ev.Action, ev.Properties["channel"])) {
			continue
		}
		if t.Filter == nil {
			return true, nil, nil
		}
		path, err := condition.CompileSelectedEventFilter(t.Action, t.Channels, *t.Filter)
		if err != nil {
			return false, nil, err
		}
		return false, path.Holds(event.FieldProperties), nil
	}
	return false, nil, nil
}

func checkTriggerProperties(g conditiontree.Rule, triggers []eventmatcher.Matcher) error {
	for i := range triggers {
		t := &triggers[i]
		err := condition.CheckRuleTriggerProperties(g, t.Action, t.Channels)
		if fields, ok := errors.AsType[*validation.FieldsError](err); ok {
			return errors.Join(fields.Under(fieldname.Condition), ErrInvalid)
		}
		if err != nil {
			return err
		}
	}
	return nil
}
