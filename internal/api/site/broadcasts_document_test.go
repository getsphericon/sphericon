package site_test

import (
	"net/http"
	"testing"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/emaildoc"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteBroadcastsSaveADocumentWithItsBody(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := siteapi.EntityId(fixtures.AcmeID)

	created, err := c.SiteBroadcastsCreate(ctx, &siteapi.CreateBroadcastInput{
		Name:      "Authored",
		Content:   testhelper.SiteEmail(siteapi.EmailBroadcastContentInput{Subject: siteapi.NewOptString("Hi {{ first_name }}"), Doc: siteapi.NewOptEditorDocument(testhelper.ParagraphDoc("Hello {{ first_name }}"))}),
		SegmentId: siteapi.NewOptEntityId(fixtures.SegmentAllContactsAcmeID),
	}, siteapi.SiteBroadcastsCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	res := created
	assert.Contains(t, testhelper.SiteEmailOf(res).Body, "Hello {{ first_name }}")
	assert.False(t, testhelper.SiteEmailOf(res).Doc.Null, "the response carries the document")
	assert.Equal(t, emaildoc.EditorVersion(), res.EditorVersion.Value)

	row := env.DB.Broadcast.GetX(ctx, int64(res.ID))
	assert.Equal(t, testhelper.SiteEmailOf(res).Body, *row.Body)
	assert.JSONEq(t, `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Hello {{ first_name }}"}]}]}`, string(row.Doc))
	require.NotNil(t, row.EditorVersion)

	// Saving another document rebuilds the body.
	updated, err := c.SiteBroadcastsUpdate(ctx, testhelper.SiteEdit(ctx, t, c, fixtures.AcmeID, int64(res.ID), func(in *siteapi.SiteUpdateBroadcastInput) {
		testhelper.SiteEmailIn(in).Doc = siteapi.NewNilEditorDocument(testhelper.ParagraphDoc("Second"))
	}), siteapi.SiteBroadcastsUpdateParams{WorkspaceId: workspaceID, ID: res.ID})
	require.NoError(t, err)
	upd := updated
	assert.Contains(t, testhelper.SiteEmailOf(upd).Body, "Second")
	assert.NotContains(t, testhelper.SiteEmailOf(upd).Body, "Hello")

	// A rename writes the document back as read: it stays.
	_, err = c.SiteBroadcastsUpdate(ctx, testhelper.SiteEdit(ctx, t, c, fixtures.AcmeID, int64(res.ID), func(in *siteapi.SiteUpdateBroadcastInput) {
		in.Name = "Renamed"
	}), siteapi.SiteBroadcastsUpdateParams{WorkspaceId: workspaceID, ID: res.ID})
	require.NoError(t, err)
	assert.NotEmpty(t, env.DB.Broadcast.GetX(ctx, int64(res.ID)).Doc)

	// A null document writes the body as HTML and clears the document and its editor version.
	cleared, err := c.SiteBroadcastsUpdate(ctx, testhelper.SiteEdit(ctx, t, c, fixtures.AcmeID, int64(res.ID), func(in *siteapi.SiteUpdateBroadcastInput) {
		testhelper.SiteEmailIn(in).Body = "<p>Plain</p>"
		testhelper.SiteEmailIn(in).Doc = siteapi.NilEditorDocument{Null: true}
	}), siteapi.SiteBroadcastsUpdateParams{WorkspaceId: workspaceID, ID: res.ID})
	require.NoError(t, err)
	clr := cleared
	assert.True(t, testhelper.SiteEmailOf(clr).Doc.Null, "the response carries no document")
	assert.True(t, clr.EditorVersion.Null)
	row = env.DB.Broadcast.GetX(ctx, int64(res.ID))
	assert.Empty(t, row.Doc)
	assert.Nil(t, row.EditorVersion)
	assert.Equal(t, "<p>Plain</p>", *row.Body)
}

func TestSiteBroadcastsRefuseADocumentThatCannotBeRendered(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := siteapi.EntityId(fixtures.AcmeID)
	draft := env.DB.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)

	badLevel := map[string]jx.Raw{
		"type":    jx.Raw(`"doc"`),
		"content": jx.Raw(`[{"type":"heading","attrs":{"level":9},"content":[{"type":"text","text":"x"}]}]`),
	}
	_, err := c.SiteBroadcastsCreate(ctx, &siteapi.CreateBroadcastInput{
		Name:      "Bad",
		Content:   testhelper.SiteEmail(siteapi.EmailBroadcastContentInput{Doc: siteapi.NewOptEditorDocument(badLevel)}),
		SegmentId: siteapi.NewOptEntityId(fixtures.SegmentAllContactsAcmeID),
	}, siteapi.SiteBroadcastsCreateParams{WorkspaceId: workspaceID})
	refused := testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Contains(t, refused.Detail.Value, "level")
	stored := env.DB.Broadcast.Query().Where(broadcast.Name("Bad")).IDsX(ctx)
	assert.Empty(t, stored, "nothing is stored")

	_, err = c.SiteBroadcastsUpdate(ctx, testhelper.SiteEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastDraftID, func(in *siteapi.SiteUpdateBroadcastInput) {
		in.Name = "Renamed"
		testhelper.SiteEmailIn(in).Doc = siteapi.NewNilEditorDocument(map[string]jx.Raw{"type": jx.Raw(`"nope"`)})
	}), siteapi.SiteBroadcastsUpdateParams{WorkspaceId: workspaceID, ID: idStr(fixtures.BroadcastDraftID)})
	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)
	after := env.DB.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
	assert.Equal(t, draft.Name, after.Name, "nothing is stored")
	assert.Equal(t, draft.Body, after.Body)
}

