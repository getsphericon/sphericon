package site_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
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
// body from them in the save.
func TestSiteTemplatesSaveADocumentWithItsStylePreviewTextAndBody(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTemplatesCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewTemplateForm(gofakeit.New(1))
	form.PreviewText = siteapi.NewOptPreviewText("Our spring sale starts today")
	form.Style = siteapi.NewOptMessageStyleInput(siteapi.MessageStyleInput(springStyle))
	form.Doc = testhelper.SiteBlocks(t, `[{"type":"heading","props":{"level":2},"content":[{"type":"text","text":"Hello ","styles":{}},{"type":"variable","props":{"name":"first_name"}}]},
		{"type":"button","props":{"text":"Shop the sale","url":"https://shop.example/?ref={{ email }}"}}]`)

	created, err := john.SiteTemplatesCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "Our spring sale starts today", created.PreviewText)
	assert.Equal(t, springStyle, created.Style)
	for _, rendered := range []string{
		"Hello {{ first_name }}</h2>", "font-family:Georgia, serif", `href="https://shop.example/?ref={{ email }}"`,
		"background-color:#cc3300", "Our spring sale starts today",
	} {
		assert.Contains(t, created.Body, rendered)
	}
	stored := env.Unscoped.EmailTemplate.GetX(t.Context(), testhelper.Key(created.ID))
	assert.Equal(t, created.Body, stored.Body)
	assert.Equal(t, int64(fixtures.AcmeID), stored.WorkspaceID)
	assert.Equal(t, string(form.Name), stored.Name)
	assert.Equal(t, form.Subject.Value, stored.Subject)
	assert.Equal(t, "Our spring sale starts today", stored.PreviewText)
	assert.Equal(t, string(springStyle.AccentColor), stored.Style.AccentColor)
	assert.Equal(t, string(springStyle.BackgroundColor), stored.Style.BackgroundColor)
	sent, kept := decodedDocument(t, form.Doc.Value), decodedDocument(t, testhelper.Blocks[[]siteapi.EmailBlock](t, string(stored.Doc)))
	assert.Equal(t, sent, kept)
}

// A Template made without a style takes the Workspace's Brand kit, or its defaults while none is saved:
// Initech has one, Vandelay none.
func TestSiteTemplatesCreateWithoutAStyleTakesTheBrandKits(t *testing.T) {
	for name, tc := range map[string]struct {
		owner       string
		workspaceID int64
		want        siteapi.MessageStyle
	}{
		"a saved kit": {fixtures.InitechOwnerOlgaEmail, fixtures.InitechID, siteapi.MessageStyle{
			BackgroundColor: "#fafafa", TextColor: "#1d1d1f", AccentColor: "#0a7d5a", ButtonTextColor: "#ffffff",
			HeadingFont: "Georgia, serif", BodyFont: "Verdana, sans-serif", ButtonRadius: 8,
		}},
		"the defaults": {fixtures.VandelayOwnerArtEmail, fixtures.VandelayID, siteapi.MessageStyle{
			BackgroundColor: "#ffffff", TextColor: "#111827", AccentColor: "#2563eb", ButtonTextColor: "#ffffff",
			HeadingFont: "Arial, Helvetica, sans-serif", BodyFont: "Arial, Helvetica, sans-serif", ButtonRadius: 4,
		}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, tc.owner)
			params := siteapi.SiteTemplatesCreateParams{WorkspaceID: eid(tc.workspaceID)}
			form := fakeNewTemplateForm(gofakeit.New(1))

			created, err := owner.SiteTemplatesCreate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, created.Style)
			assert.Contains(t, created.Body, "background-color:"+string(tc.want.BackgroundColor))
			stored := env.Unscoped.EmailTemplate.GetX(t.Context(), testhelper.Key(created.ID))
			assert.Equal(t, tc.workspaceID, stored.WorkspaceID)
			assert.Equal(t, string(tc.want.AccentColor), stored.Style.AccentColor)
			assert.Equal(t, string(tc.want.BackgroundColor), stored.Style.BackgroundColor)
		})
	}
}

// An update without a style keeps the one the Template was written with, whatever the Brand kit has
// become since: Acme's kit has another accent colour.
func TestSiteTemplatesUpdateWithoutAStyleKeepsTheTemplates(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTemplatesUpdateParams{WorkspaceID: eid(fixtures.AcmeID), TemplateID: eid(fixtures.TemplateAuthoredID)}
	form := &siteapi.SiteUpdateTemplateInput{Doc: testhelper.SiteBlocks(t, `[{"type":"button","props":{"text":"Go","url":"https://codebasics.dev"}}]`)}

	updated, err := john.SiteTemplatesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.HexColor("#2563eb"), updated.Style.AccentColor)
	assert.Contains(t, updated.Body, "background-color:#2563eb")
	assert.NotContains(t, updated.Body, "#1a73e8")
	stored := env.Unscoped.EmailTemplate.GetX(t.Context(), fixtures.TemplateAuthoredID)
	assert.Equal(t, "#2563eb", stored.Style.AccentColor)
	assert.Equal(t, updated.Body, stored.Body)
	sent := decodedDocument(t, form.Doc.Value)
	kept := decodedDocument(t, testhelper.Blocks[[]siteapi.EmailBlock](t, string(stored.Doc)))
	assert.Equal(t, sent, kept)
}

