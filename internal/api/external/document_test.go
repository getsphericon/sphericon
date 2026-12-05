package external_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"uuid"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/emailtemplate"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/automationstep"
	"github.com/getsphericon/sphericon/internal/kernel/emaildoc"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The external API takes the editor's document under the same rules as the site (ADR 0040).

func badHeadingDoc() map[string]jx.Raw {
	return map[string]jx.Raw{
		"type":    jx.Raw(`"doc"`),
		"content": jx.Raw(`[{"type":"heading","attrs":{"level":9},"content":[{"type":"text","text":"x"}]}]`),
	}
}

func TestExternalTemplatesSaveADocumentWithItsBody(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite)
	ctx := t.Context()

	res, err := c.TemplatesCreate(ctx, &externalapi.CreateTemplateInput{
		Name:    "Authored",
		Subject: externalapi.NewOptString("Hi {{ first_name }}"),
		Doc:     externalapi.NewOptEditorDocument(testhelper.ParagraphDoc("Hello {{ first_name }}")),
	})
	require.NoError(t, err)
	assert.Contains(t, res.Body, "Hello {{ first_name }}")
	assert.False(t, res.Doc.Null, "the response carries the document")
	assert.Equal(t, emaildoc.EditorVersion(), res.EditorVersion.Value)

	row := env.DB.EmailTemplate.GetX(ctx, int64(res.ID))
	assert.Equal(t, res.Body, row.Body)
	assert.JSONEq(t, `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Hello {{ first_name }}"}]}]}`, string(row.Doc))

	// A read returns the document: an agent copies a Template by reading it and writing a new one.
	read, err := c.TemplatesGet(ctx, externalapi.TemplatesGetParams{ID: res.ID})
	require.NoError(t, err)
	want, err := json.Marshal(res.Doc.Value)
	require.NoError(t, err)
	have, err := json.Marshal(read.Doc.Value)
	require.NoError(t, err)
	assert.JSONEq(t, string(want), string(have))

	// Saving another document rebuilds the body.
	upd, err := c.TemplatesUpdate(ctx, &externalapi.UpdateTemplateInput{
		Revision: read.Revision,
		Doc:      externalapi.NewOptEditorDocument(testhelper.ParagraphDoc("Second")),
	}, externalapi.TemplatesUpdateParams{ID: res.ID})
	require.NoError(t, err)
	assert.Contains(t, upd.Body, "Second")
	assert.NotContains(t, upd.Body, "Hello")
}

func TestExternalTemplateBodyOnlyWriteStoresNoDocument(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite)
	ctx := t.Context()

	res, err := c.TemplatesCreate(ctx, &externalapi.CreateTemplateInput{
		Name: "Html", Body: externalapi.NewOptString("<p>Hi</p>"),
	})
	require.NoError(t, err)
	assert.True(t, res.Doc.Null, "a body sent as HTML has no document")
	row := env.DB.EmailTemplate.GetX(ctx, int64(res.ID))
	assert.Empty(t, row.Doc)
	assert.Nil(t, row.EditorVersion)

	// A body written over a document clears it.
	id := entityIDString(fixtures.TemplateAuthoredID)
	authored := env.DB.EmailTemplate.GetX(ctx, int64(id))
	clr, err := c.TemplatesUpdate(ctx, &externalapi.UpdateTemplateInput{Revision: externalapi.Revision(authored.Revision), Body: externalapi.NewOptString("<p>Plain</p>")},
		externalapi.TemplatesUpdateParams{ID: id})
	require.NoError(t, err)
	assert.True(t, clr.Doc.Null)
	row = env.DB.EmailTemplate.GetX(ctx, int64(id))
	assert.Empty(t, row.Doc)
	assert.Nil(t, row.EditorVersion)
	assert.Equal(t, "<p>Plain</p>", row.Body)
}

// /api writes a body or a document, not both: the console's body beside its document is a /site
// rule (ADR 0206).
func TestExternalTemplatesRefuseABodyAndADocumentTogether(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite)

	_, err := c.TemplatesCreate(t.Context(), &externalapi.CreateTemplateInput{
		Name: "Both", Body: externalapi.NewOptString("<p>x</p>"),
		Doc: externalapi.NewOptEditorDocument(testhelper.ParagraphDoc("x")),
	})
	testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)
}

