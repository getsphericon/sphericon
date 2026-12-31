package site_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An email Broadcast is its subject, preview text, style and document (ADR 0218); the server renders
// its body from them in the save, and a read gives back what was written with that body.
func TestSiteBroadcastsSaveADocumentWithItsStylePreviewTextAndBody(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	doc := `[{"type":"heading","props":{"level":2},"content":[{"type":"text","text":"Hello ","styles":{}},{"type":"variable","props":{"name":"first_name"}}]},` +
		`{"type":"button","props":{"text":"Shop the sale","url":"https://shop.example/?ref={{ email }}"}}]`

	created, err := c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{
		Name: "Authored",
		Variants: testhelper.SiteEmailVariants(siteapi.EmailBroadcastVariantInput{
			Subject:     siteapi.NewOptString("Hi {{ first_name }}"),
			PreviewText: siteapi.NewOptPreviewText("Our spring sale starts today"),
			Style:       siteapi.NewOptMessageStyleInput(siteapi.MessageStyleInput(springStyle)),
			Doc:         testhelper.Blocks[[]siteapi.EmailBlock](t, doc),
		}),
		SegmentID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.SegmentAllContactsAcmeID)),
	}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)

	assert.Equal(t, "Our spring sale starts today", created.Variants[0].PreviewText)
	assert.Equal(t, springStyle, created.Variants[0].Style)
	assert.Contains(t, created.Variants[0].Body, "Hello {{ first_name }}</h2>")
	assert.Contains(t, created.Variants[0].Body, "font-family:Georgia, serif")
	assert.Contains(t, created.Variants[0].Body, `href="https://shop.example/?ref={{ email }}"`)
	assert.Contains(t, created.Variants[0].Body, "Our spring sale starts today")
	read, err := c.SiteEmailBroadcastsGet(ctx, siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: workspaceID, BroadcastID: created.ID})
	require.NoError(t, err)
	assert.Equal(t, created.Variants[0].Body, read.Variants[0].Body)
	written, err := json.Marshal(read.Variants[0].Doc)
	require.NoError(t, err)
	assert.JSONEq(t, doc, string(written))

	// Another document renders the body again, in the style and with the preview text stored.
	updated, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(created.ID), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Variants[0].Doc = testhelper.SiteBlocks(t, testhelper.ParagraphBlocks("Second"))
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: workspaceID, BroadcastID: created.ID})
	require.NoError(t, err)
	assert.Contains(t, updated.Variants[0].Body, "Second")
	assert.NotContains(t, updated.Variants[0].Body, "Shop the sale")
	assert.Contains(t, updated.Variants[0].Body, "Our spring sale starts today")
	assert.Contains(t, updated.Variants[0].Body, "font-family:Verdana, sans-serif")

	// A null document keeps the stored one and the body rendered from it; the body the content
	// takes with the read is not read (ADR 0206).
	kept, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(created.ID), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Variants[0].Body = []byte(`"<p>Stale</p>"`)
		in.Variants[0].Doc = siteapi.OptNilEmailBlockArray{Set: true, Null: true}
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: workspaceID, BroadcastID: created.ID})
	require.NoError(t, err)
	assert.NotNil(t, kept.Variants[0].Doc, "the response carries the document")
	assert.Equal(t, updated.Variants[0].Body, kept.Variants[0].Body)
	assert.NotContains(t, kept.Variants[0].Body, "Stale")
}

// The read sent back as it is changes nothing: the revision and the body stay (ADR 0119).
func TestSiteBroadcastsSavedAgainIsNoChange(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	get := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: idStr(fixtures.BroadcastAuthoredID)}
	read, err := c.SiteEmailBroadcastsGet(ctx, get)
	require.NoError(t, err)

	again := testhelper.Resend[siteapi.SiteUpdateEmailBroadcastInput](t, read)
	saved, err := c.SiteEmailBroadcastsUpdate(ctx, &again, siteapi.SiteEmailBroadcastsUpdateParams(get))

	require.NoError(t, err)
	assert.Equal(t, read.Revision, saved.Revision)
	assert.Equal(t, read.Variants[0].Body, saved.Variants[0].Body)
}

