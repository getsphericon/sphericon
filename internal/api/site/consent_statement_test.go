package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/auditentry"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func stateConsent(t *testing.T, c *siteapi.Client, id int64) (*siteapi.SiteWorkspaceResource, error) {
	t.Helper()
	// test writes: the Consent statement is the operation under test: every caller asserts what it records, its refusal or its Audit entry
	return c.SiteWorkspacesStateConsent(t.Context(), siteapi.SiteWorkspacesStateConsentParams{WorkspaceId: testhelper.EID[siteapi.EntityId](id)})
}

// An Owner states that the list consented (ADR 0268): the Workspace shows who and when, it stops
// being required, and the external GET /workspace reports it before and after, without a Mode.
func TestAnOwnerStatesTheConsentStatement(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.PostlessOwnerEmail)
	external := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.PostlessID, apitokens.ScopeContactsRead))
	before, err := external.WorkspaceGet(t.Context())
	require.NoError(t, err)
	assert.True(t, before.Response.ConsentStatementRequired, "a saas Workspace without a statement is asked")

	got, err := stateConsent(t, owner, fixtures.PostlessID)

	require.NoError(t, err)
	assert.False(t, got.ConsentStatementRequired)
	statement, ok := got.ConsentStatement.Get()
	require.True(t, ok, "the statement is shown")
	assert.Equal(t, fixtures.PostlessOwnerEmail, string(statement.StatedBy.Value))
	after, err := external.WorkspaceGet(t.Context())
	require.NoError(t, err)
	assert.False(t, after.Response.ConsentStatementRequired)
}

// Stating it again changes nothing: the first moment and User stand, and one Audit entry was made.
func TestStatingTheConsentStatementAgainKeepsTheFirstRecord(t *testing.T) {
	env := testhelper.Setup(t)
	first, err := stateConsent(t, env.SiteActor(t, fixtures.PostlessOwnerEmail), fixtures.PostlessID)
	require.NoError(t, err)
	entries := func() int {
		env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)
		n, err := env.Unscoped.AuditEntry.Query().Where(auditentry.WorkspaceID(fixtures.PostlessID), auditentry.Action("workspace.update")).Count(t.Context())
		require.NoError(t, err)
		return n
	}
	was := entries()

	again, err := stateConsent(t, env.SiteActor(t, fixtures.PostlessOwnerEmail), fixtures.PostlessID)

	require.NoError(t, err)
	assert.Equal(t, first.ConsentStatement, again.ConsentStatement)
	assert.Equal(t, was, entries(), "a second statement writes no Audit entry")
	assert.Equal(t, 1, was, "the first one wrote its entry")
}

// A Member may not state it.
func TestAMemberCannotStateTheConsentStatement(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := stateConsent(t, env.SiteActor(t, fixtures.MemberMaryEmail), fixtures.AcmeID)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}

// The console sees the refusal as a 409 with its own code, which its notice and its link to the
// settings are keyed on.
func TestSiteSchedulingAnEmailBroadcastNeedsTheConsentStatement(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the Workspace's postal address is the precondition of the Consent statement gate under test
	env.PostlessWithAnAddress(t)
	c := env.SiteActor(t, fixtures.PostlessOwnerEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.PostlessID), ID: idStr(fixtures.BroadcastPostlessDraftID)}
	schedule := func() error {
		_, err := c.SiteBroadcastsSchedule(t.Context(), &siteapi.SiteScheduleBroadcastInput{
			Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, int64(fixtures.BroadcastPostlessDraftID))),
			Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour)),
		}, params)
		return err
	}

	refused := testhelper.SiteRefusal(t, schedule(), http.StatusConflict)
	_, err := stateConsent(t, c, fixtures.PostlessID)
	require.NoError(t, err)

	assert.Equal(t, siteapi.ProblemCodeConsentStatementRequired, refused.Code)
	require.NoError(t, schedule())
}