func TestExternalTemplatesRefuseAnInvalidDocumentWithTheReasonAndStoreNothing(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite)
	ctx := t.Context()

	_, err := c.TemplatesCreate(ctx, &externalapi.CreateTemplateInput{
		Name: "Bad", Doc: externalapi.NewOptEditorDocument(badHeadingDoc()),
	})
	refused := testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Contains(t, refused.Detail.Or(""), "level")

	_, err = c.TemplatesCreate(ctx, &externalapi.CreateTemplateInput{
		Name: "Both", Body: externalapi.NewOptString("<p>x</p>"),
		Doc: externalapi.NewOptEditorDocument(testhelper.ParagraphDoc("x")),
	})
	testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)

	// A document written under an injection is refused as any other invalid one: it names
	// what is wrong with the document, never repairs it.
	hostile := map[string]jx.Raw{
		"type": jx.Raw(`"doc"`),
		"content": jx.Raw(`[{"type":"paragraph","content":[{"type":"text","text":"x","marks":[` +
			`{"type":"link","attrs":{"href":"javascript:alert(1)"}}]}]}]`),
	}
	_, err = c.TemplatesCreate(ctx, &externalapi.CreateTemplateInput{
		Name: "Hostile", Doc: externalapi.NewOptEditorDocument(hostile),
	})
	hostileRefused := testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Contains(t, hostileRefused.Detail.Or(""), "absolute URL")

	stored := env.DB.EmailTemplate.Query().Where(emailtemplate.NameIn("Bad", "Both", "Hostile")).IDsX(ctx)
	assert.Empty(t, stored, "nothing is stored")
}

func TestExternalBroadcastsSaveADocumentAndRefuseAnInvalidOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite)
	ctx := t.Context()

	res, err := c.BroadcastsCreate(ctx, &externalapi.CreateBroadcastInput{
		Name:      "Authored",
		Content:   testhelper.ExternalEmail(externalapi.EmailBroadcastContentInput{Subject: externalapi.NewOptString("Hi"), Doc: externalapi.NewOptEditorDocument(testhelper.ParagraphDoc("Hello {{ first_name }}"))}),
		SegmentId: externalapi.NewOptEntityId(fixtures.SegmentAllContactsAcmeID),
	})
	require.NoError(t, err)
	assert.Contains(t, testhelper.ExternalEmailOf(res).Body, "Hello {{ first_name }}")
	assert.False(t, testhelper.ExternalEmailOf(res).Doc.Null)
	assert.Equal(t, emaildoc.EditorVersion(), testhelper.ExternalEmailOf(res).EditorVersion.Value)
	row := env.DB.Broadcast.GetX(ctx, int64(res.ID))
	assert.Equal(t, testhelper.ExternalEmailOf(res).Body, *row.Body)
	assert.NotEmpty(t, row.Doc)

	// The edits go to a draft written in the editor.
	authored := externalapi.BroadcastsUpdateParams{ID: entityIDString(fixtures.BroadcastAuthoredID)}
	stored := *env.DB.Broadcast.GetX(ctx, fixtures.BroadcastAuthoredID).Body
	_, err = c.BroadcastsUpdate(ctx, &externalapi.UpdateBroadcastInput{Revision: externalapi.Revision(env.BroadcastRevision(ctx, t, int64(authored.ID))),
		Content: testhelper.ExternalEmailEdit(externalapi.EmailBroadcastContentInput{Doc: externalapi.NewOptEditorDocument(badHeadingDoc())}),
	}, authored)
	r := testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Contains(t, r.Detail.Or(""), "level")
	assert.Equal(t, stored, *env.DB.Broadcast.GetX(ctx, fixtures.BroadcastAuthoredID).Body, "nothing is stored")

	_, err = c.BroadcastsUpdate(ctx, &externalapi.UpdateBroadcastInput{Revision: externalapi.Revision(env.BroadcastRevision(ctx, t, int64(authored.ID))),
		Content: testhelper.ExternalEmailEdit(externalapi.EmailBroadcastContentInput{Body: externalapi.NewOptString("<p>x</p>"), Doc: externalapi.NewOptEditorDocument(testhelper.ParagraphDoc("x"))}),
	}, authored)
	testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)

	_, err = c.BroadcastsUpdate(ctx, &externalapi.UpdateBroadcastInput{Revision: externalapi.Revision(env.BroadcastRevision(ctx, t, int64(authored.ID))), Content: testhelper.ExternalEmailEdit(externalapi.EmailBroadcastContentInput{Body: externalapi.NewOptString("<p>Plain</p>")})},
		authored)
	require.NoError(t, err)
	assert.Empty(t, env.DB.Broadcast.GetX(ctx, fixtures.BroadcastAuthoredID).Doc)
}

