package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/capturedmessage"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// capturedMessageIDs are the ids of the Workspace's stored Captured messages, oldest first.
func capturedMessageIDs(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []int64 {
	t.Helper()
	ids, err := env.Unscoped.CapturedMessage.Query().Where(capturedmessage.WorkspaceID(workspaceID)).
		Order(ent.Asc(capturedmessage.FieldID)).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// Any member reads a Captured message in full: Mary is a member of Globex.
func TestSiteCapturedMessagesGetReadsTheMessageInFull(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteCapturedMessagesGetParams{WorkspaceID: eid(fixtures.GlobexID), CapturedMessageID: eid(fixtures.CapturedMessageGlobexWelcomeID)}

	message, err := mary.SiteCapturedMessagesGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, fixtures.CapturedMessageGlobexWelcomeSubject, message.Subject)
	assert.Contains(t, message.HTML, "start here")
	assert.Equal(t, "Welcome, start here: https://globex.test/start", message.Text)
	assert.Equal(t, []string{"https://globex.test/start"}, message.Links)
	headerNames := lo.Map(message.Headers, func(h siteapi.SiteCapturedMessageHeader, _ int) string { return h.Name })
	assert.Equal(t, []string{"From", "To", "Subject"}, headerNames)
}

// The list holds the Workspace's messages alone, without their content.
func TestSiteCapturedMessagesList(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteCapturedMessagesListParams{WorkspaceID: eid(fixtures.GlobexID)}

	messages, err := jane.SiteCapturedMessagesList(t.Context(), params)

	require.NoError(t, err)
	subjects := lo.Map(messages.Items, func(m siteapi.SiteCapturedMessageSummary, _ int) string { return m.Subject })
	assert.Equal(t, []string{fixtures.CapturedMessageGlobexWelcomeSubject, fixtures.CapturedMessageGlobexNewsletterSubject}, subjects)
}

// Another Workspace's message is not found from one's own, and a Workspace one is no member of shows nothing.
func TestSiteCapturedMessagesGetHidesAnotherWorkspacesMessage(t *testing.T) {
	for name, workspaceID := range map[string]int64{"through one's own Workspace": fixtures.AcmeID, "through the other one": fixtures.GlobexID} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteCapturedMessagesGetParams{WorkspaceID: eid(workspaceID), CapturedMessageID: eid(fixtures.CapturedMessageGlobexWelcomeID)}

			_, err := john.SiteCapturedMessagesGet(t.Context(), params)

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
		})
	}
}

func TestSiteCapturedMessagesDeleteLeavesAnotherWorkspacesMessage(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteCapturedMessagesDeleteParams{WorkspaceID: eid(fixtures.AcmeID), CapturedMessageID: eid(fixtures.CapturedMessageGlobexWelcomeID)}

	err := john.SiteCapturedMessagesDelete(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	stored := capturedMessageIDs(t, env, fixtures.GlobexID)
	assert.Equal(t, []int64{fixtures.CapturedMessageGlobexWelcomeID, fixtures.CapturedMessageGlobexNewsletterID}, stored)
}

// Any member deletes one, and the others stay.
func TestSiteCapturedMessagesDelete(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteCapturedMessagesDeleteParams{WorkspaceID: eid(fixtures.GlobexID), CapturedMessageID: eid(fixtures.CapturedMessageGlobexWelcomeID)}

	err := mary.SiteCapturedMessagesDelete(t.Context(), params)

	require.NoError(t, err)
	stored := capturedMessageIDs(t, env, fixtures.GlobexID)
	assert.Equal(t, []int64{fixtures.CapturedMessageGlobexNewsletterID}, stored)
}

// Deleting them all empties the member's own Workspace, and touches no other's.
func TestSiteCapturedMessagesDeleteAll(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteCapturedMessagesDeleteAllParams{WorkspaceID: eid(fixtures.GlobexID)}

	err := mary.SiteCapturedMessagesDeleteAll(t.Context(), params)

	require.NoError(t, err)
	globex := capturedMessageIDs(t, env, fixtures.GlobexID)
	assert.Empty(t, globex)
	acme := capturedMessageIDs(t, env, fixtures.AcmeID)
	assert.Equal(t, []int64{fixtures.CapturedMessageAcmeArchivedInboxID}, acme)
}

func TestSiteCapturedMessagesDeleteAllIsRefusedToAnOutsider(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteCapturedMessagesDeleteAllParams{WorkspaceID: eid(fixtures.GlobexID)}

	err := john.SiteCapturedMessagesDeleteAll(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	stored := capturedMessageIDs(t, env, fixtures.GlobexID)
	assert.Equal(t, []int64{fixtures.CapturedMessageGlobexWelcomeID, fixtures.CapturedMessageGlobexNewsletterID}, stored)
}
