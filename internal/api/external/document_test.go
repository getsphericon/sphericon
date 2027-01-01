package external_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"uuid"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/emailtemplate"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// The external API takes the editor's document under the same rules as the site (ADR 0040).

// welcomeTemplate is the fixture Template Welcome.
func welcomeTemplate(t *testing.T, env *testhelper.TestEnv) *ent.EmailTemplate {
	t.Helper()
	row, err := env.Unscoped.EmailTemplate.Get(t.Context(), fixtures.TemplateWelcomeID)
	require.NoError(t, err)
	return row
}

// An API client writes a Template as the editor does (ADR 0218): its subject, preview text, style
// and document; it reads back the body rendered from them. A write without a style takes the Brand
// kit's.
func TestExternalTemplatesSaveADocumentWithItsBody(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesWrite)
	doc := `[{"type":"paragraph","content":[{"type":"text","text":"Hello ","styles":{}},{"type":"variable","props":{"name":"first_name"}}]}]`
	kit := env.Unscoped.BrandKit.GetX(t.Context(), fixtures.BrandKitAcmeID)

	res, err := c.TemplatesCreate(t.Context(), &externalapi.CreateTemplateInput{
		Purpose:     externalapi.TemplatePurposeMarketing,
		Name:        "Authored",
		Subject:     externalapi.NewOptString("Hi {{ first_name }}"),
		PreviewText: externalapi.NewOptPreviewText("A line for the inbox"),
		Doc:         testhelper.Blocks[[]externalapi.EmailBlock](t, doc),
	}, externalapi.TemplatesCreateParams{})

	require.NoError(t, err)
	assert.Contains(t, res.Response.Body, "Hello {{ first_name }}")
	assert.Contains(t, res.Response.Body, "A line for the inbox")
	assert.Equal(t, "A line for the inbox", res.Response.PreviewText)
	assert.Equal(t, externalapi.HexColor(kit.AccentColor), res.Response.Style.AccentColor, "a write without a style takes the Brand kit's")
	stored := env.Unscoped.EmailTemplate.GetX(t.Context(), testhelper.Key(res.Response.ID))
	assert.Equal(t, res.Response.Body, stored.Body)
	assert.Equal(t, "Authored", stored.Name)
	assert.Equal(t, "Hi {{ first_name }}", stored.Subject)
	assert.Equal(t, "A line for the inbox", stored.PreviewText)
	written, err := json.Marshal(stored.Doc)
	require.NoError(t, err)
	assert.JSONEq(t, doc, string(written))
}

// A read returns the content: an agent copies a Template by reading it and writing a new one.
func TestExternalTemplatesAreReadWithTheirDocument(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead)
	want, err := json.Marshal(welcomeTemplate(t, env).Doc)
	require.NoError(t, err)

	read, err := c.TemplatesGet(t.Context(), externalapi.TemplatesGetParams{TemplateID: entityIDString(fixtures.TemplateWelcomeID)})

	require.NoError(t, err)
	have, err := json.Marshal(read.Response.Doc)
	require.NoError(t, err)
	assert.JSONEq(t, string(want), string(have))
}

// The same content written again is no change.
func TestExternalTemplatesTakeTheSameContentAsNoChange(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesWrite)
	stored := welcomeTemplate(t, env)
	written, err := json.Marshal(stored.Doc)
	require.NoError(t, err)

	same, err := c.TemplatesUpdate(t.Context(), &externalapi.UpdateTemplateInput{
		PreviewText: externalapi.NewOptPreviewText(externalapi.PreviewText(stored.PreviewText)),
		Style:       externalapi.NewOptMessageStyleInput(styleInput(t, stored.Style)),
		Doc:         testhelper.Blocks[[]externalapi.EmailBlock](t, string(written)),
	}, externalapi.TemplatesUpdateParams{TemplateID: entityIDString(fixtures.TemplateWelcomeID), IfMatch: testhelper.ETag(stored.Revision)})

	require.NoError(t, err)
	assert.Equal(t, int(stored.Revision), int(same.Response.Revision))
	after := welcomeTemplate(t, env)
	assert.Equal(t, stored.Revision, after.Revision)
}

