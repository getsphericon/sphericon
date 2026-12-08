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
	"github.com/getsphericon/sphericon/internal/kernel/automationstep"
	"github.com/getsphericon/sphericon/internal/testhelper"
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
		Name:        "Authored",
		Subject:     externalapi.NewOptString("Hi {{ first_name }}"),
		PreviewText: externalapi.NewOptPreviewText("A line for the inbox"),
		Doc:         testhelper.Blocks[externalapi.EmailDocument](t, doc),
	})
	require.NoError(t, err)
	assert.Contains(t, res.Body, "Hello {{ first_name }}")
	assert.Contains(t, res.Body, "A line for the inbox")
	assert.Equal(t, "A line for the inbox", res.PreviewText)
	kit, err := c.BrandKitGet(ctx)
	require.NoError(t, err)
	assert.Equal(t, externalapi.HexColor(kit.AccentColor), res.Style.AccentColor, "a write without a style takes the Brand kit's")

	// A read returns the content: an agent copies a Template by reading it and writing a new one.
	read, err := c.TemplatesGet(ctx, externalapi.TemplatesGetParams{ID: res.ID})
	require.NoError(t, err)
	have, err := json.Marshal(read.Doc)
	require.NoError(t, err)
	assert.JSONEq(t, doc, string(have))

	same, err := c.TemplatesUpdate(ctx, &externalapi.UpdateTemplateInput{
		Revision: read.Revision, PreviewText: externalapi.NewOptPreviewText(externalapi.PreviewText(read.PreviewText)),
		Style: externalapi.NewOptMessageStyleInput(externalapi.MessageStyleInput(read.Style)), Doc: read.Doc,
	}, externalapi.TemplatesUpdateParams{ID: res.ID})
	require.NoError(t, err)
	assert.Equal(t, read.Revision, same.Revision, "the same content again is no change")

	// Saving another document renders the body again.
	upd, err := c.TemplatesUpdate(ctx, &externalapi.UpdateTemplateInput{
		Revision: same.Revision,
		Doc:      testhelper.Blocks[externalapi.EmailDocument](t, testhelper.ParagraphBlocks("Second")),
	}, externalapi.TemplatesUpdateParams{ID: res.ID})
	require.NoError(t, err)
	assert.Contains(t, upd.Body, "Second")
	assert.NotContains(t, upd.Body, "Hello")
}

