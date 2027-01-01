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

// A Tag a Trigger's filter names, in a live version or a draft, is in Definition use (ADR 0133):
// its removal is refused, naming the Automations.
func TestATagATriggerFilterNamesIsRefusedNamingTheAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	refused := underLock(t, env, fixtures.DefinitionsID, func(s *scoped.WorkspaceLocked) error {
		return testhelper.Module[*removalcheck.Module](env).Tag(t.Context(), s, fixtures.TagDefinitionsTriggerName)
	})

	assert.Equal(t, &liveuse.Error{What: liveuse.SubjectTag, Users: []liveuse.User{
		{Kind: liveuse.Automation, ID: fixtures.AutomationDefinitionsOnTriggerTagID, Name: fixtures.AutomationDefinitionsOnTriggerTagName},
		{Kind: liveuse.Automation, ID: fixtures.AutomationDefinitionsDraftOffTriggerTagID, Name: fixtures.AutomationDefinitionsDraftOffTriggerTagName},
	}}, refused)
}

// A Custom field a Trigger's filter names, in a live version or a draft, is in Definition use: a
// Custom field has no delete, so its retype is what is refused, naming the Automations.
func TestACustomFieldATriggerFilterNamesIsRefusedItsRetypeNamingTheAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	refused := underLock(t, env, fixtures.DefinitionsID, func(s *scoped.WorkspaceLocked) error {
		return testhelper.Module[*removalcheck.Module](env).CustomFieldRetype(t.Context(), s, fixtures.CustomFieldDefinitionsTriggerFlagKey, customfieldtype.String)
	})

	assert.Equal(t, &liveuse.Error{What: liveuse.SubjectCustomField, Users: []liveuse.User{
		{Kind: liveuse.Automation, ID: fixtures.AutomationDefinitionsOnTriggerFlagID, Name: fixtures.AutomationDefinitionsOnTriggerFlagName},
		{Kind: liveuse.Automation, ID: fixtures.AutomationDefinitionsDraftOnTriggerFlagID, Name: fixtures.AutomationDefinitionsDraftOnTriggerFlagName},
	}}, refused)
}
