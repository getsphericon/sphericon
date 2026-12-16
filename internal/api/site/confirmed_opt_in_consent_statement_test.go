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

// postlessUnderConfirmedOptIn turns confirmed opt-in on for Postless, a saas Workspace with no
// Consent statement, so that turning it off is what makes the statement required (ADR 0268).
func postlessUnderConfirmedOptIn(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	// test writes: confirmed opt-in on and no statement is the precondition under test: turning it off is what asks for the statement
	env.DB.Workspace.UpdateOneID(fixtures.PostlessID).SetRequireConfirmedOptIn(true).ExecX(t.Context())
}

func turnOffConfirmedOptIn(t *testing.T, c *siteapi.Client, workspaceID int64, statesConsent bool) (*siteapi.SiteWorkspaceResource, error) {
	t.Helper()
	// test writes: the switch is the operation under test: every caller asserts what it refuses or records
	return c.SiteWorkspacesSetConfirmedOptIn(t.Context(),
		&siteapi.SiteSetConfirmedOptInInput{Enabled: false, StatesConsent: siteapi.NewOptBool(statesConsent)},
		siteapi.SiteWorkspacesSetConfirmedOptInParams{WorkspaceId: testhelper.EID[siteapi.EntityId](workspaceID)})
}

// The Workspace says whether turning confirmed opt-in off would ask for the statement, which the
// console's switch reads to ask for it in its dialog (ADR 0268).
func TestTheWorkspaceSaysWhetherTurningConfirmedOptInOffAsksForTheConsentStatement(t *testing.T) {
	env := testhelper.Setup(t)
	postlessUnderConfirmedOptIn(t, env)
	owner := env.SiteActor(t, fixtures.PostlessOwnerEmail)
	read := func() *siteapi.SiteWorkspaceResource {
		got, err := owner.SiteWorkspacesGet(t.Context(), siteapi.SiteWorkspacesGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.PostlessID)})
		require.NoError(t, err)
		return got
	}

	asked := read()
	_, err := stateConsent(t, owner, fixtures.PostlessID)
	require.NoError(t, err)
	stated := read()

	assert.True(t, asked.ConsentStatementRequiredWithoutConfirmedOptIn)
	assert.False(t, asked.ConsentStatementRequired, "under confirmed opt-in nothing is required now")
	assert.False(t, stated.ConsentStatementRequiredWithoutConfirmedOptIn)
}

func TestTurningConfirmedOptInOffWithoutTheConsentStatementIsRefusedAndThePolicyStays(t *testing.T) {
	env := testhelper.Setup(t)
	postlessUnderConfirmedOptIn(t, env)
	owner := env.SiteActor(t, fixtures.PostlessOwnerEmail)

	_, err := turnOffConfirmedOptIn(t, owner, fixtures.PostlessID, false)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, siteapi.ProblemCodeConsentStatementRequired, refused.Code)
	ws := env.DB.Workspace.GetX(t.Context(), fixtures.PostlessID)
	assert.True(t, ws.RequireConfirmedOptIn, "the policy stays on")
	assert.Nil(t, ws.ConsentStatedAt, "nothing is stated")
}

func TestTurningConfirmedOptInOffStatingTheConsentStatementWritesBothAndTheAuditEntry(t *testing.T) {
	env := testhelper.Setup(t)
	postlessUnderConfirmedOptIn(t, env)
	owner := env.SiteActor(t, fixtures.PostlessOwnerEmail)

	got, err := turnOffConfirmedOptIn(t, owner, fixtures.PostlessID, true)

	require.NoError(t, err)
	assert.False(t, got.RequireConfirmedOptIn)
	assert.False(t, got.ConsentStatementRequired)
	statement, ok := got.ConsentStatement.Get()
	require.True(t, ok, "the statement is recorded")
	assert.Equal(t, fixtures.PostlessOwnerEmail, string(statement.StatedBy.Value), "by the caller")
	assert.NotEmpty(t, statement.StatedAt, "and when")
	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)
	statedEntries, err := env.Unscoped.AuditEntry.Query().
		Where(auditentry.WorkspaceID(fixtures.PostlessID), auditentry.Action("workspace.update")).All(t.Context())
	require.NoError(t, err)
	assert.True(t, slices.ContainsFunc(statedEntries, func(e *ent.AuditEntry) bool { _, ok := e.Diff["consent_stated_at"]; return ok }),
		"the statement is in an Audit entry")
}

func TestTurningConfirmedOptInOffAsksForNothingWhereAStatementExistsOrTheInstanceIsSelfHosted(t *testing.T) {
	t.Run("a statement exists", func(t *testing.T) {
		env := testhelper.Setup(t)
		postlessUnderConfirmedOptIn(t, env)
		owner := env.SiteActor(t, fixtures.PostlessOwnerEmail)
		_, err := stateConsent(t, owner, fixtures.PostlessID)
		require.NoError(t, err)
		first := env.DB.Workspace.GetX(t.Context(), fixtures.PostlessID).ConsentStatedAt

		got, err := turnOffConfirmedOptIn(t, owner, fixtures.PostlessID, false)

		require.NoError(t, err)
		assert.False(t, got.RequireConfirmedOptIn)
		assert.Equal(t, first, env.DB.Workspace.GetX(t.Context(), fixtures.PostlessID).ConsentStatedAt)
	})
	t.Run("self-hosted Instance", func(t *testing.T) {
		env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))
		postlessUnderConfirmedOptIn(t, env)

		got, err := turnOffConfirmedOptIn(t, env.SiteActor(t, fixtures.PostlessOwnerEmail), fixtures.PostlessID, false)

		require.NoError(t, err)
		assert.False(t, got.RequireConfirmedOptIn)
		assert.Nil(t, env.DB.Workspace.GetX(t.Context(), fixtures.PostlessID).ConsentStatedAt)
	})
	t.Run("stating where nothing is asked states nothing", func(t *testing.T) {
		env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted))
		postlessUnderConfirmedOptIn(t, env)

		_, err := turnOffConfirmedOptIn(t, env.SiteActor(t, fixtures.PostlessOwnerEmail), fixtures.PostlessID, true)

		require.NoError(t, err)
		assert.Nil(t, env.DB.Workspace.GetX(t.Context(), fixtures.PostlessID).ConsentStatedAt)
	})
}
