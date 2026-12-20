package site_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/auditentry"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func stateConsent(t *testing.T, c *siteapi.Client, id int64) (*siteapi.SiteConsentStatement, error) {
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

	statement, err := stateConsent(t, owner, fixtures.PostlessID)

	require.NoError(t, err)
	assert.Equal(t, fixtures.PostlessOwnerEmail, string(statement.StatedBy.Value))
	got, err := owner.SiteWorkspacesGet(t.Context(), siteapi.SiteWorkspacesGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.PostlessID)})
	require.NoError(t, err)
	assert.False(t, got.ConsentStatementRequired)
	shown, ok := got.ConsentStatement.Get()
	require.True(t, ok, "the statement is shown")
	assert.Equal(t, *statement, shown)
	after, err := external.WorkspaceGet(t.Context())
	require.NoError(t, err)
	assert.False(t, after.Response.ConsentStatementRequired)
}

// Stating it again changes nothing: the first moment and User stand, and the one Audit entry the first
// statement wrote is the only one, as it was.
func TestStatingTheConsentStatementAgainKeepsTheFirstRecord(t *testing.T) {
	env := testhelper.Setup(t)
	first, err := stateConsent(t, env.SiteActor(t, fixtures.PostlessOwnerEmail), fixtures.PostlessID)
	require.NoError(t, err)
	// the entries themselves, as stored: every field of each row
	entries := func() string {
		env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)
		rows, err := env.Unscoped.AuditEntry.Query().Where(auditentry.WorkspaceID(fixtures.PostlessID), auditentry.Action("workspace.update")).All(t.Context())
		require.NoError(t, err)
		raw, err := json.Marshal(rows)
		require.NoError(t, err)
		return string(raw)
	}
	was := entries()
	rows := env.Unscoped.AuditEntry.Query().Where(auditentry.WorkspaceID(fixtures.PostlessID), auditentry.Action("workspace.update")).AllX(t.Context())
	statesIt := lo.Map(rows, func(row *ent.AuditEntry, _ int) bool { _, ok := row.Diff["consent_stated_at"]; return ok })
	require.Equal(t, []bool{true}, statesIt, "the first statement wrote its entry")

	again, err := stateConsent(t, env.SiteActor(t, fixtures.PostlessOwnerEmail), fixtures.PostlessID)

	require.NoError(t, err)
	assert.Equal(t, first, again)
	assert.JSONEq(t, was, entries(), "a second statement writes no Audit entry and changes none")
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
	c := env.SiteActor(t, fixtures.UnstatedOwnerEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.UnstatedID), BroadcastId: idStr(fixtures.BroadcastUnstatedDraftID)}
	schedule := func() error {
		_, err := c.SiteBroadcastsSchedule(t.Context(), &siteapi.SiteScheduleBroadcastInput{
			Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, int64(fixtures.BroadcastUnstatedDraftID))),
			Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour)),
		}, params)
		return err
	}

	refused := testhelper.SiteRefusal(t, schedule(), http.StatusConflict)
	_, err := stateConsent(t, c, fixtures.UnstatedID)
	require.NoError(t, err)

	assert.Equal(t, siteapi.ProblemCodeConsentStatementRequired, refused.Code)
	require.NoError(t, schedule())
}

// The statement outlives the User who made it: deleting that User keeps the statement and its date, and
// the Workspace is still asked for nothing.
func TestDeletingTheUserWhoStatedTheConsentKeepsTheStatementAndItsDate(t *testing.T) {
	env := testhelper.Setup(t)
	stated, err := stateConsent(t, env.SiteActor(t, fixtures.UnstatedAdminEmail), fixtures.UnstatedID)
	require.NoError(t, err)
	statement := *stated
	// test writes: deleting the User who stated the consent is the operation under test
	_, err = env.SiteActor(t, fixtures.UnstatedAdminEmail).SiteUserDeleteUser(t.Context(), &siteapi.SiteDeleteUserInput{
		Email: siteapi.EmailAddress(fixtures.UnstatedAdminEmail), CurrentPassword: siteapi.NewOptString(fixtures.UnstatedAdminPassword),
	})
	require.NoError(t, err)

	read, err := env.SiteActor(t, fixtures.UnstatedOwnerEmail).SiteWorkspacesGet(t.Context(), siteapi.SiteWorkspacesGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.UnstatedID)})

	require.NoError(t, err)
	kept, ok := read.ConsentStatement.Get()
	require.True(t, ok, "the statement stands")
	assert.Equal(t, statement.StatedAt, kept.StatedAt, "with its date")
	assert.False(t, read.ConsentStatementRequired)
}

// A Test send goes to the sender, not to recipients (ADR 0132): it needs no statement.
func TestATestSendGoesOutWithoutTheConsentStatement(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.UnstatedOwnerEmail)

	_, err := c.SiteEmailBroadcastsTestSend(t.Context(), &siteapi.SiteTestSendEmailBroadcastInput{Email: "anyone@example.com"},
		siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.UnstatedID), BroadcastId: idStr(fixtures.BroadcastUnstatedDraftID)})

	require.NoError(t, err)
	recipients := testhelper.MailRecipients(env.CustomerMail.Messages())
	assert.Equal(t, []string{"anyone@example.com"}, recipients)
}