// A change of the style alone renders the body again from the stored document.
func TestSiteTemplatesUpdateOfTheStyleRendersAgain(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTemplatesUpdateParams{WorkspaceID: eid(fixtures.AcmeID), TemplateID: eid(fixtures.TemplateWelcomeID)}
	form := &siteapi.SiteUpdateTemplateInput{Style: siteapi.NewOptMessageStyleInput(siteapi.MessageStyleInput(springStyle))}

	restyled, err := john.SiteTemplatesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, springStyle, restyled.Style)
	assert.Contains(t, restyled.Body, "background-color:#fdf6e3")
	assert.Contains(t, restyled.Body, "Start your first course today.", "the stored document is rendered")
	stored := env.Unscoped.EmailTemplate.GetX(t.Context(), fixtures.TemplateWelcomeID)
	assert.Equal(t, string(springStyle.BackgroundColor), stored.Style.BackgroundColor)
	assert.Equal(t, restyled.Body, stored.Body)
}

func TestSiteTemplatesUpdateOfThePreviewTextRendersAgain(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTemplatesUpdateParams{WorkspaceID: eid(fixtures.AcmeID), TemplateID: eid(fixtures.TemplateWelcomeID)}
	form := &siteapi.SiteUpdateTemplateInput{PreviewText: siteapi.NewOptPreviewText("A new line for the inbox")}

	updated, err := john.SiteTemplatesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Contains(t, updated.Body, "A new line for the inbox")
	assert.NotContains(t, updated.Body, "Your first course is one click away", "the preview text of the fixture")
	assert.Equal(t, siteapi.HexColor("#2563eb"), updated.Style.AccentColor, "the style stays")
	stored := env.Unscoped.EmailTemplate.GetX(t.Context(), fixtures.TemplateWelcomeID)
	assert.Equal(t, "A new line for the inbox", stored.PreviewText)
	assert.Equal(t, updated.Body, stored.Body)
}

// A change of the name leaves the content as it is.
func TestSiteTemplatesUpdateOfTheNameKeepsTheBody(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTemplatesUpdateParams{WorkspaceID: eid(fixtures.AcmeID), TemplateID: eid(fixtures.TemplateWelcomeID)}
	form := &siteapi.SiteUpdateTemplateInput{Name: siteapi.NewOptName("Renamed")}
	before := env.Unscoped.EmailTemplate.GetX(t.Context(), fixtures.TemplateWelcomeID)

	renamed, err := john.SiteTemplatesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "Renamed", renamed.Name)
	assert.Equal(t, before.Body, renamed.Body)
	stored := env.Unscoped.EmailTemplate.GetX(t.Context(), fixtures.TemplateWelcomeID)
	assert.Equal(t, "Renamed", stored.Name)
	assert.Equal(t, before.Body, stored.Body)
}

// The content sent back as it is changes nothing: the revision stays (ADR 0119), though jsonb keeps
// the document's and the style's keys in another order.
func TestSiteTemplatesSavedAgainIsNoChange(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTemplatesUpdateParams{WorkspaceID: eid(fixtures.AcmeID), TemplateID: eid(fixtures.TemplateAuthoredID)}
	form := &siteapi.SiteUpdateTemplateInput{
		Name:    siteapi.NewOptName("Product update"),
		Subject: siteapi.NewOptString("What is new at CodeBasics"),
		Style: siteapi.NewOptMessageStyleInput(siteapi.MessageStyleInput{
			BackgroundColor: "#ffffff", TextColor: "#111827", AccentColor: "#2563eb", ButtonTextColor: "#ffffff",
			HeadingFont: "Arial, Helvetica, sans-serif", BodyFont: "Arial, Helvetica, sans-serif", ButtonRadius: 4,
		}),
		Doc: testhelper.SiteBlocks(t, `[{"type":"heading","content":[{"styles":{},"text":"What is new","type":"text"}],"props":{"level":1}},
			{"type":"paragraph","content":[{"type":"text","text":"Three new courses landed this month, with ","styles":{}},
			{"type":"text","text":"hands-on projects","styles":{"bold":true}},{"type":"text","text":" in each.","styles":{}}]},
			{"type":"button","props":{"alignment":"center","url":"https://codebasics.dev/courses","text":"Browse courses"}}]`),
	}

	before := env.Unscoped.EmailTemplate.GetX(t.Context(), fixtures.TemplateAuthoredID)

	saved, err := john.SiteTemplatesUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.Revision(1), saved.Revision)
	stored := env.Unscoped.EmailTemplate.GetX(t.Context(), fixtures.TemplateAuthoredID)
	assert.Equal(t, before.String(), stored.String())
}

