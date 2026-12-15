package removalcheck_test

import (
	"errors"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/customfield"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/removalcheck"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// A Custom field an Automation's Set field step names (ADR 0125), in its live version or its draft,
// is in Definition use: a retype to any type is refused naming the Automation, since its write would
// stop meeting the field's type. A field no Automation sets is not held.
func TestACustomFieldAnAutomationsSetFieldStepNamesIsRefusedAnyRetypeNamingTheAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.DefinitionsID)
	// test writes: the kept Automation whose draft sets the field, made through the module that owns it
	a, err := testhelper.Module[*automations.Module](env).Create(t.Context(), s, automations.CreateInput{
		Name: "Sets the tier", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: "x"}},
		Steps: new(automationstep.Root(automationstep.New(automationstep.SetField{
			Field: fixtures.CustomFieldDefinitionsTierKey, Value: ruleaction.Value{Kind: ruleaction.Clear}}))),
	})
	require.NoError(t, err)
	retype := func(key string, to customfield.Type) error {
		return underLock(t, env, fixtures.DefinitionsID, func(l *ent.WorkspaceLocked) error {
			return testhelper.Module[*removalcheck.Module](env).CustomFieldRetype(t.Context(), l, key, to)
		})
	}
	// The Workspace's other definitions hold these fields too: only this Automation is the point here.
	named := func(err error) []liveuse.User {
		used, ok := errors.AsType[*liveuse.Error](err)
		if !ok {
			return nil
		}
		return lo.Filter(used.Users, func(u liveuse.User, _ int) bool { return u.Kind == liveuse.Automation && u.ID == a.ID })
	}

	for _, to := range []customfield.Type{customfield.TypeNumber, customfield.TypeString, customfield.TypeDatetime} {
		assert.Equal(t, []liveuse.User{{Kind: liveuse.Automation, ID: a.ID, Name: "Sets the tier"}}, named(retype(fixtures.CustomFieldDefinitionsTierKey, to)), "to %s", to)
	}
	assert.Empty(t, named(retype(fixtures.CustomFieldDefinitionsPlanKey, customfield.TypeNumber)), "a field no Automation sets")
}
