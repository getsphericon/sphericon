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

// A datetime Custom field a date Trigger names, in a draft not yet published, is in Definition use
// (ADR 0126): its retype to any type is refused, naming the Automation, beside the
// Automation whose Wait until waits on the same field.
func TestACustomFieldADateTriggerNamesIsRefusedItsRetypeNamingTheAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	refused := underLock(t, env, fixtures.DefinitionsID, func(s *scoped.WorkspaceLocked) error {
		return testhelper.Module[*removalcheck.Module](env).CustomFieldRetype(t.Context(), s, fixtures.CustomFieldDefinitionsTrialEndsAtKey, customfieldtype.String)
	})

	assert.Equal(t, &liveuse.Error{What: liveuse.SubjectCustomField, Users: []liveuse.User{
		{Kind: liveuse.Automation, ID: fixtures.AutomationDefinitionsWaitsUntilTrialEndsID, Name: fixtures.AutomationDefinitionsWaitsUntilTrialEndsName},
		{Kind: liveuse.Automation, ID: fixtures.AutomationDefinitionsTrialEndingID, Name: fixtures.AutomationDefinitionsTrialEndingName},
	}}, refused)
}
