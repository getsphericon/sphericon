package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// Every broadcast operation is workspace-scoped: a foreign workspaceID is a 404, a
// non-numeric id a 400, an unknown or foreign-workspace id a 404.
func TestSiteBroadcastsErrorBranches(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	acme, foreign := testhelper.EID[siteapi.EntityID](fixtures.AcmeID), testhelper.EID[siteapi.EntityID](fixtures.GlobexID)
	draft := idStr(fixtures.BroadcastDraftID)
	missing := idStr(99999)
	// Every Schedule below is refused before its revision is read: foreign, missing or sending.
	when := siteapi.SiteScheduleBroadcastInput{Revision: 1, Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))}
	testSend := siteapi.SiteTestSendEmailBroadcastInput{Email: "preview@example.com"}
	// A whole update body, the draft's as read, for the updates below that name another broadcast.
	edit := testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastDraftID, nil)

	t.Run("foreign workspace", func(t *testing.T) {
		_, err := c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{Name: "x", Content: testhelper.SiteEmailContent(siteapi.EmailBroadcastContentInput{}), SegmentID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.SegmentAllContactsAcmeID))}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: foreign})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		_, err = c.SiteEmailBroadcastsGet(ctx, siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: foreign, BroadcastID: draft})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		_, err = c.SiteEmailBroadcastsUpdate(ctx, edit, siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: foreign, BroadcastID: draft})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		_, err = c.SiteBroadcastsArchive(ctx, siteapi.SiteBroadcastsArchiveParams{WorkspaceID: foreign, BroadcastID: draft})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		_, err = c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(draft)))}, siteapi.SiteBroadcastsSendParams{WorkspaceID: foreign, BroadcastID: draft})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		_, err = c.SiteBroadcastsSchedule(ctx, &when, siteapi.SiteBroadcastsScheduleParams{WorkspaceID: foreign, BroadcastID: draft})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		_, err = c.SiteEmailBroadcastsTestSend(ctx, &testSend, siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceID: foreign, BroadcastID: draft})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
	})

	t.Run("unknown id", func(t *testing.T) {
		_, err := c.SiteEmailBroadcastsGet(ctx, siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: acme, BroadcastID: missing})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		_, err = c.SiteEmailBroadcastsUpdate(ctx, edit, siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: acme, BroadcastID: missing})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		_, err = c.SiteBroadcastsArchive(ctx, siteapi.SiteBroadcastsArchiveParams{WorkspaceID: acme, BroadcastID: missing})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		_, err = c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(missing)))}, siteapi.SiteBroadcastsSendParams{WorkspaceID: acme, BroadcastID: missing})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		_, err = c.SiteBroadcastsSchedule(ctx, &when, siteapi.SiteBroadcastsScheduleParams{WorkspaceID: acme, BroadcastID: missing})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		_, err = c.SiteEmailBroadcastsTestSend(ctx, &testSend, siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceID: acme, BroadcastID: missing})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)

		// A broadcast of another workspace is invisible too, and stays kept.
		_, err = c.SiteEmailBroadcastsGet(ctx, siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: acme, BroadcastID: idStr(fixtures.BroadcastGlobexID)})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		_, err = c.SiteBroadcastsArchive(ctx, siteapi.SiteBroadcastsArchiveParams{WorkspaceID: acme, BroadcastID: idStr(fixtures.BroadcastGlobexID)})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		kept, err := env.Unscoped.Broadcast.Query().Where(broadcast.ID(fixtures.BroadcastGlobexID), broadcast.ArchivedAtIsNil()).Exist(ctx)
		require.NoError(t, err)
		assert.True(t, kept)
	})

	t.Run("invalid segment and integration references are 400", func(t *testing.T) {
		bad := siteapi.NewOptNilEntityID(testhelper.EID[siteapi.EntityID](99999999)) // no such row in any workspace
		_, err := c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{Name: "x", Content: testhelper.SiteEmailContent(siteapi.EmailBroadcastContentInput{}), SegmentID: siteapi.NewOptEntityID(bad.Value)}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: acme})
		testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		_, err = c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{Name: "x", Content: testhelper.SiteEmailContent(siteapi.EmailBroadcastContentInput{}), IntegrationID: bad, SegmentID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.SegmentAllContactsAcmeID))}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: acme})
		testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		_, err = c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(draft), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
			in.SegmentID = siteapi.NewNilEntityID(bad.Value)
		}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: acme, BroadcastID: draft})
		testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		_, err = c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(draft), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
			in.IntegrationID = siteapi.NewNilEntityID(bad.Value)
		}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: acme, BroadcastID: draft})
		testhelper.SiteRefusal(t, err, http.StatusBadRequest)
		_, err = c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{Name: "ok", Content: testhelper.SiteEmailContent(siteapi.EmailBroadcastContentInput{}), SegmentID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.SegmentAllContactsAcmeID))}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: acme})
		require.NoError(t, err)

		stored, err := env.Unscoped.Broadcast.Query().Where(broadcast.WorkspaceID(fixtures.AcmeID), broadcast.NameIn("x", "ok")).
			Select(broadcast.FieldName).Strings(ctx)
		require.NoError(t, err)
		assert.Equal(t, []string{"ok"}, stored, "rejected creates persisted nothing")
	})

	t.Run("state machine conflicts are 409", func(t *testing.T) {
		sending := idStr(fixtures.BroadcastSendingID)
		_, err := c.SiteBroadcastsSchedule(ctx, &when, siteapi.SiteBroadcastsScheduleParams{WorkspaceID: acme, BroadcastID: sending})
		testhelper.SiteRefusal(t, err, http.StatusConflict)
		_, err = c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(idStr(fixtures.BroadcastSentID))))}, siteapi.SiteBroadcastsSendParams{WorkspaceID: acme, BroadcastID: idStr(fixtures.BroadcastSentID)})
		testhelper.SiteRefusal(t, err, http.StatusConflict)
		stored, err := env.Unscoped.Broadcast.Get(ctx, fixtures.BroadcastSendingID)
		require.NoError(t, err)
		assert.Equal(t, sendstate.Sending, stored.SendState)
	})
}

