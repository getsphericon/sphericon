package removalcheck_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/removalcheck"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
)

// A Tag a Branch's Condition tests, in a live version or a draft, is in Definition use: its
// removal is refused, naming the Automations.
func TestATagABranchConditionTestsIsRefusedNamingTheAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	refused := underLock(t, env, fixtures.DefinitionsID, func(s *scoped.WorkspaceLocked) error {
		return testhelper.Module[*removalcheck.Module](env).Tag(t.Context(), s, fixtures.TagDefinitionsBranchName)
	})

	assert.Equal(t, &liveuse.Error{What: liveuse.SubjectTag, Users: []liveuse.User{
		{Kind: liveuse.Automation, ID: fixtures.AutomationDefinitionsBranchOnTagID, Name: fixtures.AutomationDefinitionsBranchOnTagName},
		{Kind: liveuse.Automation, ID: fixtures.AutomationDefinitionsDraftBranchOnTagID, Name: fixtures.AutomationDefinitionsDraftBranchOnTagName},
	}}, refused)
}

// A Custom field a Branch's Condition tests is held against a retype as a Rule's Condition holds
// it: a retype to a type that does not take the test is refused, naming the Automation, and one
// that takes it is not.
func TestACustomFieldABranchConditionTestsHoldsItsTypeAsARulesDoes(t *testing.T) {
	env := testhelper.Setup(t)

	toNumber := underLock(t, env, fixtures.DefinitionsID, func(s *scoped.WorkspaceLocked) error {
		return testhelper.Module[*removalcheck.Module](env).CustomFieldRetype(t.Context(), s, fixtures.CustomFieldDefinitionsPlanKey, customfieldtype.Datetime)
	})
	toText := underLock(t, env, fixtures.DefinitionsID, func(s *scoped.WorkspaceLocked) error {
		return testhelper.Module[*removalcheck.Module](env).CustomFieldRetype(t.Context(), s, fixtures.CustomFieldDefinitionsPlanKey, customfieldtype.String)
	})

	holder := liveuse.User{Kind: liveuse.Automation, ID: fixtures.AutomationDefinitionsBranchOnPlanID, Name: fixtures.AutomationDefinitionsBranchOnPlanName}
	assert.Contains(t, usersOf(toNumber), holder)
	assert.NotContains(t, usersOf(toText), holder, "a text test still compiles on a text field")
}

// A Custom field a Branch's event test names in its filter, the `customFieldKey` of contact.field_changed
// (ADR 0153), is held against any retype, even to a type every test of it takes.
func TestACustomFieldABranchsEventFilterNamesHoldsItAgainstAnyRetype(t *testing.T) {
	env := testhelper.Setup(t)
	toText := underLock(t, env, fixtures.DefinitionsID, func(s *scoped.WorkspaceLocked) error {
		return testhelper.Module[*removalcheck.Module](env).CustomFieldRetype(t.Context(), s, fixtures.CustomFieldDefinitionsTierKey, customfieldtype.String)
	})

	assert.Contains(t, usersOf(toText), liveuse.User{Kind: liveuse.Automation, ID: fixtures.AutomationDefinitionsBranchOnTierChangeID, Name: fixtures.AutomationDefinitionsBranchOnTierChangeName})
}

// usersOf is who a refusal names; none for no refusal.
func usersOf(err error) []liveuse.User {
	refused, _ := errors.AsType[*liveuse.Error](err)
	if refused == nil {
		return nil
	}
	return refused.Users
}
