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

// The Preview of a message being edited is its document, style and preview text through the render a
// save runs, the Brand kit's style when it names none, shown with the sample data of a Test send
// (ADR 0218, ADR 0256). The preview itself stores nothing.
func TestSiteEmailPreviewRendersTheContentInItsStyleWithSampleData(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	doc := `[{"type":"heading","props":{"level":2},"content":[{"type":"text","text":"Hello ","styles":{}},{"type":"variable","props":{"name":"first_name"}}]},` +
		`{"type":"button","props":{"text":"Shop the sale","url":"https://shop.example/?ref={{ email }}"}}]`

	brandAccent := env.Unscoped.BrandKit.GetX(ctx, fixtures.BrandKitInitechID).AccentColor

	for _, tc := range []struct {
		name, email, accent string
		workspaceID         siteapi.EntityId
		style               siteapi.OptMessageStyleInput
	}{
		{"with its own style", fixtures.MemberMaryEmail, string(springStyle.AccentColor), testhelper.EID[siteapi.EntityId](fixtures.AcmeID), siteapi.NewOptMessageStyleInput(siteapi.MessageStyleInput(springStyle))},
		{"in the Brand kit's style", fixtures.InitechCoOwnerOwenEmail, brandAccent, testhelper.EID[siteapi.EntityId](fixtures.InitechID), siteapi.OptMessageStyleInput{}},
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
			assert.Contains(t, preview.Body, "Hello Alex</h2>", "with the sample data of a Test send")
			assert.Contains(t, preview.Body, tc.accent, "in the style it applies")
			assert.Contains(t, preview.Body, "Shop the sale", "the document's button")
			assert.Contains(t, preview.Body, "Our spring sale starts today", "the preview text")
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

// The Preview shows what the send renders (ADR 0256): the footer with the Postal address a send
// would add, the wrapped links and the pixel, and it records nothing.
func TestSiteEmailPreviewShowsTheFooterAndTheTokensASendRenders(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspaceID := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	messagesBefore := env.Unscoped.OutboundMessage.Query().IDsX(ctx)
	eventsBefore := env.Unscoped.Event.Query().IDsX(ctx)
	templatesBefore := listTemplates(ctx, t, c, workspaceID)

	preview, err := c.SiteEmailPreviewRender(ctx, &siteapi.SitePreviewEmailInput{
		Doc: testhelper.Blocks[[]siteapi.EmailBlock](t, `[{"type":"button","props":{"text":"Shop","url":"https://shop.example/sale"}}]`),
	}, siteapi.SiteEmailPreviewRenderParams{WorkspaceId: workspaceID})

	require.NoError(t, err)
	assert.Contains(t, preview.Body, "nsubscribe", "the footer's unsubscribe line")
	assert.Contains(t, preview.Body, "100 Market Street", "the Postal address")
	assert.Regexp(t, `/e/o/[A-Za-z0-9_.-]+`, preview.Body, "the pixel")
	assert.Regexp(t, `/e/c/[A-Za-z0-9_.-]+`, preview.Body, "the wrapped link")
	templatesAfter := listTemplates(ctx, t, c, workspaceID)
	messagesAfter := env.Unscoped.OutboundMessage.Query().IDsX(ctx)
	eventsAfter := env.Unscoped.Event.Query().IDsX(ctx)
	assert.Equal(t, templatesBefore, templatesAfter)
	assert.ElementsMatch(t, messagesBefore, messagesAfter)
	assert.ElementsMatch(t, eventsBefore, eventsAfter)
}
