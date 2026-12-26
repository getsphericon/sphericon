package external_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"uuid"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/emailtemplate"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// The external API takes the editor's document under the same rules as the site (ADR 0040).

// An API client writes a Template as the editor does (ADR 0218): its subject, preview text, style
// and document; it reads back the body rendered from them. A write without a style takes the Brand
// kit's, and the same content written again is no change.
func TestExternalTemplatesSaveADocumentWithItsBody(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite)
	ctx := t.Context()
	doc := `[{"type":"paragraph","content":[{"type":"text","text":"Hello ","styles":{}},{"type":"variable","props":{"name":"first_name"}}]}]`

	res, err := c.TemplatesCreate(ctx, &externalapi.CreateTemplateInput{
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
	kit, err := c.BrandKitGet(ctx)
	require.NoError(t, err)
	assert.Equal(t, externalapi.HexColor(kit.Response.AccentColor), res.Response.Style.AccentColor, "a write without a style takes the Brand kit's")

	// A read returns the content: an agent copies a Template by reading it and writing a new one.
	read, err := c.TemplatesGet(ctx, externalapi.TemplatesGetParams{TemplateID: res.Response.ID})
	require.NoError(t, err)
	have, err := json.Marshal(read.Response.Doc)
	require.NoError(t, err)
	assert.JSONEq(t, doc, string(have))

	same, err := c.TemplatesUpdate(ctx, &externalapi.UpdateTemplateInput{
		PreviewText: externalapi.NewOptPreviewText(externalapi.PreviewText(read.Response.PreviewText)),
		Style:       externalapi.NewOptMessageStyleInput(externalapi.MessageStyleInput(read.Response.Style)), Doc: read.Response.Doc,
	}, externalapi.TemplatesUpdateParams{TemplateID: res.Response.ID, IfMatch: testhelper.ETag(int64(read.Response.Revision))})
	require.NoError(t, err)
	assert.Equal(t, read.Response.Revision, same.Response.Revision, "the same content again is no change")

	// Saving another document renders the body again.
	upd, err := c.TemplatesUpdate(ctx, &externalapi.UpdateTemplateInput{
		Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, testhelper.ParagraphBlocks("Second")),
	}, externalapi.TemplatesUpdateParams{TemplateID: res.Response.ID, IfMatch: testhelper.ETag(int64(same.Response.Revision))})
	require.NoError(t, err)
	assert.Contains(t, upd.Response.Body, "Second")
	assert.NotContains(t, upd.Response.Body, "Hello")
}

func TestExternalTemplatesRefuseAnInvalidDocumentWithTheReasonAndStoreNothing(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite)
	ctx := t.Context()

	_, err := c.TemplatesCreate(ctx, &externalapi.CreateTemplateInput{
		Purpose: externalapi.TemplatePurposeMarketing,
		Name:    "Bad", Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, `[{"type":"heading","props":{"level":9}}]`),
	}, externalapi.TemplatesCreateParams{})
	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/doc/0/props/level")

	// A document written under an injection is refused as any other invalid one: it names
	// what is wrong with the document, never repairs it.
	hostile := `[{"type":"paragraph","content":[{"type":"link","href":"javascript:alert(1)","content":[{"type":"text","text":"x","styles":{}}]}]}]`
	_, err = c.TemplatesCreate(ctx, &externalapi.CreateTemplateInput{
		Purpose: externalapi.TemplatePurposeMarketing,
		Name:    "Hostile", Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, hostile),
	}, externalapi.TemplatesCreateParams{})
	hostileRefused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(hostileRefused.Errors), "/doc/0/content/0/href")

	// A style is held to the Brand kit's rules, the contract's, with a document or without one yet.
	badStyle := externalapi.NewOptMessageStyleInput(externalapi.MessageStyleInput{
		BackgroundColor: "#ffffff", TextColor: "#000000", AccentColor: "teal", ButtonTextColor: "#ffffff",
		HeadingFont: "Arial", BodyFont: "Arial", ButtonRadius: 99,
	})
	for _, doc := range [][]externalapi.EmailBlock{testhelper.Blocks[[]externalapi.EmailBlock](t, testhelper.ParagraphBlocks("Hi")), nil} {
		_, err = c.TemplatesCreate(ctx, &externalapi.CreateTemplateInput{Purpose: externalapi.TemplatePurposeMarketing, Name: "Bad style", Doc: doc, Style: badStyle}, externalapi.TemplatesCreateParams{})
		styleRefused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
		assert.Contains(t, testhelper.FieldDetails(styleRefused.Errors), "/style/accentColor")
		assert.Contains(t, testhelper.FieldDetails(styleRefused.Errors), "/style/buttonRadius")
	}

	stored := env.Unscoped.EmailTemplate.Query().Where(emailtemplate.NameIn("Bad", "Hostile", "Bad style")).IDsX(ctx)
	assert.Empty(t, stored, "nothing is stored")
}