// styleInput is a stored Message style as a write takes it.
func styleInput(t *testing.T, style any) externalapi.MessageStyleInput {
	t.Helper()
	raw, err := json.Marshal(style)
	require.NoError(t, err)
	var in externalapi.MessageStyleInput
	require.NoError(t, in.UnmarshalJSON(raw))
	return in
}

// Saving another document renders the body again.
func TestExternalTemplatesRenderTheBodyOfAnotherDocument(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesWrite)
	revision := welcomeTemplate(t, env).Revision

	updated, err := c.TemplatesUpdate(t.Context(), &externalapi.UpdateTemplateInput{
		Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, testhelper.ParagraphBlocks("Second")),
	}, externalapi.TemplatesUpdateParams{TemplateID: entityIDString(fixtures.TemplateWelcomeID), IfMatch: testhelper.ETag(revision)})

	require.NoError(t, err)
	assert.Contains(t, updated.Response.Body, "Second")
	assert.NotContains(t, updated.Response.Body, "Start your first course")
	stored := welcomeTemplate(t, env)
	assert.Equal(t, updated.Response.Body, stored.Body)
}

func TestExternalTemplatesRefuseAnInvalidDocumentWithTheReasonAndStoreNothing(t *testing.T) {
	// A style is held to the Brand kit's rules, the contract's, with a document or without one yet.
	badStyle := externalapi.NewOptMessageStyleInput(externalapi.MessageStyleInput{
		BackgroundColor: "#ffffff", TextColor: "#000000", AccentColor: "teal", ButtonTextColor: "#ffffff",
		HeadingFont: "Arial", BodyFont: "Arial", ButtonRadius: 99,
	})
	styleFields := []string{"/style/accentColor", "/style/buttonRadius"}
	for name, tc := range map[string]struct {
		doc    string
		style  externalapi.OptMessageStyleInput
		fields []string
	}{
		"a wrong level": {doc: `[{"type":"heading","props":{"level":9}}]`, fields: []string{"/doc/0/props/level"}},
		// A document written under an injection is refused as any other invalid one: it names what is
		// wrong with the document, never repairs it.
		"a hostile link": {
			doc:    `[{"type":"paragraph","content":[{"type":"link","href":"javascript:alert(1)","content":[{"type":"text","text":"x","styles":{}}]}]}]`,
			fields: []string{"/doc/0/content/0/href"},
		},
		"a bad style with a document": {doc: testhelper.ParagraphBlocks("Hi"), style: badStyle, fields: styleFields},
		"a bad style without one":     {doc: `null`, style: badStyle, fields: styleFields},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeTemplatesWrite)

			_, err := c.TemplatesCreate(t.Context(), &externalapi.CreateTemplateInput{
				Purpose: externalapi.TemplatePurposeMarketing, Name: "Bad",
				Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, tc.doc), Style: tc.style,
			}, externalapi.TemplatesCreateParams{})

			refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			named := lo.Keys(testhelper.FieldDetails(refused.Errors))
			assert.Subset(t, named, tc.fields)
			stored := env.Unscoped.EmailTemplate.Query().Where(emailtemplate.Name("Bad")).IDsX(t.Context())
			assert.Empty(t, stored, "nothing is stored")
		})
	}
}

// An API client writes an email Broadcast as the editor does (ADR 0218): its subject, preview text,
// style and document; it reads back the body rendered from them. A write without a style takes the
// Brand kit's.
func TestExternalBroadcastsSaveADocumentWithItsBody(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsWrite)
	doc := `[{"type":"paragraph","content":[{"type":"text","text":"Hello ","styles":{}},{"type":"variable","props":{"name":"first_name"}}]}]`
	kit := env.Unscoped.BrandKit.GetX(t.Context(), fixtures.BrandKitAcmeID)

	// test writes: the create over /api is the operation under test: the Broadcast document it returns
	res, err := testhelper.CreateEmailBroadcast(t.Context(), c, &externalapi.CreateEmailBroadcastInput{
		Name: "Authored",
		Variants: testhelper.ExternalEmailVariants(externalapi.EmailBroadcastVariantInput{
			Subject:     externalapi.NewOptString("Hi"),
			PreviewText: externalapi.NewOptPreviewText("A line for the inbox"),
			Doc:         testhelper.Blocks[[]externalapi.EmailBlock](t, doc),
		}),
		SegmentID: externalapi.NewOptEntityID(entityIDString(fixtures.SegmentAllContactsAcmeID)),
	})

	require.NoError(t, err)
	variant := res.Response.Variants[0]
	assert.Contains(t, variant.Body, "Hello {{ first_name }}")
	assert.Contains(t, variant.Body, "A line for the inbox")
	assert.Equal(t, "A line for the inbox", variant.PreviewText)
	written, err := json.Marshal(variant.Doc)
	require.NoError(t, err)
	assert.JSONEq(t, doc, string(written))
	assert.Equal(t, externalapi.HexColor(kit.AccentColor), variant.Style.AccentColor, "a write without a style takes the Brand kit's")
	stored := env.VariantOf(t.Context(), testhelper.Key(res.Response.ID))
	assert.Equal(t, variant.Body, *stored.Body)
}

