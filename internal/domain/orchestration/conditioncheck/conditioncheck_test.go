package conditioncheck_test

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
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
	require.NoError(t, json.Unmarshal([]byte(`{"kind":"group","combinator":"and","entries":[`+strings.Join(entries, ",")+`]}`), &g))
	return g
}

// propertyIs is a filter's test that the property key is value.
func propertyIs(key, value string) string {
	return fmt.Sprintf(`{"kind":"property","key":%q,"test":{"kind":"text","operator":"eq","value":%q}}`, key, value)
}

// sentBy is a filter's test of what sent the message.
func sentBy(sender string, id int) string {
	return fmt.Sprintf(`{"kind":"sentBy","sender":%q,"id":"%d"}`, sender, id)
}

// counting is an event test of the System action on channels (a JSON list) that pass the filter's one
// test.
func counting(action, channels, test string) string {
	return `{"kind":"event","selection":{"kind":"system","action":"` + action + `","channels":` + channels + `},"operator":"atLeast","times":1,
		"filter":{"kind":"group","combinator":"and","entries":[` + test + `]}}`
}

// places are the checks of the Condition of every place, over one tree.
func places(m *conditioncheck.Module) map[string]func(*testing.T, *ent.Scoped, conditiontree.Group) (*condition.RefusalError, error) {
	return map[string]func(*testing.T, *ent.Scoped, conditiontree.Group) (*condition.RefusalError, error){
		"a Segment": func(t *testing.T, s *ent.Scoped, g conditiontree.Group) (*condition.RefusalError, error) {
			t.Helper()
			return m.Segment(t.Context(), s, conditiontree.Segment{Group: g})
		},
		"a Rule": func(t *testing.T, s *ent.Scoped, g conditiontree.Group) (*condition.RefusalError, error) {
			t.Helper()
			return m.Rule(t.Context(), s, conditiontree.Rule{Group: g})
		},
		"a Branch path": func(t *testing.T, s *ent.Scoped, g conditiontree.Group) (*condition.RefusalError, error) {
			t.Helper()
			return m.Branch(t.Context(), s, conditiontree.Branch{Group: g})
		},
		"a Wait for event": func(t *testing.T, s *ent.Scoped, g conditiontree.Group) (*condition.RefusalError, error) {
			t.Helper()
			return m.WaitForEvent(t.Context(), s, conditiontree.WaitForEvent{Group: g})
		},
	}
}

// What an event test's filter names is looked for alike in every place, and the refusal stands at the
// test that names it.
func TestAConditionIsRefusedAtTheTestThatNamesWhatTheWorkspaceLacks(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)
	for place, check := range places(conditioncheck.New(testhelper.Module[*condition.Module](env))) {
		for name, c := range map[string]struct {
			leaf, why string
			reference bool
		}{
			"a Tag":           {counting(systemevent.ContactTagged, `[]`, propertyIs("tag", "no-such-tag")), `the filter names an unknown Tag "no-such-tag"`, false},
			"a Custom field":  {counting(systemevent.ContactFieldChanged, `[]`, propertyIs("customFieldKey", "no_such_field")), `unknown custom field "no_such_field"`, false},
			"a Broadcast":     {counting(systemevent.MessageClicked, `["email"]`, sentBy("broadcast", 999999)), "the Workspace has no broadcast 999999", true},
			"an Automation":   {counting(systemevent.MessageClicked, `["email"]`, sentBy("automation", 999999)), "the Workspace has no automation 999999", true},
			"an On-site form": {counting(systemevent.OnsiteFormSubmitted, `[]`, propertyIs("formId", "999999")), "the Workspace has no On-site form 999999", true},
			"a form of no id": {counting(systemevent.OnsiteFormSubmitted, `[]`, propertyIs("formId", "newsletter")), "formId must be the id of an On-site form in this Workspace", false},
			"another's form":  {counting(systemevent.OnsiteFormSubmitted, `[]`, propertyIs("formId", strconv.Itoa(fixtures.OnsiteFormGlobexID))), fmt.Sprintf("the Workspace has no On-site form %d", fixtures.OnsiteFormGlobexID), true},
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
	s := env.DB.Scoped(fixtures.InRazedAllID)
	m := conditioncheck.New(testhelper.Module[*condition.Module](env))
	named := propertyIs("formId", strconv.Itoa(fixtures.OnsiteFormInRazedAllID))

	inCondition, conditionErr := m.Rule(t.Context(), s, conditiontree.Rule{Group: group(t, counting(systemevent.OnsiteFormSubmitted, `[]`, named))})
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
	acme := env.DB.Scoped(fixtures.AcmeID)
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
	paid := propertyIs("status", "paid")

	fits := conditioncheck.Shape(eventmatcher.Matcher{Action: "order.completed", Filter: &conditiontree.EventFilter{Group: of(paid, 99)}}, systemevent.UseGoal)
	over := conditioncheck.Shape(eventmatcher.Matcher{Action: "order.completed", Filter: &conditiontree.EventFilter{Group: of(paid, 100)}}, systemevent.UseGoal)

	assert.Nil(t, fits)
	require.NotNil(t, over)
	assert.Equal(t, "filter", over.At())
	require.EqualError(t, over, "filter: a filter has at most 100 groups and tests, this one has 101")
}
