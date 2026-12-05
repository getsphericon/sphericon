package site_test

import (
	"net/http"
	"testing"
	"uuid"

	"github.com/go-faster/jx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automation"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/emaildoc"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func docStep(subject string, doc map[string]jx.Raw) siteapi.EmailStepInput {
	return siteapi.EmailStepInput{Subject: subject, Doc: siteapi.NewOptNilEditorDocument(doc)}
}

func TestSiteAutomationEmailStepsSaveADocumentWithItsBody(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := siteapi.EntityId(fixtures.AcmeID)

	created, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Authored", Trigger: testhelper.SiteTrigger("authored.signup"),
		Steps: testhelper.SitePathEdit(
			docStep("Hi {{ first_name }}", testhelper.ParagraphDoc("Hello {{ first_name }}")),
			siteapi.WaitStepInput{Seconds: 60},
			siteapi.EmailStepInput{Subject: "Plain", Body: siteapi.NewOptString("<p>HTML only</p>")},
		),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	res := created
	steps := res.Draft.Value.Steps.Steps
	types := stepTypes(steps)
	require.Equal(t, []siteapi.AutomationStepSumType{
		siteapi.EmailStepAutomationStepSum, siteapi.WaitStepAutomationStepSum, siteapi.EmailStepAutomationStepSum,
	}, types)
	authored, plain := steps[0].OneOf.EmailStep, steps[2].OneOf.EmailStep

	assert.Contains(t, authored.Body, "Hello {{ first_name }}")
	assert.False(t, authored.Doc.Null, "the response carries the document")
	assert.Equal(t, emaildoc.EditorVersion(), authored.EditorVersion.Value)
	assert.True(t, plain.Doc.Null, "a step with no document stays HTML-only")

	stored := testhelper.LatestSteps(ctx, t, env.DB, int64(res.ID))
	storedAuthored := storedEmail(t, stored, 0)
	assert.JSONEq(t, `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"Hello {{ first_name }}"}]}]}`, string(storedAuthored.Doc))
	assert.Equal(t, authored.Body, storedAuthored.Body)
	storedPlain := storedEmail(t, stored, 2)
	assert.Empty(t, storedPlain.Doc)

	// Saving another document rebuilds that step's body.
	updated, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Steps: testhelper.SitePathEdit(docStep("Hi", testhelper.ParagraphDoc("Second"))),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceId: workspaceID, ID: res.ID})
	require.NoError(t, err)
	upd := updated.Draft.Value.Steps.Steps[0].OneOf.EmailStep
	assert.Contains(t, upd.Body, "Second")
	assert.NotContains(t, upd.Body, "Hello")

	// A body-only write to the step clears its document.
	cleared, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Steps: testhelper.SitePathEdit(siteapi.EmailStepInput{Subject: "Hi", Body: siteapi.NewOptString("<p>Plain now</p>")}),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceId: workspaceID, ID: res.ID})
	require.NoError(t, err)
	clr := cleared.Draft.Value.Steps.Steps[0].OneOf.EmailStep
	assert.True(t, clr.Doc.Null)
	assert.False(t, clr.EditorVersion.Set)
	stored = testhelper.LatestSteps(ctx, t, env.DB, int64(res.ID))
	storedCleared := storedEmail(t, stored, 0)
	assert.Empty(t, storedCleared.Doc)
	assert.Empty(t, storedCleared.EditorVersion)
}

