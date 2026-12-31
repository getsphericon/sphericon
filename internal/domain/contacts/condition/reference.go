package condition

import (
	"strconv"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// ReferenceKind is what a test may name by its id above this module, whose tables conditioncheck
// reads.
type ReferenceKind string

// The kinds of Reference.
const (
	ReferenceBroadcast  ReferenceKind = "broadcast"
	ReferenceAutomation ReferenceKind = "automation"
	ReferenceForm       ReferenceKind = "form"
)

// Reference is a Broadcast, an Automation or an On-site form a test of an Event filter names by its
// id: the sender of a sent-by test (ADR 0153), and the form of onsite_form.submitted.
type Reference struct {
	Kind ReferenceKind
	ID   int64
	at   position
}

// Unknown is the refusal of the test that names r, which the Workspace does not have.
func (r Reference) Unknown() *RefusalError {
	refusal := r.at.refuse(i18n.Msg(r.unknownText(), map[string]any{"ID": r.ID}))
	refusal.UnknownReference = true
	return refusal
}

func (r Reference) unknownText() i18n.ID {
	switch r.Kind {
	case ReferenceBroadcast:
		return i18n.ReasonsNoBroadcast
	case ReferenceAutomation:
		return i18n.ReasonsNoAutomation
	case ReferenceForm:
		return i18n.ReasonsNoForm
	}
	return i18n.ID{}
}

// References is what the event leaves of a Condition name, at any depth, in the tree's order. It
// reads the tree of every place. A Condition that does not decode names nothing: its save is refused
// for that first.
func References(g conditiontree.Group) []Reference {
	tree, err := decode(g, everyPlace)
	if err != nil {
		return nil
	}
	return referencesOf(tree, position{})
}

// FilterReferences is References for the filter of an Event matcher.
func FilterReferences(m eventmatcher.Matcher) []Reference {
	if m.Filter == nil {
		return nil
	}
	tree, err := decodeFilter(m.Filter.Group)
	if err != nil {
		return nil
	}
	return filterReferencesOf(m.Action, tree, inFilter)
}

func referencesOf(g group, from position) []Reference {
	var out []Reference
	for i, n := range g.entries {
		at := from.then(atEntry(i))
		switch n := n.(type) {
		case group:
			out = append(out, referencesOf(n, at)...)
		case eventCountLeaf:
			if n.path != nil {
				out = append(out, filterReferencesOf(n.action, n.path.tree, at.then(inFilter))...)
			}
		case attributeLeaf, birthdayLeaf, tagLeaf, customFieldLeaf, propertyLeaf, stepMessageLeaf, channelStateLeaf, engagementTrackingLeaf, sourceLeaf, orderCountLeaf, orderRevenueLeaf, orderLastLeaf:
		}
	}
	return out
}

func filterReferencesOf(action string, tree filterGroup, from position) []Reference {
	var out []Reference
	for at, n := range tree.leaves(from) {
		if l, ok := n.(sentByLeaf); ok {
			out = append(out, Reference{Kind: l.kind(), ID: l.id, at: at})
		}
	}
	if action != systemevent.OnsiteFormSubmitted {
		return out
	}
	for _, t := range testsNaming(tree, formProperty) {
		if id, ok := formID(t.name); ok {
			out = append(out, Reference{Kind: ReferenceForm, ID: id, at: from.then(t.at)})
		}
	}
	return out
}

// kind is the kind of Reference the sender is.
func (l sentByLeaf) kind() ReferenceKind {
	switch l.sender {
	case conditiontree.SenderBroadcast:
		return ReferenceBroadcast
	case conditiontree.SenderAutomation:
		return ReferenceAutomation
	}
	return ""
}

// checkFormIDs refuses a filter of the submissions of On-site forms that names a form by what is no
// id as the Event carries it: it would never match.
func checkFormIDs(action string, tree filterGroup) error {
	if action != systemevent.OnsiteFormSubmitted {
		return nil
	}
	for _, t := range testsNaming(tree, formProperty) {
		if _, ok := formID(t.name); !ok {
			return t.at.refuse(i18n.Msg(i18n.ReasonsFormId, nil))
		}
	}
	return nil
}

// formID reads the id of an On-site form as the Event carries it, a decimal string.
func formID(raw string) (int64, bool) {
	id, err := strconv.ParseInt(raw, 10, 64)
	return id, err == nil && id > 0 && strconv.FormatInt(id, 10) == raw
}

// namingTest is an eq or neq test of a property that holds a definition's name.
type namingTest struct {
	name string
	at   position
}

// testsNaming is the eq and neq tests of the property key, at any depth, in the tree's order: each
// names what its value says. A contains or beginsWith test names a pattern, not a definition.
func testsNaming(tree filterGroup, key string) []namingTest {
	var out []namingTest
	for at, n := range tree.leaves(position{}) {
		l, ok := n.(filterLeaf)
		if !ok || l.key != key {
			continue
		}
		if t, ok := l.test.(textTest); ok && (t.op == conditiontree.TextEq || t.op == conditiontree.TextNeq) {
			out = append(out, namingTest{name: t.value, at: at})
		}
	}
	return out
}
