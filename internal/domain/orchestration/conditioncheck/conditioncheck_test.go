package conditioncheck_test

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/conditioncheck"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

const vipTag = `{"kind":"tag","name":"vip","operator":"has"}`

// group is the and-group of entries, each written as JSON.
func group(t *testing.T, entries ...string) conditiontree.Group {
	t.Helper()
	var g conditiontree.Group
	doc := testhelper.GroupOf(t, conditiontree.And, entries...)
	require.NoError(t, json.Unmarshal([]byte(doc), &g))
	return g
}

// propertyIs is a filter's test that the property key is value.
func propertyIs(t *testing.T, key, value string) string {
	t.Helper()
	return testhelper.JSONOf(t, &siteapi.FilterPropertyLeafInput{
		Kind: siteapi.FilterPropertyLeafInputKindProperty, Key: key,
		Test: siteapi.EventPropertyTestInput{OneOf: siteapi.NewTextTestInputEventPropertyTestInputSum(siteapi.TextTestInput{
			Kind: siteapi.TextTestInputKindText, Operator: siteapi.TextOperatorEq, Value: value,
		})},
	})
}

// sentBy is a filter's test of what sent the message.
func sentBy(t *testing.T, sender siteapi.MessageSender, id int) string {
	t.Helper()
	return testhelper.JSONOf(t, &siteapi.SentByLeafInput{Kind: siteapi.SentByLeafInputKindSentBy, Sender: sender, ID: siteapi.EntityID(strconv.Itoa(id))})
}

// counting is an event test of the System action on channels that pass the filter's one test.
func counting(t *testing.T, action siteapi.CountSystemEventAction, test string, channels ...siteapi.ChannelStateChannel) string {
	t.Helper()
	return testhelper.JSONOf(t, &siteapi.EventLeafInput{
		Kind: siteapi.EventLeafInputKindEvent,
		Selection: siteapi.EventCountSelectionInput{OneOf: siteapi.NewCountSystemEventSelectionInputEventCountSelectionInputSum(siteapi.CountSystemEventSelectionInput{
			Kind: siteapi.CountSystemEventSelectionInputKindSystem, Action: action, Channels: channels,
		})},
		Operator: siteapi.EventCountOperatorAtLeast, Times: 1,
		Filter: siteapi.NewOptEventFilterInput(testhelper.ConditionInput[siteapi.EventFilterInput](t, testhelper.GroupOf(t, conditiontree.And, test))),
	})
}

// places are the checks of the Condition of every place, over one tree.
func places(m *conditioncheck.Module) map[string]func(*testing.T, *scoped.Scoped, conditiontree.Group) (*condition.RefusalError, error) {
	return map[string]func(*testing.T, *scoped.Scoped, conditiontree.Group) (*condition.RefusalError, error){
		"a Segment": func(t *testing.T, s *scoped.Scoped, g conditiontree.Group) (*condition.RefusalError, error) {
			t.Helper()
			return m.Segment(t.Context(), s, conditiontree.Segment{Group: g})
		},
		"a Rule": func(t *testing.T, s *scoped.Scoped, g conditiontree.Group) (*condition.RefusalError, error) {
			t.Helper()
			return m.Rule(t.Context(), s, conditiontree.Rule{Group: g})
		},
		"a Branch path": func(t *testing.T, s *scoped.Scoped, g conditiontree.Group) (*condition.RefusalError, error) {
			t.Helper()
			return m.Branch(t.Context(), s, conditiontree.Branch{Group: g})
		},
		"a Wait for event": func(t *testing.T, s *scoped.Scoped, g conditiontree.Group) (*condition.RefusalError, error) {
			t.Helper()
			return m.WaitForEvent(t.Context(), s, conditiontree.WaitForEvent{Group: g})
		},
	}
}

