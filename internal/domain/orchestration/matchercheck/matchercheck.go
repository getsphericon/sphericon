// Package matchercheck is the check of an Event matcher a person saves (ADR 0133): that its
// selection is legal for its use, that its filter compiles and is not too big, and that the filter
// names only what the Workspace has. An Automation's Event matchers and a Result of the Results list
// (ADR 0404) are checked by it, each refusing in its own words.
package matchercheck

import (
	"context"
	"errors"
	"slices"
	"strconv"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/onsiteform"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/tags"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/messagesenders"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/jsonvalue"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Field is the name of the request field of a Selection that a refusal names.
func Field(f eventmatcher.Field) string {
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

// Same compares the action, exit scope and filter of two matchers by value (ADR 0169): a save that
// gives the stored matcher again changes nothing.
func Same(a, b eventmatcher.Matcher) bool {
	return a.Action == b.Action && slices.Equal(a.Channels, b.Channels) && a.CoversAutomationEmail == b.CoversAutomationEmail && jsonvalue.Same(a.Filter, b.Filter)
}

// Compile compiles the matcher's property filter for its action and Channels.
func Compile(m eventmatcher.Matcher, filter conditiontree.EventFilter) (condition.Path, error) {
	return condition.CompileSelectedEventFilter(m.Action, m.Channels, filter)
}

// Shape refuses a matcher whose selection is not legal for use, or whose filter does not compile or
// is too big. The refusal, worded by refusal, is at the request field at (`trigger`, `goalEvent`,
// `matcher`). It reads nothing of the Workspace.
func Shape(m eventmatcher.Matcher, use systemevent.Use, at string, refusal *validation.RefusalError) error {
	if wrong := m.Selection().Check(use); wrong != nil {
		return refusal.Reason(validation.Nested(validation.Nested(at, fieldname.Selection), Field(wrong.Field)), validation.SelectionReason(wrong), nil)
	}
	if m.Filter == nil {
		return nil
	}
	at = validation.Nested(at, fieldname.Filter)
	if size := m.Filter.Size(); size > rules.MaxConditionNodes {
		return refusal.Reason(at, i18n.Msg(i18n.ReasonsFilterTooBig, map[string]any{i18n.ArgCount: rules.MaxConditionNodes, "Got": size}), nil)
	}
	_, err := Compile(m, *m.Filter)
	if fields, ok := errors.AsType[*validation.FieldsError](err); ok {
		return errors.Join(fields.Under(at), refusal)
	}
	if err != nil {
		return refusal.Reason(at, i18n.Msg(i18n.ReasonsFilter, map[string]any{i18n.ArgWhy: validation.TextOf(err)}), nil)
	}
	return nil
}

// Names checks what a matcher's filter names against the Workspace.
type Names struct {
	people  *contacts.Module
	tags    *tags.Module
	senders *messagesenders.Module
}

// NewNames builds the check over the Custom field catalogue of people; the Tags, the senders and
// the forms are read in the scope each question is given.
func NewNames(people *contacts.Module) *Names {
	return &Names{people: people, tags: tags.New(), senders: messagesenders.New()}
}

// CheckInput words what Names.Check refuses.
type CheckInput struct {
	// UnknownSender refuses a filter that names a sender the Workspace does not have, its message
	// after At, where the matcher stands (nil for none of the Steps).
	UnknownSender *validation.RefusalError
	At            i18n.Text
	// Refusal words any other name the Workspace lacks.
	Refusal func(why i18n.Text) error
}

// Check refuses, with the refusal it words, an Event matcher whose filter names a Tag, a Custom
// field or an On-site form the Workspace lacks (condition.NamedDefinitions, ADR 0133): such a filter
// would never match. A Tag is named as the Event carries it, by its stored name, so another spelling
// of it is refused too. A filter that names a Broadcast or an Automation the Workspace does not have,
// archived ones being its own (messagesenders), is in.UnknownSender (ADR 0153).
func (n *Names) Check(ctx context.Context, s *ent.Scoped, matcher eventmatcher.Matcher, in CheckInput) error {
	if matcher.Filter == nil {
		return nil
	}
	unknown, err := n.senders.Unknown(ctx, s, condition.FilterSenders(*matcher.Filter))
	if err != nil {
		return err
	}
	if unknown != nil {
		at := in.At
		if at == nil {
			at = i18n.Raw("")
		}
		return in.UnknownSender.With(i18n.Concat(at, i18n.Msg(i18n.ReasonsFilter, map[string]any{i18n.ArgWhy: unknown.Missing()})))
	}
	named := condition.NamedDefinitions(matcher.Action, *matcher.Filter)
	for _, name := range named.Tags {
		ok, err := n.tags.Stored(ctx, s, name)
		if err != nil {
			return err
		}
		if !ok {
			return in.Refusal(i18n.Msg(i18n.ReasonsFilterNamesTag, map[string]any{i18n.ArgName: name}))
		}
	}
	for _, key := range named.CustomFields {
		ok, err := n.people.HasCustomField(ctx, s, key)
		if err != nil {
			return err
		}
		if !ok {
			return in.Refusal(i18n.Msg(i18n.ReasonsFilterNamesCustomField, map[string]any{i18n.ArgName: key}))
		}
	}
	for _, form := range named.Forms {
		id, err := strconv.ParseInt(form, 10, 64)
		if err != nil || id <= 0 || strconv.FormatInt(id, 10) != form {
			return in.Refusal(i18n.Msg(i18n.ReasonsFormId, nil))
		}
		ok, err := s.OnsiteForm().Query().Where(onsiteform.ID(id)).Exist(ctx)
		if err != nil {
			return err
		}
		if !ok {
			return in.Refusal(i18n.Msg(i18n.ReasonsFilterNamesForm, map[string]any{i18n.ArgName: form}))
		}
	}
	return nil
}