// An API client writes an email Broadcast as the editor does (ADR 0218): its subject, preview text,
// style and document; it reads back the body rendered from them. A write without a style takes the
// Brand kit's, an update without one keeps the stored style, and an invalid document is refused
// with every reason under the request's `content`.
func TestExternalBroadcastsSaveADocumentAndRefuseAnInvalidOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite)
	ctx := t.Context()
	doc := `[{"type":"paragraph","content":[{"type":"text","text":"Hello ","styles":{}},{"type":"variable","props":{"name":"first_name"}}]}]`

	// test writes: the create over /api is the operation under test: the Broadcast document it returns
	res, err := testhelper.CreateEmailBroadcast(ctx, c, &externalapi.CreateEmailBroadcastInput{
		Name: "Authored",
		Variants: testhelper.ExternalEmailVariants(externalapi.EmailBroadcastVariantInput{
			Subject:     externalapi.NewOptString("Hi"),
			PreviewText: externalapi.NewOptPreviewText("A line for the inbox"),
			Doc:         testhelper.Blocks[[]externalapi.EmailBlock](t, doc),
		}),
		SegmentID: externalapi.NewOptEntityID(entityIDString(fixtures.SegmentAllContactsAcmeID)),
	})
	require.NoError(t, err)
	assert.Contains(t, res.Response.Variants[0].Body, "Hello {{ first_name }}")
	assert.Contains(t, res.Response.Variants[0].Body, "A line for the inbox")
	assert.Equal(t, "A line for the inbox", res.Response.Variants[0].PreviewText)
	written, err := json.Marshal(res.Response.Variants[0].Doc)
	require.NoError(t, err)
	assert.JSONEq(t, doc, string(written))
	kit, err := env.ExternalScoped(t, apitokens.ScopeTemplatesRead).BrandKitGet(ctx)
	require.NoError(t, err)
	assert.Equal(t, externalapi.HexColor(kit.Response.AccentColor), res.Response.Variants[0].Style.AccentColor, "a write without a style takes the Brand kit's")

	// An update of the subject alone renders the body again from the stored content.
	params := externalapi.EmailBroadcastsUpdateParams{BroadcastID: res.Response.ID, IfMatch: res.ETag}
	// test writes: the update over /api is the operation under test: the Broadcast document it returns
	renamed, err := testhelper.UpdateEmailBroadcast(ctx, c, &externalapi.UpdateEmailBroadcastInput{Variants: testhelper.ExternalEmailVariantEdit(externalapi.UpdateEmailBroadcastVariantInput{Subject: externalapi.NewOptString("Hello")})}, params)
	require.NoError(t, err)
	assert.Equal(t, res.Response.Variants[0].Body, renamed.Variants[0].Body)
	assert.Equal(t, res.Response.Variants[0].Style, renamed.Variants[0].Style)

	// An invalid document of a draft written in the editor is refused with every reason.
	authored := externalapi.EmailBroadcastsUpdateParams{IfMatch: testhelper.ETag(env.BroadcastRevision(ctx, t, fixtures.BroadcastAuthoredID)), BroadcastID: entityIDString(fixtures.BroadcastAuthoredID)}
	stored := *env.VariantOf(ctx, fixtures.BroadcastAuthoredID).Body
	// test writes: 400 lists every reason and nothing is stored
	_, err = testhelper.UpdateEmailBroadcast(ctx, c, &externalapi.UpdateEmailBroadcastInput{Variants: testhelper.ExternalEmailVariantEdit(externalapi.UpdateEmailBroadcastVariantInput{
		Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, `[{"type":"heading","props":{"level":4}},{"type":"button","props":{"text":"Go","url":"javascript:alert(1)"}}]`),
	}),
	}, authored)
	r := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(r.Errors), "/variants/0/doc/0/props/level")
	assert.Contains(t, testhelper.FieldDetails(r.Errors), "/variants/0/doc/1/props/url")
	assert.Equal(t, stored, *env.VariantOf(ctx, fixtures.BroadcastAuthoredID).Body, "nothing is stored")
}