// What an event test's filter names is looked for alike in every place, and the refusal stands at the
// test that names it.
func TestAConditionIsRefusedAtTheTestThatNamesWhatTheWorkspaceLacks(t *testing.T) {
	env := testhelper.Setup(t)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	for place, check := range places(conditioncheck.New(testhelper.Module[*condition.Module](env))) {
		for name, c := range map[string]struct {
			leaf, why string
			reference bool
		}{
			"a Tag":           {counting(t, siteapi.CountSystemEventAction(systemevent.ContactTagged), propertyIs(t, "tag", "no-such-tag")), `the filter names an unknown Tag "no-such-tag"`, false},
			"a Custom field":  {counting(t, siteapi.CountSystemEventAction(systemevent.ContactFieldChanged), propertyIs(t, "customFieldKey", "no_such_field")), `unknown custom field "no_such_field"`, false},
			"a Broadcast":     {counting(t, siteapi.CountSystemEventAction(systemevent.MessageClicked), sentBy(t, siteapi.MessageSenderBroadcast, 999999), "email"), "the Workspace has no broadcast 999999", true},
			"an Automation":   {counting(t, siteapi.CountSystemEventAction(systemevent.MessageClicked), sentBy(t, siteapi.MessageSenderAutomation, 999999), "email"), "the Workspace has no automation 999999", true},
			"an On-site form": {counting(t, siteapi.CountSystemEventAction(systemevent.OnsiteFormSubmitted), propertyIs(t, "formId", "999999")), "the Workspace has no On-site form 999999", true},
			"a form of no id": {counting(t, siteapi.CountSystemEventAction(systemevent.OnsiteFormSubmitted), propertyIs(t, "formId", "newsletter")), "formId must be the id of an On-site form in this Workspace", false},
			"another's form":  {counting(t, siteapi.CountSystemEventAction(systemevent.OnsiteFormSubmitted), propertyIs(t, "formId", strconv.Itoa(fixtures.OnsiteFormGlobexID))), fmt.Sprintf("the Workspace has no On-site form %d", fixtures.OnsiteFormGlobexID), true},
		} {
			t.Run(place+" names "+name, func(t *testing.T) {
				refused, err := check(t, acme, group(t, vipTag, c.leaf))

				require.NoError(t, err)
				require.NotNil(t, refused)
				assert.Equal(t, "entries[1].filter.entries[0]", refused.At())
				assert.Equal(t, c.reference, refused.UnknownReference)
				require.EqualError(t, refused, "entry 1: filter: entry 0: "+c.why)
			})
		}
	}
}

// An archived On-site form keeps its row and its submissions, so a test that names it still matches
// them.
func TestAnArchivedFormIsTheWorkspaces(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.InRazedAllID)
	m := conditioncheck.New(testhelper.Module[*condition.Module](env))
	named := propertyIs(t, "formId", strconv.Itoa(fixtures.OnsiteFormInRazedAllID))

	inCondition, conditionErr := m.Rule(t.Context(), s, conditiontree.Rule{Group: group(t, counting(t, siteapi.CountSystemEventAction(systemevent.OnsiteFormSubmitted), named))})
	inMatcher, matcherErr := m.Matcher(t.Context(), s, eventmatcher.Matcher{Action: systemevent.OnsiteFormSubmitted, Filter: &conditiontree.EventFilter{Group: group(t, named)}})

	require.NoError(t, conditionErr)
	require.NoError(t, matcherErr)
	assert.Nil(t, inCondition)
	assert.Nil(t, inMatcher)
}

// One bound holds for the Condition of every place and for a matcher's filter: the group itself
// counts, so the most tests one group holds is one less.
func TestAConditionAndAFilterHoldAtMostTheBoundOfGroupsAndTests(t *testing.T) {
	env := testhelper.Setup(t)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	of := func(entry string, n int) conditiontree.Group {
		return group(t, strings.Split(strings.TrimSuffix(strings.Repeat(entry+"\n", n), "\n"), "\n")...)
	}
	for place, check := range places(conditioncheck.New(testhelper.Module[*condition.Module](env))) {
		t.Run(place, func(t *testing.T) {
			fits, fitsErr := check(t, acme, of(vipTag, 99))
			over, overErr := check(t, acme, of(vipTag, 100))

			require.NoError(t, fitsErr)
			require.NoError(t, overErr)
			assert.Nil(t, fits)
			require.NotNil(t, over)
			assert.Empty(t, over.At())
			require.EqualError(t, over, "a Condition has at most 100 groups and tests, this one has 101")
		})
	}
	paid := propertyIs(t, "status", "paid")

	fits := conditioncheck.Shape(eventmatcher.Matcher{Action: "order.completed", Filter: &conditiontree.EventFilter{Group: of(paid, 99)}}, systemevent.UseGoal)
	over := conditioncheck.Shape(eventmatcher.Matcher{Action: "order.completed", Filter: &conditiontree.EventFilter{Group: of(paid, 100)}}, systemevent.UseGoal)

	assert.Nil(t, fits)
	require.NotNil(t, over)
	assert.Equal(t, "filter", over.At())
	require.EqualError(t, over, "filter: a filter has at most 100 groups and tests, this one has 101")
}