// An update of the subject alone keeps the stored style and renders the body from the stored content.
func TestExternalBroadcastsKeepTheContentOfASubjectUpdate(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsWrite)
	before := env.VariantOf(t.Context(), fixtures.BroadcastAuthoredID)
	params := externalapi.EmailBroadcastsUpdateParams{
		IfMatch: testhelper.ETag(env.BroadcastRevision(t.Context(), t, fixtures.BroadcastAuthoredID)), BroadcastID: entityIDString(fixtures.BroadcastAuthoredID),
	}

	// test writes: the update over /api is the operation under test: the Broadcast document it returns
	renamed, err := testhelper.UpdateEmailBroadcast(t.Context(), c, &externalapi.UpdateEmailBroadcastInput{
		Variants: testhelper.ExternalEmailVariantEdit(externalapi.UpdateEmailBroadcastVariantInput{Subject: externalapi.NewOptString("Hello")}),
	}, params)

	require.NoError(t, err)
	assert.Equal(t, *before.Body, renamed.Variants[0].Body)
	kept, returned := styleInput(t, before.Style), styleInput(t, renamed.Variants[0].Style)
	assert.Equal(t, kept, returned)
	after := env.VariantOf(t.Context(), fixtures.BroadcastAuthoredID)
	assert.Equal(t, before.Style, after.Style)
	assert.Equal(t, before.Doc, after.Doc)
}

// An invalid document of a draft written in the editor is refused with every reason under the
// request's content.
func TestExternalBroadcastsRefuseAnInvalidDocument(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsWrite)
	params := externalapi.EmailBroadcastsUpdateParams{
		IfMatch: testhelper.ETag(env.BroadcastRevision(t.Context(), t, fixtures.BroadcastAuthoredID)), BroadcastID: entityIDString(fixtures.BroadcastAuthoredID),
	}
	stored := *env.VariantOf(t.Context(), fixtures.BroadcastAuthoredID).Body

	// test writes: 400 lists every reason and nothing is stored
	_, err := testhelper.UpdateEmailBroadcast(t.Context(), c, &externalapi.UpdateEmailBroadcastInput{Variants: testhelper.ExternalEmailVariantEdit(externalapi.UpdateEmailBroadcastVariantInput{
		Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, `[{"type":"heading","props":{"level":4}},{"type":"button","props":{"text":"Go","url":"javascript:alert(1)"}}]`),
	})}, params)

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/variants/0/doc/0/props/level")
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/variants/0/doc/1/props/url")
	kept := *env.VariantOf(t.Context(), fixtures.BroadcastAuthoredID).Body
	assert.Equal(t, stored, kept, "nothing is stored")
}

// authoredStep creates an Automation with one email step written as a document.
func authoredStep(t *testing.T, c *externalapi.Client) (*externalapi.AutomationResourceHeaders, externalapi.EmailStep) {
	t.Helper()
	// test writes: the create is the operation under test
	res, err := c.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
		Name: "Authored anew", Trigger: testhelper.ExternalTrigger("authored.signup"),
		Steps: testhelper.ExternalPathEdit(externalapi.EmailStepInput{
			Subject:     "Hi",
			PreviewText: externalapi.NewOptPreviewText("A gift inside"),
			Doc:         testhelper.ExternalBlocks(t, testhelper.VariableBlocks("Hello ", "first_name")),
		}),
	}, externalapi.AutomationsCreateParams{})
	require.NoError(t, err)
	return res, res.Response.Draft.Value.Steps.Steps[0].OneOf.EmailStep
}

