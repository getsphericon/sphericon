package removalcheck_test

import (
	"errors"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/removalcheck"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
)

// A Custom field a Rule's Set field names (ADR 0125), in a live version or a draft (RuleDefinitionsSetsField holds a draft), is in Definition
// use: a retype to any type is refused naming the Rule, since its write would stop meeting the
// field's type. A field no Rule sets is not held.
func TestACustomFieldARulesSetFieldNamesIsRefusedAnyRetypeNamingTheRule(t *testing.T) {
	env := testhelper.Setup(t)
	retype := func(key string, to customfieldtype.Type) error {
		return underLock(t, env, fixtures.DefinitionsID, func(l *scoped.WorkspaceLocked) error {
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

	for _, to := range []customfieldtype.Type{customfieldtype.Number, customfieldtype.String, customfieldtype.Datetime} {
		assert.Equal(t, []liveuse.User{{Kind: liveuse.Rule, ID: fixtures.RuleDefinitionsSetsFieldID, Name: fixtures.RuleDefinitionsSetsFieldName}}, rulesNamed(retype(fixtures.CustomFieldDefinitionsSetByDefinitionsKey, to)), "to %s", to)
	}
	assert.Empty(t, rulesNamed(retype(fixtures.CustomFieldDefinitionsPlanKey, customfieldtype.Number)), "a field no Rule sets")
}
