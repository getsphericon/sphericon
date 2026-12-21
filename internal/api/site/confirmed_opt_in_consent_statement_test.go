package site_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/auditentry"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func turnOffConfirmedOptIn(t *testing.T, c *siteapi.Client, workspaceID int64, statesConsent bool) (*siteapi.SiteConfirmedOptInResource, error) {
	t.Helper()
	// test writes: the switch is the operation under test: every caller asserts what it refuses or records
	return c.SiteWorkspacesSetConfirmedOptIn(t.Context(),
		&siteapi.SiteSetConfirmedOptInInput{Enabled: false, StatesConsent: siteapi.NewOptBool(statesConsent)},
		siteapi.SiteWorkspacesSetConfirmedOptInParams{WorkspaceID: testhelper.EID[siteapi.EntityID](workspaceID)})
}

// The Workspace says whether turning confirmed opt-in off would ask for the statement, which the
// console's switch reads to ask for it in its dialog (ADR 0268).
func TestTheWorkspaceSaysWhetherTurningConfirmedOptInOffAsksForTheConsentStatement(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.UnstatedConfirmingOwnerEmail)
	read := func() *siteapi.SiteWorkspaceResource {
		got, err := owner.SiteWorkspacesGet(t.Context(), siteapi.SiteWorkspacesGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.UnstatedConfirmingID)})
		require.NoError(t, err)
		return got
	}

	asked := read()
	_, err := stateConsent(t, owner, fixtures.UnstatedConfirmingID)
	require.NoError(t, err)
	stated := read()

	assert.True(t, asked.ConsentStatementRequiredWithoutConfirmedOptIn)
	assert.False(t, asked.ConsentStatementRequired, "under confirmed opt-in nothing is required now")
	assert.False(t, stated.ConsentStatementRequiredWithoutConfirmedOptIn)
}

func TestTurningConfirmedOptInOffWithoutTheConsentStatementIsRefusedAndThePolicyStays(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.UnstatedConfirmingOwnerEmail)

	_, err := turnOffConfirmedOptIn(t, owner, fixtures.UnstatedConfirmingID, false)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, siteapi.SiteErrorCodeConsentStatementRequired, refused.Code.Value)
	ws := env.DB.Workspace.GetX(t.Context(), fixtures.UnstatedConfirmingID)
	assert.True(t, ws.RequireConfirmedOptIn, "the policy stays on")
	assert.Nil(t, ws.ConsentStatedAt, "nothing is stated")
}

func TestTurningConfirmedOptInOffStatingTheConsentStatementWritesBothAndTheAuditEntry(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.UnstatedConfirmingOwnerEmail)

	switched, err := turnOffConfirmedOptIn(t, owner, fixtures.UnstatedConfirmingID, true)
	require.NoError(t, err)
	got, err := owner.SiteWorkspacesGet(t.Context(), siteapi.SiteWorkspacesGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.UnstatedConfirmingID)})

	require.NoError(t, err)
	assert.False(t, switched.Enabled)
	assert.False(t, got.ConsentStatementRequired)
	statement, ok := got.ConsentStatement.Get()
	require.True(t, ok, "the statement is recorded")
	assert.Equal(t, fixtures.UnstatedConfirmingOwnerEmail, string(statement.StatedBy.Value), "by the caller")
	assert.NotEmpty(t, statement.StatedAt, "and when")
	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)
	statedEntries, err := env.Unscoped.AuditEntry.Query().
		Where(auditentry.WorkspaceID(fixtures.UnstatedConfirmingID), auditentry.Action("workspace.update")).All(t.Context())
	require.NoError(t, err)
	assert.True(t, slices.ContainsFunc(statedEntries, func(e *ent.AuditEntry) bool { _, ok := e.Diff["consent_stated_at"]; return ok }),
		"the statement is in an Audit entry")
}

func TestTurningConfirmedOptInOffAsksForNothingWhereAStatementExistsOrTheInstanceIsSelfHosted(t *testing.T) {
	t.Run("a statement exists", func(t *testing.T) {
		env := testhelper.Setup(t)
		owner := env.SiteActor(t, fixtures.UnstatedConfirmingOwnerEmail)
		_, err := stateConsent(t, owner, fixtures.UnstatedConfirmingID)
		require.NoError(t, err)
		first := env.DB.Workspace.GetX(t.Context(), fixtures.UnstatedConfirmingID).ConsentStatedAt

		got, err := turnOffConfirmedOptIn(t, owner, fixtures.UnstatedConfirmingID, false)

		require.NoError(t, err)
		assert.False(t, got.Enabled)
		assert.Equal(t, first, env.DB.Workspace.GetX(t.Context(), fixtures.UnstatedConfirmingID).ConsentStatedAt)
	})
	t.Run("self-hosted Instance", func(t *testing.T) {
		env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))

		got, err := turnOffConfirmedOptIn(t, env.SiteActor(t, fixtures.UnstatedConfirmingOwnerEmail), fixtures.UnstatedConfirmingID, false)

		require.NoError(t, err)
		assert.False(t, got.Enabled)
		assert.Nil(t, env.DB.Workspace.GetX(t.Context(), fixtures.UnstatedConfirmingID).ConsentStatedAt)
	})
	t.Run("stating where nothing is asked states nothing", func(t *testing.T) {
		env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))

		_, err := turnOffConfirmedOptIn(t, env.SiteActor(t, fixtures.UnstatedConfirmingOwnerEmail), fixtures.UnstatedConfirmingID, true)

		require.NoError(t, err)
		assert.Nil(t, env.DB.Workspace.GetX(t.Context(), fixtures.UnstatedConfirmingID).ConsentStatedAt)
	})
}
