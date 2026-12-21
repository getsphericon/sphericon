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

func listedAutomationIDs(t *testing.T, c *externalapi.Client, archived bool) []externalapi.EntityID {
	t.Helper()
	list, err := c.AutomationsList(t.Context(), externalapi.AutomationsListParams{
		PageSize: externalapi.NewOptInt32(100),
		Archived: externalapi.NewOptBool(archived),
	})
	require.NoError(t, err)
	return lo.Map(list.Items, func(a externalapi.AutomationResource, _ int) externalapi.EntityID { return a.ID })
}

// /api archives, lists and unarchives an Automation; active Enrollments refuse the archive with 409
// and their count, and an archived Automation takes no edit.
func TestExternalAutomationsArchiveAndUnarchive(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite, apitokens.ScopeAutomationsRead)
	ctx := t.Context()

	_, err := c.AutomationsArchive(ctx, externalapi.AutomationsArchiveParams{AutomationID: entityIDString(fixtures.AutomationWelcomeSeriesID)})
	refused := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	kinds := lo.Map(refused.UsedBy, func(u externalapi.UsedBy, _ int) externalapi.UsedByKind { return u.Kind })
	require.Equal(t, []externalapi.UsedByKind{externalapi.UsedByKindEnrollment}, kinds)
	// The two waiting runs and Alice's on its first step (the fence tests of internal/jobs race that one).
	assert.EqualValues(t, 3, refused.UsedBy[0].Count.Or(0))

	id := entityIDString(fixtures.AutomationNotifySlackID)
	archived, err := c.AutomationsArchive(ctx, externalapi.AutomationsArchiveParams{AutomationID: id})
	require.NoError(t, err)
	assert.False(t, archived.Response.ArchivedAt.IsNull())
	live := listedAutomationIDs(t, c, false)
	assert.NotContains(t, live, id)
	archivedIDs := listedAutomationIDs(t, c, true)
	assert.Contains(t, archivedIDs, id)

	_, err = c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{Name: externalapi.NewOptName("Renamed")}, externalapi.AutomationsUpdateParams{AutomationID: id, IfMatch: testhelper.ETag(env.AutomationRevision(ctx, t, testhelper.Key(id)))})
	testhelper.ExternalRefusal(t, err, http.StatusConflict, "an archived automation is read-only")

	restored, err := c.AutomationsUnarchive(ctx, externalapi.AutomationsUnarchiveParams{AutomationID: id})
	require.NoError(t, err)
	assert.True(t, restored.Response.ArchivedAt.IsNull())
	relisted := listedAutomationIDs(t, c, false)
	assert.Contains(t, relisted, id)
}

// An Automation that has sent mail is archived like any other, never deleted (ADR 0100): it leaves
// the list, shows in the archived one and is still read by id.
func TestExternalAutomationsArchiveKeepsOneThatSentMail(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite, apitokens.ScopeAutomationsRead)
	ctx := t.Context()
	id := entityIDString(fixtures.AutomationOnOpenID)

	_, err := c.AutomationsArchive(ctx, externalapi.AutomationsArchiveParams{AutomationID: id})
	require.NoError(t, err)
	_, err = c.AutomationsGet(ctx, externalapi.AutomationsGetParams{AutomationID: id})
	require.NoError(t, err, "an archived automation is still read by id")

	live := listedAutomationIDs(t, c, false)
	assert.NotContains(t, live, id)
	archivedIDs := listedAutomationIDs(t, c, true)
	assert.Contains(t, archivedIDs, id)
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