func TestSiteAutomationInvalidDocumentRefusesTheWholeSaveNamingTheStep(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := siteapi.EntityId(fixtures.AcmeID)

	bad := map[string]jx.Raw{"type": jx.Raw(`"doc"`), "content": jx.Raw(`[{"type":"heading","attrs":{"level":9},"content":[{"type":"text","text":"x"}]}]`)}
	broken := docStep("Broken", bad)
	broken.ID = siteapi.NewOptStepId(siteapi.StepId(uuid.MustParse("5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1b02")))
	_, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Refused", Trigger: testhelper.SiteTrigger("refused.signup"),
		Steps: testhelper.SitePathEdit(
			docStep("Fine", testhelper.ParagraphDoc("Fine")),
			broken,
		),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceId: workspaceID})
	refused := testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)
	assert.Contains(t, refused.Detail.Value, "step 5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1b02 (email)")

	_, err = c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{Name: "Probe", Trigger: testhelper.SiteTrigger("probe.signup")}, siteapi.SiteAutomationsCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	stored, err := env.DB.Automation.Query().
		Where(automation.WorkspaceID(fixtures.AcmeID), automation.NameIn("Refused", "Probe")).
		Select(automation.FieldName).Strings(ctx)
	require.NoError(t, err)
	assert.Equal(t, []string{"Probe"}, stored, "the refused saves stored nothing")
}

// A document saved again is the one the step holds, though jsonb keeps its keys in another order
// (ADR 0169): the save changes nothing and the Automation's revision stays.
func TestSiteAutomationDocumentSavedAgainIsNoChange(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := siteapi.EntityId(fixtures.AcmeID)
	step := docStep("Hi", testhelper.ParagraphDoc("Hello {{ first_name }}"))
	created, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Saved twice", Trigger: testhelper.SiteTrigger("saved.twice"), Steps: testhelper.SitePathEdit(step),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	// The same Step saved again, under the ids it was given.
	read := created.Draft.Value.Steps
	step.ID = siteapi.NewOptStepId(read.Steps[0].OneOf.EmailStep.ID)
	again := testhelper.SitePath(step)
	again.ID = siteapi.NewOptStepId(read.ID)

	saved, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{Steps: siteapi.NewOptAutomationPathInput(again)},
		siteapi.SiteAutomationsUpdateParams{WorkspaceId: workspaceID, ID: created.ID})

	require.NoError(t, err)
	assert.Equal(t, created.Revision, saved.Revision)
}

// An email step written in the editor is sent back as the console read it, its body beside its
// document (ADR 0206): the body sent is not read, the server renders it from the document, and the
// step saved as read changes nothing.
func TestSiteAutomationEmailStepSentBackAsReadKeepsItsDocument(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := siteapi.EntityId(fixtures.AcmeID)
	created, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "As read", Trigger: testhelper.SiteTrigger("as.read"),
		Steps: testhelper.SitePathEdit(docStep("Hi", testhelper.ParagraphDoc("Hello"))),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	read := created.Draft.Value.Steps.Steps[0].OneOf.EmailStep
	asRead := testhelper.Resend[siteapi.EmailStepInput](t, &siteapi.EmailStep{
		ID: read.ID, Type: read.Type, Subject: read.Subject, Body: read.Body, Doc: read.Doc, IntegrationId: read.IntegrationId,
	})
	stale := asRead
	stale.Body = siteapi.NewOptString("<p>Stale</p>")
	stale.Doc = siteapi.NewOptNilEditorDocument(testhelper.ParagraphDoc("Rewritten"))

	// The path as read: under the id it was given.
	path := testhelper.SitePath(asRead)
	path.ID = siteapi.NewOptStepId(created.Draft.Value.Steps.ID)

	unchanged, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{Steps: siteapi.NewOptAutomationPathInput(path)},
		siteapi.SiteAutomationsUpdateParams{WorkspaceId: workspaceID, ID: created.ID})
	require.NoError(t, err)
	rewritten, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{Steps: testhelper.SitePathEdit(stale)},
		siteapi.SiteAutomationsUpdateParams{WorkspaceId: workspaceID, ID: created.ID})
	require.NoError(t, err)

	assert.Equal(t, created.Revision, unchanged.Revision, "the step saved as read changes nothing")
	body := rewritten.Draft.Value.Steps.Steps[0].OneOf.EmailStep.Body
	assert.Contains(t, body, "Rewritten")
	assert.NotContains(t, body, "Stale")
}