// A create carries a body or a document, never both. An update writes the content whole (ADR 0203),
// so it carries both: the document wins and the body is rendered from it.
func TestSiteBroadcastsBodyBesideADocument(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	_, err := c.SiteBroadcastsCreate(ctx, &siteapi.CreateBroadcastInput{
		Name:      "Both",
		Content:   testhelper.SiteEmail(siteapi.EmailBroadcastContentInput{Body: siteapi.NewOptString("<p>x</p>"), Doc: siteapi.NewOptEditorDocument(testhelper.ParagraphDoc("x"))}),
		SegmentId: siteapi.NewOptEntityId(fixtures.SegmentAllContactsAcmeID),
	}, siteapi.SiteBroadcastsCreateParams{WorkspaceId: fixtures.AcmeID})
	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)

	res, err := c.SiteBroadcastsUpdate(ctx, testhelper.SiteEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastDraftID, func(in *siteapi.SiteUpdateBroadcastInput) {
		testhelper.SiteEmailIn(in).Body = "<p>Stale body</p>"
		testhelper.SiteEmailIn(in).Doc = siteapi.NewNilEditorDocument(testhelper.ParagraphDoc("From the document"))
	}), siteapi.SiteBroadcastsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: idStr(fixtures.BroadcastDraftID)})
	require.NoError(t, err)
	assert.Contains(t, testhelper.SiteEmailOf(res).Body, "From the document")
	assert.NotContains(t, testhelper.SiteEmailOf(res).Body, "Stale body")
	assert.False(t, testhelper.SiteEmailOf(res).Doc.Null, "the document is stored")
}

func TestSiteBroadcastsWithoutADocumentStayHTMLOnly(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	got, err := c.SiteBroadcastsGet(ctx, siteapi.SiteBroadcastsGetParams{WorkspaceId: fixtures.AcmeID, ID: idStr(fixtures.BroadcastDraftID)})
	require.NoError(t, err)
	res := got
	assert.True(t, testhelper.SiteEmailOf(res).Doc.Null)
	assert.Empty(t, env.DB.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).Doc)
}

// A Broadcast written in the editor is previewed from the body the server built: the test send
// delivers it with sample merge data.
func TestSiteBroadcastsTestSendDeliversTheMessageBuiltFromADocument(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteBroadcastsTestSend(t.Context(), &siteapi.TestSendBroadcastInput{Email: siteapi.NewOptEmailAddress("preview@example.com")},
		siteapi.SiteBroadcastsTestSendParams{WorkspaceId: fixtures.AcmeID, ID: idStr(fixtures.BroadcastAuthoredID)})
	require.NoError(t, err)

	msgs := env.CustomerMail.Messages()
	recipients := testhelper.MailRecipients(msgs)
	require.Equal(t, []string{"preview@example.com"}, recipients)
	assert.Contains(t, msgs[0].HTML, "What is new")
	assert.Contains(t, msgs[0].HTML, "Browse courses")
	assert.NotContains(t, msgs[0].HTML, "<script")
}
