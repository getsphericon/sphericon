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
		"content": jx.Raw(`[{"type":"container","content":[{"type":"heading","attrs":{"level":9},"content":[{"type":"text","text":"x"}]}]}]`),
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
	assert.JSONEq(t, `{"type":"doc","content":[{"type":"container","content":[{"type":"paragraph","content":[{"type":"text","text":"Hello {{ first_name }}"}]}]}]}`, string(row.Doc))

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

func TestExternalTemplatesRefuseAnInvalidDocumentWithTheReasonAndStoreNothing(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite)
	ctx := t.Context()

	_, err := c.TemplatesCreate(ctx, &externalapi.CreateTemplateInput{
		Name: "Bad", Doc: externalapi.NewOptEditorDocument(badHeadingDoc()),
	})
	refused := testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Contains(t, refused.Detail.Or(""), "level")

	// A document written under an injection is refused as any other invalid one: it names
	// what is wrong with the document, never repairs it.
	hostile := map[string]jx.Raw{
		"type": jx.Raw(`"doc"`),
		"content": jx.Raw(`[{"type":"container","content":[{"type":"paragraph","content":[{"type":"text","text":"x","marks":[` +
			`{"type":"link","attrs":{"href":"javascript:alert(1)"}}]}]}]}]`),
	}
	_, err = c.TemplatesCreate(ctx, &externalapi.CreateTemplateInput{
		Name: "Hostile", Doc: externalapi.NewOptEditorDocument(hostile),
	})
	hostileRefused := testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Contains(t, hostileRefused.Detail.Or(""), "absolute URL")

	stored := env.DB.EmailTemplate.Query().Where(emailtemplate.NameIn("Bad", "Hostile")).IDsX(ctx)
	assert.Empty(t, stored, "nothing is stored")
}

func TestExternalBroadcastsSaveADocumentAndRefuseAnInvalidOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite)
	ctx := t.Context()

	res, err := c.BroadcastsEmailCreate(ctx, &externalapi.CreateEmailBroadcastInput{
		Name:      "Authored",
		Content:   testhelper.ExternalEmailContent(externalapi.EmailBroadcastContentInput{Subject: externalapi.NewOptString("Hi"), Doc: externalapi.NewOptEditorDocument(testhelper.ParagraphDoc("Hello {{ first_name }}"))}),
		SegmentId: externalapi.NewOptEntityId(fixtures.SegmentAllContactsAcmeID),
	})
	require.NoError(t, err)
	assert.Contains(t, res.Content.Body, "Hello {{ first_name }}")
	assert.False(t, res.Content.Doc.Null)
	assert.Equal(t, emaildoc.EditorVersion(), res.Content.EditorVersion.Value)
	row := env.DB.Broadcast.GetX(ctx, int64(res.ID))
	assert.Equal(t, res.Content.Body, *row.Body)
	assert.NotEmpty(t, row.Doc)

	// The edits go to a draft written in the editor.
	authored := externalapi.BroadcastsEmailUpdateParams{ID: entityIDString(fixtures.BroadcastAuthoredID)}
	stored := *env.DB.Broadcast.GetX(ctx, fixtures.BroadcastAuthoredID).Body
	_, err = c.BroadcastsEmailUpdate(ctx, &externalapi.UpdateEmailBroadcastInput{Revision: externalapi.Revision(env.BroadcastRevision(ctx, t, int64(authored.ID))),
		Content: testhelper.ExternalEmailContent(externalapi.EmailBroadcastContentInput{Doc: externalapi.NewOptEditorDocument(badHeadingDoc())}),
	}, authored)
	r := testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Contains(t, r.Detail.Or(""), "level")
	assert.Equal(t, stored, *env.DB.Broadcast.GetX(ctx, fixtures.BroadcastAuthoredID).Body, "nothing is stored")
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

	// Read, change the document, write it back: the body is read, never written.
	written := resendEmailStep(step)
	written.Doc = externalapi.NewOptNilEditorDocument(testhelper.ParagraphDoc("Second"))
	upd, err := c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{Revision: externalapi.Revision(env.AutomationRevision(ctx, t, int64(res.ID))), Steps: testhelper.ExternalPathEdit(written)},
		externalapi.AutomationsUpdateParams{ID: res.ID})
	require.NoError(t, err)
	second := upd.Draft.Value.Steps.Steps[0].OneOf.EmailStep
	assert.Contains(t, second.Body, "Second")
	assert.False(t, second.Doc.Null)

	// An invalid document refuses the save, naming the step; the stored step is unchanged.
	bad := resendEmailStep(second)
	bad.Doc = externalapi.NewOptNilEditorDocument(badHeadingDoc())
	_, err = c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{Revision: externalapi.Revision(env.AutomationRevision(ctx, t, int64(res.ID))), Steps: testhelper.ExternalPathEdit(bad)},
		externalapi.AutomationsUpdateParams{ID: res.ID})
	refused := testhelper.ExternalRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Contains(t, refused.Detail.Or(""), fmt.Sprintf("step %s (email)", uuid.UUID(second.ID)))
	stored := testhelper.LatestSteps(ctx, t, env.DB, int64(res.ID))
	assert.Contains(t, stored.Steps[0].Payload.(automationstep.Email).Body, "Second")
}

// resendEmailStep is an email step read back as the step a write sends: its id, subject, document
// and Integration. The body is the server's render and the editor version the save's own, so
// neither is written (ADR 0216).
func resendEmailStep(step externalapi.EmailStep) externalapi.EmailStepInput {
	return externalapi.EmailStepInput{
		ID:            externalapi.NewOptStepId(step.ID),
		Subject:       step.Subject,
		Doc:           externalapi.OptNilEditorDocument{Value: step.Doc.Value, Set: true, Null: step.Doc.Null},
		IntegrationId: externalapi.OptNilEntityId{Value: step.IntegrationId.Value, Set: true, Null: step.IntegrationId.Null},
	}
}

// The lint takes the email's document with its style and preview text (ADR 0218), and names the
// place and the reason of what cannot render.
func TestExternalEmailLintTakesADocument(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead)
	ctx := t.Context()
	paragraph := []jx.Raw{jx.Raw(`{"type":"paragraph","content":[{"type":"text","text":"Hi ","styles":{}},{"type":"variable","props":{"name":"first_name"}}]}`)}
	heading := []jx.Raw{jx.Raw(`{"id":"h1","type":"heading","props":{"level":9},"content":[]}`)}
	style := externalapi.MessageStyle{
		BackgroundColor: "#ffffff", TextColor: "#111827", AccentColor: "#2563eb", ButtonTextColor: "#ffffff",
		HeadingFont: "Georgia, serif", BodyFont: "Arial, sans-serif", ButtonRadius: 6,
	}

	res, err := c.EmailLintLint(ctx, &externalapi.LintEmailInput{
		Subject: externalapi.NewOptString("Hello"), PreviewText: externalapi.NewOptString("A note for {{ first_name }}"),
		Style: externalapi.NewOptMessageStyle(style), Doc: paragraph,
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