// An external read-then-write keeps an email step's content (ADR 0218): the step carries its
// document, style and preview text on read with the body rendered from them, a step written without
// a style takes the Brand kit's, and writing back what was read with a new document round-trips.
func TestExternalAutomationEmailStepsCarryTheDocument(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	ctx := t.Context()
	kit := env.Unscoped.BrandKit.GetX(ctx, fixtures.BrandKitAcmeID)

	res, err := c.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{
		Name: "Authored", Trigger: testhelper.ExternalTrigger("authored.signup"),
		Steps: testhelper.ExternalPathEdit(externalapi.EmailStepInput{
			Subject:     "Hi",
			PreviewText: externalapi.NewOptPreviewText("A gift inside"),
			Doc:         testhelper.ExternalBlocks(t, testhelper.VariableBlocks("Hello ", "first_name")),
		}),
	}, externalapi.AutomationsCreateParams{})
	require.NoError(t, err)
	step := res.Response.Draft.Value.Steps.Steps[0].OneOf.EmailStep
	assert.Contains(t, step.Body, "Hello {{ first_name }}")
	assert.Contains(t, step.Body, "A gift inside", "the preview text is the body's preheader")
	assert.Equal(t, "A gift inside", step.PreviewText)
	assert.Equal(t, externalapi.HexColor(kit.AccentColor), step.Style.AccentColor, "a step written without a style takes the Brand kit's")
	assert.NotNil(t, step.Doc, "the step carries its document")

	// Read, change the document, write it back: the body is read, never written.
	written := resendEmailStep(step)
	written.Doc = testhelper.ExternalBlocks(t, testhelper.ParagraphBlocks("Second"))
	upd, err := c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{Steps: testhelper.ExternalPathEdit(written)},
		externalapi.AutomationsUpdateParams{AutomationID: res.Response.ID, IfMatch: testhelper.ETag(env.AutomationRevision(ctx, t, testhelper.Key(res.Response.ID)))})
	require.NoError(t, err)
	second := upd.Response.Draft.Value.Steps.Steps[0].OneOf.EmailStep
	assert.Contains(t, second.Body, "Second")
	assert.Equal(t, step.Style, second.Style)
	assert.Equal(t, "A gift inside", second.PreviewText)

	// Written again as read, under the path's id, the step is no change: the Automation's revision
	// stays.
	revision := env.AutomationRevision(ctx, t, testhelper.Key(res.Response.ID))
	again := testhelper.ExternalPath(resendEmailStep(second))
	again.ID = externalapi.NewOptStepID(upd.Response.Draft.Value.Steps.ID)
	_, err = c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{
		Steps: externalapi.NewOptAutomationPathInput(again),
	}, externalapi.AutomationsUpdateParams{AutomationID: res.Response.ID, IfMatch: testhelper.ETag(revision)})
	require.NoError(t, err)
	after := env.AutomationRevision(ctx, t, testhelper.Key(res.Response.ID))
	assert.Equal(t, revision, after)

	// An invalid document refuses the save, naming the step and the reason; the stored step is
	// unchanged.
	bad := resendEmailStep(second)
	bad.Doc = testhelper.ExternalBlocks(t, `[{"type":"heading","props":{"level":4},"content":[]}]`)
	_, err = c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{Steps: testhelper.ExternalPathEdit(bad)},
		externalapi.AutomationsUpdateParams{AutomationID: res.Response.ID, IfMatch: testhelper.ETag(revision)})
	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), fmt.Sprintf("step %s (email)", uuid.UUID(second.ID)))
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/steps/steps/0/doc/0/props/level")
	stored := testhelper.LatestSteps(ctx, t, env.Unscoped, testhelper.Key(res.Response.ID))
	assert.Contains(t, stored.Steps[0].Payload.(automationstep.Email).Body, "Second")
}

