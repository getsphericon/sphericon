package site_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// springStyle is a style of a message's own, unlike any Brand kit of the fixtures.
var springStyle = siteapi.MessageStyle{
	BackgroundColor: "#fdf6e3", TextColor: "#222222", AccentColor: "#cc3300", ButtonTextColor: "#fffff0",
	HeadingFont: "Georgia, serif", BodyFont: "Verdana, sans-serif", ButtonRadius: 8,
}

// A Template is its subject, preview text, style and document (ADR 0218); the server renders its
// body from them in the save, and a read gives back what was written with that body.
func TestSiteTemplatesSaveADocumentWithItsStylePreviewTextAndBody(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := acme()
	doc := `[{"type":"heading","props":{"level":2},"content":[{"type":"text","text":"Hello ","styles":{}},{"type":"variable","props":{"name":"first_name"}}]},
		{"type":"button","props":{"text":"Shop the sale","url":"https://shop.example/?ref={{ email }}"}}]`

	res, err := c.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{
		Purpose:     siteapi.TemplatePurposeMarketing,
		Name:        "Authored",
		Subject:     siteapi.NewOptString("Hi {{ first_name }}"),
		PreviewText: siteapi.NewOptPreviewText("Our spring sale starts today"),
		Style:       siteapi.NewOptMessageStyleInput(siteapi.MessageStyleInput(springStyle)),
		Doc:         testhelper.SiteBlocks(t, doc),
	}, siteapi.SiteTemplatesCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)

	assert.Equal(t, "Our spring sale starts today", res.PreviewText)
	assert.Equal(t, springStyle, res.Style)
	assert.Contains(t, res.Body, "Hello {{ first_name }}</h2>")
	assert.Contains(t, res.Body, "font-family:Georgia, serif")
	assert.Contains(t, res.Body, `href="https://shop.example/?ref={{ email }}"`)
	assert.Contains(t, res.Body, "background-color:#cc3300")
	assert.Contains(t, res.Body, "Our spring sale starts today")
	read, err := c.SiteTemplatesGet(ctx, siteapi.SiteTemplatesGetParams{WorkspaceID: workspaceID, TemplateID: res.ID})
	require.NoError(t, err)
	assert.Equal(t, res.Body, read.Body)
	written, err := json.Marshal(read.Doc)
	require.NoError(t, err)
	assert.JSONEq(t, doc, string(written))
}

// A write without a style takes the Workspace's Brand kit, or its defaults while none is saved; an
// update without one keeps the style the Template has, whatever the Brand kit has become since.
func TestSiteTemplatesWithoutAStyleTakeTheBrandKits(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	initech := env.SiteActor(t, fixtures.InitechCoOwnerOwenEmail)
	vandelay := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
	doc := testhelper.ParagraphBlocks("Hello")

	branded, err := initech.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{Purpose: siteapi.TemplatePurposeMarketing, Name: "Branded", Doc: testhelper.SiteBlocks(t, doc)},
		siteapi.SiteTemplatesCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.InitechID)})
	require.NoError(t, err)
	unbranded, err := vandelay.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{Purpose: siteapi.TemplatePurposeMarketing, Name: "Unbranded", Doc: testhelper.SiteBlocks(t, doc)},
		siteapi.SiteTemplatesCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VandelayID)})
	require.NoError(t, err)

	kit := getBrandKit(t, initech, testhelper.EID[siteapi.EntityID](fixtures.InitechID))
	assert.Equal(t, testhelper.SiteKitStyle(kit), branded.Style)
	assert.Contains(t, branded.Body, "background-color:"+kit.BackgroundColor)
	defaults := getBrandKit(t, vandelay, testhelper.EID[siteapi.EntityID](fixtures.VandelayID))
	require.False(t, defaults.Saved)
	assert.Equal(t, siteapi.HexColor(defaults.AccentColor), unbranded.Style.AccentColor)

	in := brandKitInput()
	in.BackgroundColor = "#000000"
	saveBrandKit(t, initech, testhelper.EID[siteapi.EntityID](fixtures.InitechID), in)
	updated, err := initech.SiteTemplatesUpdate(ctx, &siteapi.SiteUpdateTemplateInput{Doc: testhelper.SiteBlocks(t, testhelper.ParagraphBlocks("Hello again"))},
		siteapi.SiteTemplatesUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.InitechID), TemplateID: branded.ID})
	require.NoError(t, err)
	assert.Equal(t, branded.Style, updated.Style, "the Template keeps the style it was written with")
	assert.NotContains(t, updated.Body, "#000000")
}

// A change of the style or the preview text alone renders the body again from the stored document;
// a change of the name leaves the content as it is.
func TestSiteTemplatesRenderAgainOnAChangeOfStyleOrPreviewText(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteTemplatesUpdateParams{WorkspaceID: acme(), TemplateID: idStr(fixtures.TemplateWelcomeID)}

	restyled, err := c.SiteTemplatesUpdate(ctx, &siteapi.SiteUpdateTemplateInput{
		Style: siteapi.NewOptMessageStyleInput(siteapi.MessageStyleInput(springStyle)),
	}, params)
	require.NoError(t, err)
	assert.Equal(t, springStyle, restyled.Style)
	assert.Contains(t, restyled.Body, "background-color:#fdf6e3")
	assert.Contains(t, restyled.Body, "Start your first course today.", "the stored document is rendered")

	previewed, err := c.SiteTemplatesUpdate(ctx, &siteapi.SiteUpdateTemplateInput{PreviewText: siteapi.NewOptPreviewText("A new line for the inbox")}, params)
	require.NoError(t, err)
	assert.Contains(t, previewed.Body, "A new line for the inbox")
	assert.NotContains(t, previewed.Body, "Your first course is one click away", "the preview text of the fixture")
	assert.Contains(t, previewed.Body, "background-color:#fdf6e3", "the style stays")

	renamed, err := c.SiteTemplatesUpdate(ctx, &siteapi.SiteUpdateTemplateInput{Name: siteapi.NewOptName("Renamed")}, params)
	require.NoError(t, err)
	assert.Equal(t, previewed.Body, renamed.Body)
}