func TestExternalTemplatesRefuseAnInvalidDocumentWithTheReasonAndStoreNothing(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite)
	ctx := t.Context()

	_, err := c.TemplatesCreate(ctx, &externalapi.CreateTemplateInput{
		Name: "Bad", Doc: testhelper.Blocks[externalapi.EmailDocument](t, `[{"type":"heading","props":{"level":9}}]`),
	})
	refused := testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Contains(t, refused.Errors.Value, "doc[0].props.level")

	// A document written under an injection is refused as any other invalid one: it names
	// what is wrong with the document, never repairs it.
	hostile := `[{"type":"paragraph","content":[{"type":"link","href":"javascript:alert(1)","content":[{"type":"text","text":"x","styles":{}}]}]}]`
	_, err = c.TemplatesCreate(ctx, &externalapi.CreateTemplateInput{
		Name: "Hostile", Doc: testhelper.Blocks[externalapi.EmailDocument](t, hostile),
	})
	hostileRefused := testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Contains(t, hostileRefused.Errors.Value, "doc[0].content[0].href")

	// A style is held to the Brand kit's rules, the contract's, with a document or without one yet.
	badStyle := externalapi.NewOptMessageStyleInput(externalapi.MessageStyleInput{
		BackgroundColor: "#ffffff", TextColor: "#000000", AccentColor: "teal", ButtonTextColor: "#ffffff",
		HeadingFont: "Arial", BodyFont: "Arial", ButtonRadius: 99,
	})
	for _, doc := range []externalapi.EmailDocument{testhelper.Blocks[externalapi.EmailDocument](t, testhelper.ParagraphBlocks("Hi")), nil} {
		_, err = c.TemplatesCreate(ctx, &externalapi.CreateTemplateInput{Name: "Bad style", Doc: doc, Style: badStyle})
		styleRefused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
		assert.Contains(t, styleRefused.Errors.Value, "style.accentColor")
		assert.Contains(t, styleRefused.Errors.Value, "style.buttonRadius")
	}

	stored := env.DB.EmailTemplate.Query().Where(emailtemplate.NameIn("Bad", "Hostile", "Bad style")).IDsX(ctx)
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

	res, err := c.BroadcastsEmailCreate(ctx, &externalapi.CreateEmailBroadcastInput{
		Name: "Authored",
		Content: testhelper.ExternalEmailContent(externalapi.EmailBroadcastContentInput{
			Subject:     externalapi.NewOptString("Hi"),
			PreviewText: externalapi.NewOptPreviewText("A line for the inbox"),
			Doc:         testhelper.Blocks[externalapi.EmailDocument](t, doc),
		}),
		SegmentId: externalapi.NewOptEntityId(fixtures.SegmentAllContactsAcmeID),
	})
	require.NoError(t, err)
	assert.Contains(t, res.Content.Body, "Hello {{ first_name }}")
	assert.Contains(t, res.Content.Body, "A line for the inbox")
	assert.Equal(t, "A line for the inbox", res.Content.PreviewText)
	written, err := json.Marshal(res.Content.Doc)
	require.NoError(t, err)
	assert.JSONEq(t, doc, string(written))
	kit, err := env.ExternalScoped(t, apitokens.ScopeTemplatesRead).BrandKitGet(ctx)
	require.NoError(t, err)
	assert.Equal(t, externalapi.HexColor(kit.AccentColor), res.Content.Style.AccentColor, "a write without a style takes the Brand kit's")

	// An update of the subject alone renders the body again from the stored content.
	params := externalapi.BroadcastsEmailUpdateParams{ID: res.ID}
	renamed, err := c.BroadcastsEmailUpdate(ctx, &externalapi.UpdateEmailBroadcastInput{Revision: externalapi.Revision(env.BroadcastRevision(ctx, t, int64(res.ID))),
		Content: testhelper.ExternalEmailContent(externalapi.EmailBroadcastContentInput{Subject: externalapi.NewOptString("Hello")}),
	}, params)
	require.NoError(t, err)
	assert.Equal(t, res.Content.Body, renamed.Content.Body)
	assert.Equal(t, res.Content.Style, renamed.Content.Style)

	// An invalid document of a draft written in the editor is refused with every reason.
	authored := externalapi.BroadcastsEmailUpdateParams{ID: entityIDString(fixtures.BroadcastAuthoredID)}
	stored := *env.DB.Broadcast.GetX(ctx, fixtures.BroadcastAuthoredID).Body
	_, err = c.BroadcastsEmailUpdate(ctx, &externalapi.UpdateEmailBroadcastInput{Revision: externalapi.Revision(env.BroadcastRevision(ctx, t, int64(authored.ID))),
		Content: testhelper.ExternalEmailContent(externalapi.EmailBroadcastContentInput{
			Doc: testhelper.Blocks[externalapi.EmailDocument](t, `[{"type":"heading","props":{"level":4}},{"type":"button","props":{"text":"Go","url":"javascript:alert(1)"}}]`),
		}),
	}, authored)
	r := testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Contains(t, r.Errors.Value, "content.doc[0].props.level")
	assert.Contains(t, r.Errors.Value, "content.doc[1].props.url")
	assert.Equal(t, stored, *env.DB.Broadcast.GetX(ctx, fixtures.BroadcastAuthoredID).Body, "nothing is stored")
}

