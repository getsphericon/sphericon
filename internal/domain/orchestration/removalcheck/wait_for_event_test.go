package removalcheck_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/removalcheck"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
)

// A Tag a Wait for event's matcher filter names, or its Condition tests, in a live version or a
// draft, is in Definition use (ADR 0124, ADR 0133): its removal is refused, naming the Automations.
func TestATagAWaitForEventNamesIsRefusedNamingTheAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	refused := underLock(t, env, fixtures.DefinitionsID, func(s *scoped.WorkspaceLocked) error {
		return testhelper.Module[*removalcheck.Module](env).Tag(t.Context(), s, fixtures.TagDefinitionsWaitName)
	})

	assert.Equal(t, &liveuse.Error{What: liveuse.SubjectTag, Users: []liveuse.User{
		{Kind: liveuse.Automation, ID: fixtures.AutomationDefinitionsWaitsForWaitTagID, Name: fixtures.AutomationDefinitionsWaitsForWaitTagName},
		{Kind: liveuse.Automation, ID: fixtures.AutomationDefinitionsDraftWaitsOnWaitTagID, Name: fixtures.AutomationDefinitionsDraftWaitsOnWaitTagName},
	}}, refused)
}

// A Custom field a Wait for event's Condition tests is held against a retype as a Branch's
// Condition holds it, and one its matcher's filter names (the `customFieldKey` of contact.field_changed) is
// held against any retype.
func TestACustomFieldAWaitForEventNamesHoldsItsType(t *testing.T) {
	env := testhelper.Setup(t)
	toText := underLock(t, env, fixtures.DefinitionsID, func(s *scoped.WorkspaceLocked) error {
		return testhelper.Module[*removalcheck.Module](env).CustomFieldRetype(t.Context(), s, fixtures.CustomFieldDefinitionsWaitPlanKey, customfieldtype.String)
	})
	toNumber := underLock(t, env, fixtures.DefinitionsID, func(s *scoped.WorkspaceLocked) error {
		return testhelper.Module[*removalcheck.Module](env).CustomFieldRetype(t.Context(), s, fixtures.CustomFieldDefinitionsWaitPlanKey, customfieldtype.Datetime)
	})

	conditionHolder := liveuse.User{Kind: liveuse.Automation, ID: fixtures.AutomationDefinitionsWaitsOnWaitPlanID, Name: fixtures.AutomationDefinitionsWaitsOnWaitPlanName}
	filterHolder := liveuse.User{Kind: liveuse.Automation, ID: fixtures.AutomationDefinitionsWaitsForWaitPlanChangeID, Name: fixtures.AutomationDefinitionsWaitsForWaitPlanChangeName}
	assert.Contains(t, usersOf(toNumber), conditionHolder)
	assert.NotContains(t, usersOf(toText), conditionHolder, "a text test still compiles on a text field")
	assert.Contains(t, usersOf(toText), filterHolder, "a filter naming the field holds it against any retype")
}