// An email step carries its document, style and preview text with the body rendered from them (ADR
// 0218), and a step written without a style takes the Brand kit's.
func TestExternalAutomationEmailStepsCarryTheDocument(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	kit := env.Unscoped.BrandKit.GetX(t.Context(), fixtures.BrandKitAcmeID)

	res, step := authoredStep(t, c)

	assert.Contains(t, step.Body, "Hello {{ first_name }}")
	assert.Contains(t, step.Body, "A gift inside", "the preview text is the body's preheader")
	assert.Equal(t, "A gift inside", step.PreviewText)
	assert.Equal(t, externalapi.HexColor(kit.AccentColor), step.Style.AccentColor, "a step written without a style takes the Brand kit's")
	assert.NotNil(t, step.Doc, "the step carries its document")
	stored := testhelper.LatestSteps(t.Context(), t, env.Unscoped, testhelper.Key(res.Response.ID))
	assert.Equal(t, step.Body, stored.Steps[0].Payload.(automationstep.Email).Body)
}

// storedEmailStep is the draft of PeopleDesk's authored Automation and the write that sends its email
// step back as stored.
func storedEmailStep(t *testing.T, env *testhelper.TestEnv) (automationstep.Path, automationstep.Email, externalapi.EmailStepInput) {
	t.Helper()
	path := testhelper.LatestSteps(t.Context(), t, env.Unscoped, fixtures.AutomationPeopleDeskAuthoredID)
	email := path.Steps[0].Payload.(automationstep.Email)
	raw, err := json.Marshal(email.Doc)
	require.NoError(t, err)
	return path, email, externalapi.EmailStepInput{
		ID:          externalapi.NewOptStepID(externalapi.StepID(path.Steps[0].ID)),
		Subject:     email.Subject,
		PreviewText: externalapi.NewOptPreviewText(externalapi.PreviewText(email.PreviewText)),
		Style:       externalapi.NewOptMessageStyleInput(styleInput(t, email.Style)),
		Doc:         testhelper.ExternalBlocks(t, string(raw)),
	}
}

// rewriteAuthored is the update of PeopleDesk's authored Automation to the step, in the stored path.
func rewriteAuthored(t *testing.T, env *testhelper.TestEnv, pathID automationstep.ID, step externalapi.EmailStepInput) (*externalapi.AutomationsGetOKHeaders, error) {
	t.Helper()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.PeopleDeskID, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite))
	revision := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationPeopleDeskAuthoredID).Revision
	in := testhelper.ExternalPath(step)
	in.ID = externalapi.NewOptStepID(externalapi.StepID(pathID))
	// test writes: the rewrite of the stored step is the operation under test
	return c.AutomationsUpdate(t.Context(), &externalapi.UpdateAutomationInput{Steps: externalapi.NewOptAutomationPathInput(in)},
		externalapi.AutomationsUpdateParams{AutomationID: entityIDString(fixtures.AutomationPeopleDeskAuthoredID), IfMatch: testhelper.ETag(revision)})
}

// An external read-then-write keeps an email step's content (ADR 0218): the stored step written back
// with a new document keeps its style and preview text.
func TestExternalAutomationEmailStepsAreWrittenBackWithAnotherDocument(t *testing.T) {
	env := testhelper.Setup(t)
	path, email, step := storedEmailStep(t, env)
	step.Doc = testhelper.ExternalBlocks(t, testhelper.ParagraphBlocks("Second"))

	res, err := rewriteAuthored(t, env, path.ID, step)

	require.NoError(t, err)
	written := res.Response.Draft.Value.Steps.Steps[0].OneOf.EmailStep
	assert.Contains(t, written.Body, "Second")
	assert.Equal(t, "A gift inside", written.PreviewText)
	kept, returned := styleInput(t, email.Style), styleInput(t, written.Style)
	assert.Equal(t, kept, returned)
	stored := testhelper.LatestSteps(t.Context(), t, env.Unscoped, fixtures.AutomationPeopleDeskAuthoredID).Steps[0].Payload.(automationstep.Email)
	assert.Equal(t, email.Style, stored.Style)
	assert.Equal(t, written.Body, stored.Body)
}

