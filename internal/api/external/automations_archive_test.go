package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationrun"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An archive is refused with a 409 and their count while the Automation holds active Enrollments.
func TestExternalAutomationsArchiveIsRefusedWhileEnrollmentsAreActive(t *testing.T) {
	env := testhelper.Setup(t)
	author := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	params := externalapi.AutomationsArchiveParams{AutomationID: entityIDString(fixtures.AutomationWelcomeSeriesID)}

	_, err := author.AutomationsArchive(t.Context(), params)

	refused := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	kinds := lo.Map(refused.UsedBy, func(u externalapi.UsedBy, _ int) externalapi.UsedByKind { return u.Kind })
	require.Equal(t, []externalapi.UsedByKind{externalapi.UsedByKindEnrollment}, kinds)
	// The two waiting runs and Alice's on its first step (the fence tests of internal/jobs race that one).
	assert.Equal(t, int32(3), refused.UsedBy[0].Count.Or(0))
	stored := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationWelcomeSeriesID)
	assert.Nil(t, stored.ArchivedAt)
}

// An Automation that has sent mail is archived like any other, never deleted (ADR 0100).
func TestExternalAutomationsArchiveKeepsOneThatSentMail(t *testing.T) {
	env := testhelper.Setup(t)
	author := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	params := externalapi.AutomationsArchiveParams{AutomationID: entityIDString(fixtures.AutomationOnOpenID)}

	archived, err := author.AutomationsArchive(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, archived.Response.ArchivedAt.IsNull())
	stored := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationOnOpenID)
	assert.NotNil(t, stored.ArchivedAt)
}

func TestExternalAutomationsListOfTheArchived(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)
	params := externalapi.AutomationsListParams{PageSize: externalapi.NewOptInt32(100), Archived: externalapi.NewOptBool(true)}

	listed, err := reader.AutomationsList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(listed.Items, func(a externalapi.AutomationSummary, _ int) int64 { return testhelper.Key(a.ID) })
	assert.Equal(t, []int64{fixtures.AutomationArchivedID, fixtures.AutomationJobsArchivedID, fixtures.AutomationRetiredGreetingID}, ids)
}

func TestExternalArchivedAutomationIsStillReadByID(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)
	params := externalapi.AutomationsGetParams{AutomationID: entityIDString(fixtures.AutomationArchivedID)}

	read, err := reader.AutomationsGet(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, read.Response.ArchivedAt.IsNull())
}

func TestExternalArchivedAutomationIsReadOnly(t *testing.T) {
	env := testhelper.Setup(t)
	author := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	form := &externalapi.UpdateAutomationInput{Name: externalapi.NewOptName("Renamed")}
	params := externalapi.AutomationsUpdateParams{AutomationID: entityIDString(fixtures.AutomationArchivedID), IfMatch: testhelper.ETag(1)}
	before := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationArchivedID)

	_, err := author.AutomationsUpdate(t.Context(), form, params)

	testhelper.ExternalRefusal(t, err, http.StatusConflict, "an archived automation is read-only")
	after := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationArchivedID)
	assert.Equal(t, before.Name, after.Name)
}

func TestExternalAutomationsUnarchive(t *testing.T) {
	env := testhelper.Setup(t)
	author := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	params := externalapi.AutomationsUnarchiveParams{AutomationID: entityIDString(fixtures.AutomationArchivedID)}

	restored, err := author.AutomationsUnarchive(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, restored.Response.ArchivedAt.IsNull())
	stored := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationArchivedID)
	assert.Nil(t, stored.ArchivedAt)
}

// Contact erasure reaches the Enrollments of an archived Automation.
func TestExternalContactsEraseRemovesEnrollmentsOfAnArchivedAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	eraseErasable(t, env)

	exists, err := env.Unscoped.AutomationRun.Query().Where(automationrun.ID(fixtures.AutomationRunArchivedErasableID)).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, exists)
}