// The read sent back as it is changes nothing: the revision stays (ADR 0119), though jsonb keeps
// the document's and the style's keys in another order.
func TestSiteTemplatesSavedAgainIsNoChange(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	get := siteapi.SiteTemplatesGetParams{WorkspaceID: acme(), TemplateID: idStr(fixtures.TemplateAuthoredID)}
	read, err := c.SiteTemplatesGet(ctx, get)
	require.NoError(t, err)

	again := testhelper.Resend[siteapi.SiteUpdateTemplateInput](t, read)
	saved, err := c.SiteTemplatesUpdate(ctx, &again, siteapi.SiteTemplatesUpdateParams(get))

	require.NoError(t, err)
	assert.Equal(t, read.Revision, saved.Revision)
	assert.Equal(t, read.Body, saved.Body)
}

// An invalid document or style is refused with every reason, each under its path in the write, and
// nothing is stored (ADR 0040): nothing is repaired.
func TestSiteTemplatesRefuseAnInvalidDocumentWithEveryReason(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	welcome := env.Unscoped.EmailTemplate.GetX(ctx, fixtures.TemplateWelcomeID)
	params := siteapi.SiteTemplatesUpdateParams{WorkspaceID: acme(), TemplateID: idStr(fixtures.TemplateWelcomeID)}

	for _, tc := range []struct {
		name, doc, path string
	}{
		{"an unknown type", `[{"type":"table"}]`, "doc[0].type"},
		{"a heading of level 4", `[{"type":"heading","props":{"level":4}}]`, "doc[0].props.level"},
		{"a color outside the nine", `[{"type":"paragraph","props":{"textColor":"teal"}}]`, "doc[0].props.textColor"},
		{"a javascript: link", `[{"type":"paragraph","content":[{"type":"link","href":"javascript:alert(1)","content":[]}]}]`, "doc[0].content[0].href"},
		{"an invalid variable name", `[{"type":"paragraph","content":[{"type":"variable","props":{"name":"first name"}}]}]`, "doc[0].content[0].props.name"},
		{"too deep a nesting", deepDocument(t, 40), "doc"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := c.SiteTemplatesUpdate(ctx, &siteapi.SiteUpdateTemplateInput{Doc: testhelper.SiteBlocks(t, tc.doc)}, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			details := map[string]string(refused.Fields)
			under := lo.SomeBy(lo.Keys(details), func(path string) bool { return strings.HasPrefix(path, tc.path) })
			assert.True(t, under, "refused under %s: %v", tc.path, details)
		})
	}

	teal := springStyle
	teal.AccentColor = "teal"
	_, err := c.SiteTemplatesUpdate(ctx, &siteapi.SiteUpdateTemplateInput{Style: siteapi.NewOptMessageStyleInput(siteapi.MessageStyleInput(teal))}, params)
	styleRefused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(styleRefused.Fields), "style.accentColor", "a style is held to the contract's rules, as the Brand kit's")

	_, err = c.SiteTemplatesUpdate(ctx, &siteapi.SiteUpdateTemplateInput{
		Name: siteapi.NewOptName("Renamed"),
		Doc:  testhelper.SiteBlocks(t, `[{"type":"heading","props":{"level":4}},{"type":"button","props":{"text":"Go","url":"javascript:alert(1)"}}]`),
	}, params)
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, map[string]string(refused.Fields), "doc[0].props.level")
	assert.Contains(t, map[string]string(refused.Fields), "doc[1].props.url")
	after := env.Unscoped.EmailTemplate.GetX(ctx, fixtures.TemplateWelcomeID)
	assert.Equal(t, welcome.Name, after.Name, "nothing is stored")
	assert.Equal(t, welcome.Body, after.Body)
}

// deepDocument is a document whose blocks nest depth deep.
func deepDocument(t *testing.T, depth int) string {
	t.Helper()
	block := map[string]any{"type": "paragraph"}
	for range depth {
		block = map[string]any{"type": "paragraph", "children": []any{block}}
	}
	return testhelper.Document(t, []any{block})
}

// A new Template as the frontend's blank form sends it: a blank subject and no document. It has no
// body, and the Brand kit's style for the message to be written in.
func TestSiteTemplatesCreateFromTheBlankForm(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	created, err := c.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{
		Purpose: siteapi.TemplatePurposeMarketing,
		Name:    "Blank", Subject: siteapi.NewOptString(""),
		Doc: siteapi.OptNilEmailBlockArray{Set: true, Null: true},
	}, siteapi.SiteTemplatesCreateParams{WorkspaceID: acme()})
	require.NoError(t, err)

	assert.Equal(t, "Blank", created.Name)
	assert.Empty(t, created.Subject)
	assert.Empty(t, created.Body)
	assert.Nil(t, created.Doc, "a blank form makes no document")
	kit := getBrandKit(t, c, acme())
	assert.Equal(t, siteapi.HexColor(kit.AccentColor), created.Style.AccentColor)
}
