package removalcheck_test

import (
	"errors"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/customfield"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/removalcheck"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// A Custom field a Rule's Set field names (ADR 0125), in a live version or a draft, is in Definition
// use: a retype to any type is refused naming the Rule, since its write would stop meeting the
// field's type. A field no Rule sets is not held.
func TestACustomFieldARulesSetFieldNamesIsRefusedAnyRetypeNamingTheRule(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.DefinitionsID)
	// test writes: the kept Rule whose draft sets the field, made through the module that owns it
	r, err := testhelper.Module[*rules.Module](env).Create(t.Context(), s, rules.CreateInput{
		Name: "Sets the tier", TriggerEvents: []string{"x"},
		Actions: []ruleaction.Action{{Type: ruleaction.SetField, Field: fixtures.CustomFieldDefinitionsTierKey, Value: ruleaction.Value{Kind: ruleaction.Clear}}},
	})
	require.NoError(t, err)
	retype := func(key string, to customfield.Type) error {
		return underLock(t, env, fixtures.DefinitionsID, func(l *ent.WorkspaceLocked) error {
			return testhelper.Module[*removalcheck.Module](env).CustomFieldRetype(t.Context(), l, key, to)
		})
	}

	// The Workspace's other definitions hold these fields too: only the Rules are the point here.
	rulesNamed := func(err error) []liveuse.User {
		used, ok := errors.AsType[*liveuse.Error](err)
		if !ok {
			return nil
		}
		return lo.Filter(used.Users, func(u liveuse.User, _ int) bool { return u.Kind == liveuse.Rule })
	}

	for _, to := range []customfield.Type{customfield.TypeNumber, customfield.TypeString, customfield.TypeDatetime} {
		assert.Equal(t, []liveuse.User{{Kind: liveuse.Rule, ID: r.ID, Name: "Sets the tier"}}, rulesNamed(retype(fixtures.CustomFieldDefinitionsTierKey, to)), "to %s", to)
	}
	assert.Empty(t, rulesNamed(retype(fixtures.CustomFieldDefinitionsPlanKey, customfield.TypeNumber)), "a field no Rule sets")
}
