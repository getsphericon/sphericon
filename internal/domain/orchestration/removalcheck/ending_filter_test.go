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

// A Tag an exit's or the goal's filter names, in a live version or a draft, is in Definition use
// (ADR 0133): its removal is refused, naming the Automations.
func TestATagAnExitOrGoalFilterNamesIsRefusedNamingTheAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	refused := underLock(t, env, fixtures.DefinitionsID, func(s *scoped.WorkspaceLocked) error {
		return testhelper.Module[*removalcheck.Module](env).Tag(t.Context(), s, fixtures.TagDefinitionsEndingName)
	})

	assert.Equal(t, &liveuse.Error{What: liveuse.SubjectTag, Users: []liveuse.User{
		{Kind: liveuse.Automation, ID: fixtures.AutomationDefinitionsExitsOnEndingTagID, Name: fixtures.AutomationDefinitionsExitsOnEndingTagName},
		{Kind: liveuse.Automation, ID: fixtures.AutomationDefinitionsDraftGoalOnEndingTagID, Name: fixtures.AutomationDefinitionsDraftGoalOnEndingTagName},
	}}, refused)
}

// A Custom field an exit's or the goal's filter names is in Definition use: its retype is refused,
// naming the Automations.
func TestACustomFieldAnExitOrGoalFilterNamesIsRefusedItsRetypeNamingTheAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	refused := underLock(t, env, fixtures.DefinitionsID, func(s *scoped.WorkspaceLocked) error {
		return testhelper.Module[*removalcheck.Module](env).CustomFieldRetype(t.Context(), s, fixtures.CustomFieldDefinitionsEndingFlagKey, customfieldtype.String)
	})

	assert.Equal(t, &liveuse.Error{What: liveuse.SubjectCustomField, Users: []liveuse.User{
		{Kind: liveuse.Automation, ID: fixtures.AutomationDefinitionsExitsOnEndingFlagID, Name: fixtures.AutomationDefinitionsExitsOnEndingFlagName},
		{Kind: liveuse.Automation, ID: fixtures.AutomationDefinitionsDraftGoalOnEndingFlagID, Name: fixtures.AutomationDefinitionsDraftGoalOnEndingFlagName},
	}}, refused)
}