// resendEmailStep is an email step read back as the step a write sends: its id, subject, preview
// text, style, document and Integration. The body is the server's render, so it is not written
// (ADR 0218).
func resendEmailStep(step externalapi.EmailStep) externalapi.EmailStepInput {
	return externalapi.EmailStepInput{
		ID:            externalapi.NewOptStepID(step.ID),
		Subject:       step.Subject,
		PreviewText:   externalapi.NewOptPreviewText(externalapi.PreviewText(step.PreviewText)),
		Style:         externalapi.NewOptMessageStyleInput(externalapi.MessageStyleInput(step.Style)),
		Doc:           externalapi.NewOptNilEmailBlockArray(step.Doc),
		IntegrationID: externalapi.OptNilEntityID{Value: step.IntegrationID.Value, Set: true, Null: step.IntegrationID.Null},
	}
}

// The lint takes the email's document with its style and preview text (ADR 0218), and names the
// place and the reason of what cannot render.
func TestExternalEmailLintTakesADocument(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead)
	ctx := t.Context()
	paragraph := testhelper.Blocks[[]externalapi.EmailBlock](t, `[{"type":"paragraph","content":[{"type":"text","text":"Hi ","styles":{}},{"type":"variable","props":{"name":"first_name"}}]},`+
		`{"type":"paragraph","content":[{"type":"variable","props":{"name":"unsubscribe_url"}},{"type":"text","text":" ","styles":{}},{"type":"variable","props":{"name":"postal_address"}}]}]`)
	heading := testhelper.Blocks[[]externalapi.EmailBlock](t, `[{"id":"h1","type":"heading","props":{"level":9},"content":[]}]`)
	style := externalapi.MessageStyleInput{
		BackgroundColor: "#ffffff", TextColor: "#111827", AccentColor: "#2563eb", ButtonTextColor: "#ffffff",
		HeadingFont: "Georgia, serif", BodyFont: "Arial, sans-serif", ButtonRadius: 6,
	}

	res, err := c.EmailLintReportsCreate(ctx, &externalapi.LintEmailInput{
		Subject: externalapi.NewOptString("Hello"), PreviewText: externalapi.NewOptPreviewText("A note for {{ first_name }}"),
		Style: externalapi.NewOptMessageStyleInput(style), Doc: paragraph,
	})
	require.NoError(t, err)
	got, err := c.EmailLintReportsCreate(ctx, &externalapi.LintEmailInput{Doc: heading})
	require.NoError(t, err)

	assert.Empty(t, res.Errors)
	assert.Empty(t, res.Warnings)
	codes := lo.Map(got.Errors, func(f externalapi.LintFinding, _ int) externalapi.LintCode { return f.Code })
	require.Equal(t, []externalapi.LintCode{externalapi.LintCodeInvalidContent}, codes)
	assert.Contains(t, got.Errors[0].Detail.Or(""), "doc[0].props.level")
}
