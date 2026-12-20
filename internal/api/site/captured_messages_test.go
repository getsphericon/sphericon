package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteCapturedMessageIsReadInFullByAnyMember(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)

	out, err := mary.SiteCapturedMessagesGet(t.Context(), siteapi.SiteCapturedMessagesGetParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), CapturedMessageId: idStr(fixtures.CapturedMessageGlobexWelcomeID),
	})
	require.NoError(t, err)

	msg := out
	assert.Equal(t, fixtures.CapturedMessageGlobexWelcomeSubject, msg.Subject)
	assert.Contains(t, msg.HTML, "start here")
	assert.Equal(t, "Welcome, start here: https://globex.test/start", msg.Text)
	assert.Equal(t, []string{"https://globex.test/start"}, msg.Links)
	headerNames := lo.Map(msg.Headers, func(h siteapi.SiteCapturedMessageHeader, _ int) string { return h.Name })
	assert.Equal(t, []string{"From", "To", "Subject"}, headerNames)
}

func TestSiteCapturedMessagesListLeavesTheContentOut(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)

	out, err := jane.SiteCapturedMessagesList(t.Context(), siteapi.SiteCapturedMessagesListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID)})
	require.NoError(t, err)

	page := out
	require.NotEmpty(t, page.Items)
	assert.Equal(t, fixtures.CapturedMessageGlobexWelcomeSubject, page.Items[0].Subject)
}

func TestSiteCapturedMessageOfAnotherWorkspaceIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, read := john.SiteCapturedMessagesGet(t.Context(), siteapi.SiteCapturedMessagesGetParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), CapturedMessageId: idStr(fixtures.CapturedMessageGlobexWelcomeID),
	})
	del := john.SiteCapturedMessagesDelete(t.Context(), siteapi.SiteCapturedMessagesDeleteParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), CapturedMessageId: idStr(fixtures.CapturedMessageGlobexWelcomeID),
	})
	_, foreign := john.SiteCapturedMessagesGet(t.Context(), siteapi.SiteCapturedMessagesGetParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), CapturedMessageId: idStr(fixtures.CapturedMessageGlobexWelcomeID),
	})

	testhelper.SiteRefusal(t, read, http.StatusNotFound)
	testhelper.SiteRefusal(t, del, http.StatusNotFound)
	testhelper.SiteRefusal(t, foreign, http.StatusNotFound, "a non-member gets nothing")
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	_, err := jane.SiteCapturedMessagesGet(t.Context(), siteapi.SiteCapturedMessagesGetParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), CapturedMessageId: idStr(fixtures.CapturedMessageGlobexWelcomeID),
	})
	assert.NoError(t, err, "the message survived")
}

func TestSiteCapturedMessageIsDeletedByAnyMember(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteCapturedMessagesDeleteParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), CapturedMessageId: idStr(fixtures.CapturedMessageGlobexWelcomeID),
	}

	out := mary.SiteCapturedMessagesDelete(t.Context(), params)
	again := mary.SiteCapturedMessagesDelete(t.Context(), params)

	require.NoError(t, out)
	testhelper.SiteRefusal(t, again, http.StatusNotFound)
	page, err := mary.SiteCapturedMessagesList(t.Context(), siteapi.SiteCapturedMessagesListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID)})
	require.NoError(t, err)
	remaining := lo.Map(page.Items, func(m siteapi.SiteCapturedMessageSummary, _ int) int64 { return testhelper.Key(m.ID) })
	assert.Equal(t, []int64{fixtures.CapturedMessageGlobexNewsletterID}, remaining, "the other one stays")
}

func TestSiteCapturedMessagesAreAllDeletedForTheOwnWorkspaceOnly(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	out := mary.SiteCapturedMessagesDeleteAll(t.Context(), siteapi.SiteCapturedMessagesDeleteAllParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID)})
	denied := john.SiteCapturedMessagesDeleteAll(t.Context(), siteapi.SiteCapturedMessagesDeleteAllParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID)})

	require.NoError(t, out)
	testhelper.SiteRefusal(t, denied, http.StatusNotFound)
	own, err := mary.SiteCapturedMessagesList(t.Context(), siteapi.SiteCapturedMessagesListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID)})
	require.NoError(t, err)
	assert.Empty(t, own.Items)
	other, err := john.SiteCapturedMessagesList(t.Context(), siteapi.SiteCapturedMessagesListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	untouched := lo.Map(other.Items, func(m siteapi.SiteCapturedMessageSummary, _ int) int64 { return testhelper.Key(m.ID) })
	assert.Equal(t, []int64{fixtures.CapturedMessageAcmeArchivedInboxID}, untouched, "Acme's message is untouched")
}