// An external read-then-write keeps an email step's content (ADR 0218): the step carries its
// document, style and preview text on read with the body rendered from them, a step written without
// a style takes the Brand kit's, and writing back what was read with a new document round-trips.
func TestExternalAutomationEmailStepsCarryTheDocument(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	ctx := t.Context()
	kit := env.DB.BrandKit.GetX(ctx, fixtures.BrandKitAcmeID)

	res, err := c.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{
		Name: "Authored", Trigger: testhelper.ExternalTrigger("authored.signup"),
		Steps: testhelper.ExternalPathEdit(externalapi.EmailStepInput{
			Subject:     "Hi",
			PreviewText: externalapi.NewOptPreviewText("A gift inside"),
			Doc:         testhelper.ExternalBlocks(t, testhelper.ParagraphBlocks("Hello {{ first_name }}")),
		}),
	})
	require.NoError(t, err)
	step := res.Draft.Value.Steps.Steps[0].OneOf.EmailStep
	assert.Contains(t, step.Body, "Hello {{ first_name }}")
	assert.Contains(t, step.Body, "A gift inside", "the preview text is the body's preheader")
	assert.Equal(t, "A gift inside", step.PreviewText)
	assert.Equal(t, externalapi.HexColor(kit.AccentColor), step.Style.AccentColor, "a step written without a style takes the Brand kit's")
	assert.NotNil(t, step.Doc, "the step carries its document")

	// Read, change the document, write it back: the body is read, never written.
	written := resendEmailStep(step)
	written.Doc = testhelper.ExternalBlocks(t, testhelper.ParagraphBlocks("Second"))
	upd, err := c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{Revision: externalapi.Revision(env.AutomationRevision(ctx, t, int64(res.ID))), Steps: testhelper.ExternalPathEdit(written)},
		externalapi.AutomationsUpdateParams{ID: res.ID})
	require.NoError(t, err)
	second := upd.Draft.Value.Steps.Steps[0].OneOf.EmailStep
	assert.Contains(t, second.Body, "Second")
	assert.Equal(t, step.Style, second.Style)
	assert.Equal(t, "A gift inside", second.PreviewText)

	// Written again as read, under the path's id, the step is no change: the Automation's revision
	// stays.
	revision := env.AutomationRevision(ctx, t, int64(res.ID))
	again := testhelper.ExternalPath(resendEmailStep(second))
	again.ID = externalapi.NewOptStepId(upd.Draft.Value.Steps.ID)
	_, err = c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{
		Revision: externalapi.Revision(revision),
		Steps:    externalapi.NewOptAutomationPathInput(again),
	}, externalapi.AutomationsUpdateParams{ID: res.ID})
	require.NoError(t, err)
	after := env.AutomationRevision(ctx, t, int64(res.ID))
	assert.Equal(t, revision, after)

	// An invalid document refuses the save, naming the step and the reason; the stored step is
	// unchanged.
	bad := resendEmailStep(second)
	bad.Doc = testhelper.ExternalBlocks(t, `[{"type":"heading","props":{"level":4},"content":[]}]`)
	_, err = c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{Revision: externalapi.Revision(revision), Steps: testhelper.ExternalPathEdit(bad)},
		externalapi.AutomationsUpdateParams{ID: res.ID})
	refused := testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Contains(t, refused.Detail.Or(""), fmt.Sprintf("step %s (email)", uuid.UUID(second.ID)))
	assert.Contains(t, refused.Errors.Value, "steps.steps[0].doc[0].props.level")
	stored := testhelper.LatestSteps(ctx, t, env.DB, int64(res.ID))
	assert.Contains(t, stored.Steps[0].Payload.(automationstep.Email).Body, "Second")
}

// resendEmailStep is an email step read back as the step a write sends: its id, subject, preview
// text, style, document and Integration. The body is the server's render, so it is not written
// (ADR 0218).
func resendEmailStep(step externalapi.EmailStep) externalapi.EmailStepInput {
	return externalapi.EmailStepInput{
		ID:            externalapi.NewOptStepId(step.ID),
		Subject:       step.Subject,
		PreviewText:   externalapi.NewOptPreviewText(externalapi.PreviewText(step.PreviewText)),
		Style:         externalapi.NewOptMessageStyleInput(externalapi.MessageStyleInput(step.Style)),
		Doc:           externalapi.NewOptNilEmailDocument(step.Doc),
		IntegrationId: externalapi.OptNilEntityId{Value: step.IntegrationId.Value, Set: true, Null: step.IntegrationId.Null},
	}
}

// The lint takes the email's document with its style and preview text (ADR 0218), and names the
// place and the reason of what cannot render.
func TestExternalEmailLintTakesADocument(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead)
	ctx := t.Context()
	paragraph := testhelper.Blocks[externalapi.EmailDocument](t, `[{"type":"paragraph","content":[{"type":"text","text":"Hi ","styles":{}},{"type":"variable","props":{"name":"first_name"}}]}]`)
	heading := testhelper.Blocks[externalapi.EmailDocument](t, `[{"id":"h1","type":"heading","props":{"level":9},"content":[]}]`)
	style := externalapi.MessageStyleInput{
		BackgroundColor: "#ffffff", TextColor: "#111827", AccentColor: "#2563eb", ButtonTextColor: "#ffffff",
		HeadingFont: "Georgia, serif", BodyFont: "Arial, sans-serif", ButtonRadius: 6,
	}

	res, err := c.EmailLintLint(ctx, &externalapi.LintEmailInput{
		Subject: externalapi.NewOptString("Hello"), PreviewText: externalapi.NewOptPreviewText("A note for {{ first_name }}"),
		Style: externalapi.NewOptMessageStyleInput(style), Doc: paragraph,
	})
	require.NoError(t, err)
	got, err := c.EmailLintLint(ctx, &externalapi.LintEmailInput{Doc: heading})
	require.NoError(t, err)

	assert.Empty(t, res.Errors)
	assert.Empty(t, res.Warnings)
	codes := lo.Map(got.Errors, func(f externalapi.LintFinding, _ int) externalapi.LintCode { return f.Code })
	require.Equal(t, []externalapi.LintCode{externalapi.LintCodeInvalidContent}, codes)
	assert.Contains(t, got.Errors[0].Detail.Or(""), "doc[0].props.level")
}