// Written back as stored, the step is no change.
func TestExternalAutomationEmailStepsWrittenBackAsStoredAreNoChange(t *testing.T) {
	env := testhelper.Setup(t)
	path, email, step := storedEmailStep(t, env)
	revision := env.AutomationRevision(t.Context(), t, fixtures.AutomationPeopleDeskAuthoredID)

	_, err := rewriteAuthored(t, env, path.ID, step)

	require.NoError(t, err)
	after := env.AutomationRevision(t.Context(), t, fixtures.AutomationPeopleDeskAuthoredID)
	assert.Equal(t, revision, after)
	stored := testhelper.LatestSteps(t.Context(), t, env.Unscoped, fixtures.AutomationPeopleDeskAuthoredID).Steps[0].Payload.(automationstep.Email)
	assert.Equal(t, email, stored)
}

// An invalid document refuses the save, naming the step and the reason; the stored steps are
// unchanged.
func TestExternalAutomationEmailStepsRefuseAnInvalidDocument(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	const stepID = "8cdd0b49-43f8-527f-8de5-aa77c9a36138"
	before := testhelper.LatestSteps(t.Context(), t, env.Unscoped, fixtures.AutomationWelcomeSeriesID)
	revision := env.AutomationRevision(t.Context(), t, fixtures.AutomationWelcomeSeriesID)

	_, err := c.AutomationsUpdate(t.Context(), &externalapi.UpdateAutomationInput{Steps: testhelper.ExternalPathEdit(externalapi.EmailStepInput{
		ID: externalapi.NewOptStepID(externalapi.StepID(uuid.MustParse(stepID))), Subject: "Hi",
		Doc: testhelper.ExternalBlocks(t, `[{"type":"heading","props":{"level":4},"content":[]}]`),
	})}, externalapi.AutomationsUpdateParams{AutomationID: entityIDString(fixtures.AutomationWelcomeSeriesID), IfMatch: testhelper.ETag(revision)})

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), "step "+stepID+" (email)")
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/steps/steps/0/doc/0/props/level")
	after := testhelper.LatestSteps(t.Context(), t, env.Unscoped, fixtures.AutomationWelcomeSeriesID)
	assert.Equal(t, before, after)
}

// The lint takes the email's document with its style and preview text (ADR 0218), and names the
// place and the reason of what cannot render.
func TestExternalEmailLintTakesADocument(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead)
	paragraph := testhelper.Blocks[[]externalapi.EmailBlock](t, `[{"type":"paragraph","content":[{"type":"text","text":"Hi ","styles":{}},{"type":"variable","props":{"name":"first_name"}}]},
		{"type":"paragraph","content":[{"type":"variable","props":{"name":"unsubscribe_url"}},{"type":"text","text":" ","styles":{}},{"type":"variable","props":{"name":"postal_address"}}]}]`)
	style := externalapi.MessageStyleInput{
		BackgroundColor: "#ffffff", TextColor: "#111827", AccentColor: "#2563eb", ButtonTextColor: "#ffffff",
		HeadingFont: "Georgia, serif", BodyFont: "Arial, sans-serif", ButtonRadius: 6,
	}

	res, err := c.EmailLintReportsCreate(t.Context(), &externalapi.LintEmailInput{
		Subject: externalapi.NewOptString("Hello"), PreviewText: externalapi.NewOptPreviewText("A note for {{ first_name }}"),
		Style: externalapi.NewOptMessageStyleInput(style), Doc: paragraph,
	})

	require.NoError(t, err)
	assert.Empty(t, res.Errors)
	assert.Empty(t, res.Warnings)
}

func TestExternalEmailLintNamesWhatCannotRender(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead)
	heading := testhelper.Blocks[[]externalapi.EmailBlock](t, `[{"id":"h1","type":"heading","props":{"level":9},"content":[]}]`)

	got, err := c.EmailLintReportsCreate(t.Context(), &externalapi.LintEmailInput{Doc: heading})

	require.NoError(t, err)
	codes := lo.Map(got.Errors, func(f externalapi.LintFinding, _ int) externalapi.LintCode { return f.Code })
	require.Equal(t, []externalapi.LintCode{externalapi.LintCodeInvalidContent}, codes)
	assert.Contains(t, got.Errors[0].Detail.Or(""), "doc[0].props.level")
}
