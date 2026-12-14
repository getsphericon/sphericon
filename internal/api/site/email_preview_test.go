package site_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// listTemplates is the first page of the Workspace's Templates, as the console lists them.
func listTemplates(ctx context.Context, t *testing.T, c *siteapi.Client, workspaceID siteapi.EntityId) []siteapi.SiteEmailTemplateResource {
	t.Helper()
	page, err := c.SiteTemplatesList(ctx, siteapi.SiteTemplatesListParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	return page.Items
}

// The Preview of a message being edited is the body a save of the same content stores (ADR 0218):
// its document, style and preview text through the same render, the Brand kit's style when it names
// none. The preview itself stores nothing.
func TestSiteEmailPreviewIsTheBodyASaveStores(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	doc := `[{"type":"heading","props":{"level":2},"content":[{"type":"text","text":"Hello ","styles":{}},{"type":"variable","props":{"name":"first_name"}}]},` +
		`{"type":"button","props":{"text":"Shop the sale","url":"https://shop.example/?ref={{ email }}"}}]`

	for _, tc := range []struct {
		name, email string
		workspaceID siteapi.EntityId
		style       siteapi.OptMessageStyleInput
	}{
		{"with its own style", fixtures.MemberMaryEmail, testhelper.EID[siteapi.EntityId](fixtures.AcmeID), siteapi.NewOptMessageStyleInput(siteapi.MessageStyleInput(springStyle))},
		{"in the Brand kit's style", fixtures.InitechCoOwnerOwenEmail, testhelper.EID[siteapi.EntityId](fixtures.InitechID), siteapi.OptMessageStyleInput{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := env.SiteActor(t, tc.email)
			before := listTemplates(ctx, t, c, tc.workspaceID)

			preview, err := c.SiteEmailPreviewRender(ctx, &siteapi.SitePreviewEmailInput{
				PreviewText: siteapi.NewOptPreviewText("Our spring sale starts today"),
				Style:       tc.style,
				Doc:         testhelper.Blocks[[]siteapi.EmailBlock](t, doc),
			}, siteapi.SiteEmailPreviewRenderParams{WorkspaceId: tc.workspaceID})
			require.NoError(t, err)

			after := listTemplates(ctx, t, c, tc.workspaceID)
			assert.Equal(t, before, after, "a preview stores nothing")
			saved, err := c.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{
				Purpose:     siteapi.TemplatePurposeMarketing,
				Name:        "Previewed",
				PreviewText: siteapi.NewOptPreviewText("Our spring sale starts today"),
				Style:       tc.style,
				Doc:         testhelper.SiteBlocks(t, doc),
			}, siteapi.SiteTemplatesCreateParams{WorkspaceId: tc.workspaceID})
			require.NoError(t, err)
			assert.Equal(t, saved.Body, preview.Body)
			assert.Contains(t, preview.Body, "Hello {{ first_name }}</h2>")
		})
	}
}

// An invalid document is refused as a save refuses it, with every reason under its path in the
// write, and so is a style outside the contract's rules; nothing is stored.
func TestSiteEmailPreviewRefusesAnInvalidDocumentWithEveryReason(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	before := listTemplates(ctx, t, c, testhelper.EID[siteapi.EntityId](fixtures.AcmeID))
	teal := springStyle
	teal.AccentColor = "teal"

	_, err := c.SiteEmailPreviewRender(ctx, &siteapi.SitePreviewEmailInput{
		Doc: testhelper.Blocks[[]siteapi.EmailBlock](t,
			`[{"type":"heading","props":{"level":4}},{"type":"button","props":{"text":"Go","url":"javascript:alert(1)"}}]`),
	}, siteapi.SiteEmailPreviewRenderParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/doc/0/props/level")
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/doc/1/props/url")

	_, err = c.SiteEmailPreviewRender(ctx, &siteapi.SitePreviewEmailInput{
		Style: siteapi.NewOptMessageStyleInput(siteapi.MessageStyleInput(teal)),
		Doc:   testhelper.Blocks[[]siteapi.EmailBlock](t, testhelper.ParagraphBlocks("Hello")),
	}, siteapi.SiteEmailPreviewRenderParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	styleRefused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(styleRefused.Errors), "/style/accentColor")
	after := listTemplates(ctx, t, c, testhelper.EID[siteapi.EntityId](fixtures.AcmeID))
	assert.Equal(t, before, after, "nothing is stored")
}

// Only a Member of the Workspace may preview in it: anyone else finds no such Workspace.
func TestSiteEmailPreviewIsForMembersOfTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	outsider := env.SiteActor(t, fixtures.OutsiderOscarEmail)

	_, err := outsider.SiteEmailPreviewRender(t.Context(), &siteapi.SitePreviewEmailInput{
		Doc: testhelper.Blocks[[]siteapi.EmailBlock](t, testhelper.ParagraphBlocks("Hello")),
	}, siteapi.SiteEmailPreviewRenderParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}