// An external read-then-write keeps an email step's document: the step carries it on read, and
// writing the document alone (as the site does) round-trips.
func TestExternalAutomationEmailStepsCarryTheDocument(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	ctx := t.Context()

	res, err := c.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{
		Name: "Authored", Trigger: testhelper.ExternalTrigger("authored.signup"),
		Steps: testhelper.ExternalPathEdit(externalapi.EmailStepInput{
			Subject: "Hi",
			Doc:     externalapi.NewOptNilEditorDocument(testhelper.ParagraphDoc("Hello {{ first_name }}")),
		}),
	})
	require.NoError(t, err)
	step := res.Draft.Value.Steps.Steps[0].OneOf.EmailStep
	assert.Contains(t, step.Body, "Hello {{ first_name }}")
	assert.False(t, step.Doc.Null, "the step carries its document")
	assert.Equal(t, emaildoc.EditorVersion(), step.EditorVersion.Value)

	// Read, change the document, write it back (without the body).
	written := resendEmailStep(t, step)
	written.Body = externalapi.OptString{}
	written.Doc = externalapi.NewOptNilEditorDocument(testhelper.ParagraphDoc("Second"))
	upd, err := c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{Revision: externalapi.Revision(env.AutomationRevision(ctx, t, int64(res.ID))), Steps: testhelper.ExternalPathEdit(written)},
		externalapi.AutomationsUpdateParams{ID: res.ID})
	require.NoError(t, err)
	second := upd.Draft.Value.Steps.Steps[0].OneOf.EmailStep
	assert.Contains(t, second.Body, "Second")
	assert.False(t, second.Doc.Null)

	// Writing the body with the document is refused, naming the step.
	_, err = c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{Revision: externalapi.Revision(env.AutomationRevision(ctx, t, int64(res.ID))), Steps: testhelper.ExternalPathEdit(resendEmailStep(t, second))},
		externalapi.AutomationsUpdateParams{ID: res.ID})
	refused := testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Contains(t, refused.Detail.Or(""), fmt.Sprintf("step %s (email)", uuid.UUID(second.ID)))

	// An invalid document refuses the save; the stored step is unchanged.
	bad := resendEmailStep(t, second)
	bad.Body = externalapi.OptString{}
	bad.Doc = externalapi.NewOptNilEditorDocument(badHeadingDoc())
	_, err = c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{Revision: externalapi.Revision(env.AutomationRevision(ctx, t, int64(res.ID))), Steps: testhelper.ExternalPathEdit(bad)},
		externalapi.AutomationsUpdateParams{ID: res.ID})
	testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)
	stored := testhelper.LatestSteps(ctx, t, env.DB, int64(res.ID))
	assert.Contains(t, stored.Steps[0].Payload.(automationstep.Email).Body, "Second")
}

// resendEmailStep is an email step read back as the step a write sends: the editor version is the
// save's own, so it is left out.
func resendEmailStep(t *testing.T, step externalapi.EmailStep) externalapi.EmailStepInput {
	t.Helper()
	step.EditorVersion = externalapi.OptString{}
	return testhelper.Resend[externalapi.EmailStepInput](t, &step)
}

func TestExternalEmailLintTakesADocument(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead)
	ctx := t.Context()

	res, err := c.EmailLintLint(ctx, &externalapi.LintEmailInput{Doc: externalapi.NewOptEditorDocument(testhelper.ParagraphDoc("Hi {{ first_name }}"))})
	require.NoError(t, err)
	assert.Empty(t, res.Errors)

	got, err := c.EmailLintLint(ctx, &externalapi.LintEmailInput{Doc: externalapi.NewOptEditorDocument(badHeadingDoc())})
	require.NoError(t, err)
	codes := lo.Map(got.Errors, func(f externalapi.LintFinding, _ int) externalapi.LintCode { return f.Code })
	require.Equal(t, []externalapi.LintCode{externalapi.LintCodeInvalidContent}, codes)
	assert.Contains(t, got.Errors[0].Detail.Or(""), "level")

	_, err = c.EmailLintLint(ctx, &externalapi.LintEmailInput{
		Body: externalapi.NewOptString("<p>x</p>"), Doc: externalapi.NewOptEditorDocument(testhelper.ParagraphDoc("x")),
	})
	testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)

	_, err = c.EmailLintLint(ctx, &externalapi.LintEmailInput{})
	testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)
}