// SqLists holds six Broadcasts, listed newest first: the three SMS ones, the Telegram one, the two email ones.
func TestSiteBroadcastsListPaginatesAndRequiresAuth(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.SqOwnerEmail)
	ctx := t.Context()
	sq := testhelper.EID[siteapi.EntityID](fixtures.SqListsID)

	page, err := c.SiteBroadcastsList(ctx, siteapi.SiteBroadcastsListParams{
		WorkspaceID: sq, Page: siteapi.NewOptInt32(2), PageSize: siteapi.NewOptInt32(2),
	})
	require.NoError(t, err)

	assert.Equal(t, []int64{fixtures.BroadcastSqListsSmsOneID, fixtures.BroadcastSqListsTelegramID}, broadcastIDs(page.Items), "the third and fourth Broadcasts")
	assert.EqualValues(t, 2, page.Page)
	assert.EqualValues(t, 6, page.TotalItems)
	assert.EqualValues(t, 3, page.TotalPages)

	_, err = c.SiteBroadcastsList(ctx, siteapi.SiteBroadcastsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GlobexID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	_, err = env.SiteAnonymous(t).SiteBroadcastsList(ctx, siteapi.SiteBroadcastsListParams{WorkspaceID: sq})
	require.Error(t, err)
}

func TestSiteBroadcastsTestSendDeliversPreview(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	_, err := c.SiteEmailBroadcastsTestSend(ctx, &siteapi.SiteTestSendEmailBroadcastInput{Email: "preview@example.com"},
		siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: idStr(fixtures.BroadcastDraftID)})
	require.NoError(t, err)

	msgs := env.CustomerMail.Messages()
	recipients := testhelper.MailRecipients(msgs)
	require.Equal(t, []string{"preview@example.com"}, recipients)
}