// An invalid document is refused under the path of its fault in the write, and nothing is stored
// (ADR 0040): nothing is repaired.
func TestSiteTemplatesRefuseAnInvalidDocument(t *testing.T) {
	for name, tc := range map[string]struct {
		doc   string
		paths []string
	}{
		"an unknown type":           {`[{"type":"table"}]`, []string{"doc[0].type"}},
		"a heading of level 4":      {`[{"type":"heading","props":{"level":4}}]`, []string{"doc[0].props.level"}},
		"a color outside the nine":  {`[{"type":"paragraph","props":{"textColor":"teal"}}]`, []string{"doc[0].props.textColor"}},
		"a javascript: link":        {`[{"type":"paragraph","content":[{"type":"link","href":"javascript:alert(1)","content":[]}]}]`, []string{"doc[0].content[0].href"}},
		"an invalid variable name":  {`[{"type":"paragraph","content":[{"type":"variable","props":{"name":"first name"}}]}]`, []string{"doc[0].content[0].props.name"}},
		"two faults, both reported": {`[{"type":"heading","props":{"level":4}},{"type":"button","props":{"text":"Go","url":"javascript:alert(1)"}}]`, []string{"doc[0].props.level", "doc[1].props.url"}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteTemplatesUpdateParams{WorkspaceID: eid(fixtures.AcmeID), TemplateID: eid(fixtures.TemplateWelcomeID)}
			form := &siteapi.SiteUpdateTemplateInput{Name: siteapi.NewOptName("Renamed"), Doc: testhelper.SiteBlocks(t, tc.doc)}

			_, err := john.SiteTemplatesUpdate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.ElementsMatch(t, tc.paths, lo.Keys(map[string]string(refused.Fields)))
			assertWelcomeUnchanged(t, env)
		})
	}
}

// assertWelcomeUnchanged asserts that a refused write of a name and a document left TemplateWelcome's.
func assertWelcomeUnchanged(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	stored := env.Unscoped.EmailTemplate.GetX(t.Context(), fixtures.TemplateWelcomeID)
	assert.Equal(t, fixtures.TemplateWelcomeName, stored.Name)
	assert.Equal(t, int64(1), stored.Revision)
	assert.Contains(t, stored.Body, "Start your first course today.")
}

// deepDocument is a block under so many others.
func deepDocument(t *testing.T, depth int) string {
	t.Helper()
	block := map[string]any{"type": "paragraph"}
	for range depth {
		block = map[string]any{"type": "paragraph", "children": []any{block}}
	}
	return testhelper.Document(t, []any{block})
}

// Blocks nest only so deep; the refusal names a block past the limit.
func TestSiteTemplatesRefuseADocumentNestedTooDeep(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTemplatesUpdateParams{WorkspaceID: eid(fixtures.AcmeID), TemplateID: eid(fixtures.TemplateWelcomeID)}
	form := &siteapi.SiteUpdateTemplateInput{
		Name: siteapi.NewOptName("Renamed"),
		Doc:  testhelper.SiteBlocks(t, deepDocument(t, 40)),
	}

	_, err := john.SiteTemplatesUpdate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	paths := lo.Keys(map[string]string(refused.Fields))
	assert.Equal(t, []string{"doc[0]" + strings.Repeat(".children[0]", 24)}, paths)
	assertWelcomeUnchanged(t, env)
}

// A new Template as the frontend's blank form sends it: a blank subject and no document. It has no
// body, and the Brand kit's style for the message to be written in.
func TestSiteTemplatesCreateFromTheBlankForm(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTemplatesCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := &siteapi.SiteCreateTemplateInput{
		Purpose: siteapi.TemplatePurposeMarketing, Name: "Blank", Subject: siteapi.NewOptString(""),
		Doc: siteapi.OptNilEmailBlockArray{Set: true, Null: true},
	}

	created, err := john.SiteTemplatesCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "Blank", created.Name)
	assert.Empty(t, created.Subject)
	assert.Empty(t, created.Body)
	assert.Nil(t, created.Doc, "a blank form makes no document")
	assert.Equal(t, siteapi.HexColor("#1a73e8"), created.Style.AccentColor)
	stored := env.Unscoped.EmailTemplate.GetX(t.Context(), testhelper.Key(created.ID))
	assert.Equal(t, int64(fixtures.AcmeID), stored.WorkspaceID)
	assert.Equal(t, "Blank", stored.Name)
	assert.Empty(t, stored.Subject)
	assert.Empty(t, stored.Body)
	assert.Empty(t, stored.Doc)
}