// A Broadcast made without a style takes the Workspace's Brand kit, which the frontend's create
// does: it names no content.
func TestSiteBroadcastsWithoutAStyleTakeTheBrandKits(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.InitechCoOwnerOwenEmail)

	created, err := c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{Name: "Branded"},
		siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.InitechID)})
	require.NoError(t, err)

	kit := getBrandKit(t, c, testhelper.EID[siteapi.EntityID](fixtures.InitechID))
	assert.Equal(t, testhelper.SiteKitStyle(kit), created.Variants[0].Style)
	assert.Empty(t, created.Variants[0].Body, "nothing is written yet")
	assert.Nil(t, created.Variants[0].Doc)
}

// An invalid document or style is refused with every reason, each under its path in the write
// (within its `content`), and nothing is stored (ADR 0040): nothing is repaired.
func TestSiteBroadcastsRefuseAnInvalidDocumentWithEveryReason(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	draft := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
	content := env.VariantOf(ctx, fixtures.BroadcastDraftID)

	_, err := c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{
		Name: "Bad",
		Variants: testhelper.SiteEmailVariants(siteapi.EmailBroadcastVariantInput{
			Doc: testhelper.Blocks[[]siteapi.EmailBlock](t, `[{"type":"heading","props":{"level":4}},{"type":"button","props":{"text":"Go","url":"javascript:alert(1)"}}]`),
		}),
		SegmentID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.SegmentAllContactsAcmeID)),
	}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: workspaceID})
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(refused.Fields), "variants[0].doc[0].props.level")
	assert.Contains(t, map[string]string(refused.Fields), "variants[0].doc[1].props.url")
	assert.Empty(t, env.Unscoped.Broadcast.Query().Where(broadcast.Name("Bad")).IDsX(ctx), "nothing is stored")

	teal := springStyle
	teal.AccentColor = "teal"
	_, err = c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastDraftID, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Name = "Renamed"
		in.Variants[0].Doc = testhelper.SiteBlocks(t, `[{"type":"table"}]`)
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: workspaceID, BroadcastID: idStr(fixtures.BroadcastDraftID)})
	refused = testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(refused.Fields), "variants[0].doc[0].type")
	// A style is held to the contract's rules, as the Brand kit's.
	_, err = c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastDraftID, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Name = "Renamed"
		in.Variants[0].Style = siteapi.MessageStyleInput(teal)
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: workspaceID, BroadcastID: idStr(fixtures.BroadcastDraftID)})
	refused = testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(refused.Fields), "variants[0].style.accentColor")
	after := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
	assert.Equal(t, draft.Name, after.Name, "nothing is stored")
	assert.Equal(t, content.Body, env.VariantOf(ctx, fixtures.BroadcastDraftID).Body)
}

// A Broadcast written in the editor is tried out from the body the server built: the test send
// delivers it with sample merge data, its preview text the hidden preheader of the HTML and left
// out of the text part.
func TestSiteBroadcastsTestSendDeliversTheMessageBuiltFromADocument(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteEmailBroadcastsTestSend(t.Context(), &siteapi.SiteTestSendEmailBroadcastInput{Email: "preview@example.com"},
		siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: idStr(fixtures.BroadcastAuthoredID)})
	require.NoError(t, err)

	msgs := env.CustomerMail.Messages()
	recipients := testhelper.MailRecipients(msgs)
	require.Equal(t, []string{"preview@example.com"}, recipients)
	assert.Contains(t, msgs[0].HTML, "What is new")
	assert.Contains(t, msgs[0].HTML, "Browse courses")
	assert.Contains(t, msgs[0].HTML, "Three new courses, hands-on projects inside")
	assert.Contains(t, msgs[0].Text, "What is new")
	assert.NotContains(t, msgs[0].Text, "Three new courses, hands-on projects inside")
	assert.NotContains(t, msgs[0].HTML, "<script")
}
