package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

func stateConsent(t *testing.T, c *siteapi.Client, id int64) (*siteapi.SiteConsentStatement, error) {
	t.Helper()
	// test writes: the Consent statement is the operation under test: every caller asserts what it records, its refusal or its Audit entry
	return c.SiteWorkspacesCreateConsentStatement(t.Context(), siteapi.SiteWorkspacesCreateConsentStatementParams{WorkspaceID: eid(id)})
}

// An Owner states that the list consented (ADR 0268).
func TestAnOwnerStatesTheConsentStatement(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.PostlessOwnerEmail)

	statement, err := stateConsent(t, owner, fixtures.PostlessID)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilEmailAddress(fixtures.PostlessOwnerEmail), statement.StatedBy)
}

// recordsStatedAt is when the Admin Greta stated the Consent statement of ContactRecords.
var recordsStatedAt = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

// The Workspace shows who stated it and when, and it stops being required.
func TestSiteWorkspacesGetShowsTheConsentStatement(t *testing.T) {
	env := testhelper.Setup(t)
	rhea := env.SiteActor(t, fixtures.ContactRecordsOwnerRheaEmail)
	params := siteapi.SiteWorkspacesGetParams{WorkspaceID: eid(fixtures.ContactRecordsID)}

	workspace, err := rhea.SiteWorkspacesGet(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, workspace.ConsentStatementRequired)
	assert.Equal(t, siteapi.NewNilEmailAddress(fixtures.ContactRecordsAdminGretaEmail), workspace.ConsentStatement.Value.StatedBy)
	assert.Equal(t, recordsStatedAt, time.Time(workspace.ConsentStatement.Value.StatedAt).UTC())
}

// The external GET /workspace asks a saas Workspace for the statement, without a Mode, until it is made.
func TestExternalWorkspaceGetAsksForTheConsentStatement(t *testing.T) {
	env := testhelper.Setup(t)
	external := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.PostlessID, apitokens.ScopeContactsRead))

	workspace, err := external.WorkspaceGet(t.Context())

	require.NoError(t, err)
	assert.True(t, workspace.Response.ConsentStatementRequired)
}

func TestExternalWorkspaceGetAsksForNothingOnceTheConsentIsStated(t *testing.T) {
	env := testhelper.Setup(t)
	external := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	workspace, err := external.WorkspaceGet(t.Context())

	require.NoError(t, err)
	assert.False(t, workspace.Response.ConsentStatementRequired)
}

// Stating it again changes nothing: the first moment and User stand, and it writes no Audit entry.
func TestStatingTheConsentStatementAgainKeepsTheFirstRecord(t *testing.T) {
	env := testhelper.Setup(t)
	rhea := env.SiteActor(t, fixtures.ContactRecordsOwnerRheaEmail)

	again, err := stateConsent(t, rhea, fixtures.ContactRecordsID)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilEmailAddress(fixtures.ContactRecordsAdminGretaEmail), again.StatedBy)
	assert.Equal(t, recordsStatedAt, time.Time(again.StatedAt).UTC())
	audited := env.AuditEntries(t, fixtures.ContactRecordsID, "workspace.update")
	assert.Empty(t, audited)
}

// A Member may not state it.
func TestAMemberCannotStateTheConsentStatement(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)

	_, err := stateConsent(t, mary, fixtures.AcmeID)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}

// The frontend sees the refusal as a 409 with its own code, which its notice and its link to the
// settings are keyed on.
func TestSiteBroadcastsScheduleNeedsTheConsentStatement(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.UnstatedOwnerEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.UnstatedID), BroadcastID: eid(fixtures.BroadcastUnstatedDraftID)}
	form := &siteapi.SiteScheduleBroadcastInput{
		Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, fixtures.BroadcastUnstatedDraftID)),
		Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour)),
	}

	_, err := owner.SiteBroadcastsSchedule(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, siteapi.SiteErrorCodeConsentStatementRequired, refused.Code.Value)
	stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastUnstatedDraftID)
	assert.Equal(t, sendstate.Draft, stored.SendState)
	workspace := env.Unscoped.Workspace.GetX(t.Context(), fixtures.UnstatedID)
	assert.Nil(t, workspace.MarketingEmailArmedAt)
	queued := env.JobRowsOf(t, broadcasts.SendArgs{}.Kind())
	assert.Empty(t, queued)
}

// Send arms the Broadcast at once, so it is refused the same way.
func TestSiteBroadcastsSendNeedsTheConsentStatement(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.UnstatedOwnerEmail)
	params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.UnstatedID), BroadcastID: eid(fixtures.BroadcastUnstatedDraftID)}
	form := &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, fixtures.BroadcastUnstatedDraftID))}

	_, err := owner.SiteBroadcastsSend(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, siteapi.SiteErrorCodeConsentStatementRequired, refused.Code.Value)
	stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastUnstatedDraftID)
	assert.Equal(t, sendstate.Draft, stored.SendState)
	queued := env.JobRowsOf(t, broadcasts.SendArgs{}.Kind())
	assert.Empty(t, queued)
}

// The statement outlives the User who made it: deleting that User keeps the statement and its date.
func TestSiteUserDeleteMeKeepsTheConsentStatementTheUserMade(t *testing.T) {
	env := testhelper.Setup(t)
	greta := env.SiteActorProven(t, fixtures.ContactRecordsAdminGretaEmail)

	_, err := greta.SiteUserDeleteMe(t.Context())

	require.NoError(t, err)
	workspace := env.Unscoped.Workspace.GetX(t.Context(), fixtures.ContactRecordsID)
	assert.Nil(t, workspace.ConsentStatedBy)
	assert.Equal(t, recordsStatedAt, workspace.ConsentStatedAt.UTC())
}

// A Test send goes to the sender, not to recipients (ADR 0132): it needs no statement.
func TestATestSendGoesOutWithoutTheConsentStatement(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.UnstatedOwnerEmail)
	params := siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceID: eid(fixtures.UnstatedID), BroadcastID: eid(fixtures.BroadcastUnstatedDraftID)}

	_, err := owner.SiteEmailBroadcastsTestSend(t.Context(), &siteapi.SiteTestSendEmailBroadcastInput{Email: "anyone@example.com"}, params)

	require.NoError(t, err)
	recipients := testhelper.MailRecipients(env.CustomerMail.Messages())
	assert.Equal(t, []string{"anyone@example.com"}, recipients)
}
