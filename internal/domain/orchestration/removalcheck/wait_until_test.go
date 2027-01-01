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

// A datetime Custom field a Wait until waits on (ADR 0126), in a live version or a draft, is in
// Definition use: a retype to any other type is refused, naming the Automations, since the wait
// would never come.
func TestACustomFieldAWaitUntilNamesIsRefusedARetypeNamingTheAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	refused := underLock(t, env, fixtures.DefinitionsID, func(s *scoped.WorkspaceLocked) error {
		return testhelper.Module[*removalcheck.Module](env).CustomFieldRetype(t.Context(), s, fixtures.CustomFieldDefinitionsWaitUntilAtKey, customfieldtype.String)
	})

	assert.Equal(t, &liveuse.Error{What: liveuse.SubjectCustomField, Users: []liveuse.User{
		{Kind: liveuse.Automation, ID: fixtures.AutomationDefinitionsWaitsUntilWaitDateID, Name: fixtures.AutomationDefinitionsWaitsUntilWaitDateName},
		{Kind: liveuse.Automation, ID: fixtures.AutomationDefinitionsDraftWaitsUntilWaitDateID, Name: fixtures.AutomationDefinitionsDraftWaitsUntilWaitDateName},
	}}, refused)
}
