package site_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automation"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocks"
)

// docStep is an email step written as a document of Email blocks (ADR 0218), with no style of its
// own: the save takes the Brand kit's.
func docStep(t *testing.T, subject, doc string) siteapi.EmailStepInput {
	t.Helper()
	return siteapi.EmailStepInput{Subject: subject, Doc: testhelper.SiteBlocks(t, doc)}
}

// acmeStyle is the style of Acme's Brand kit (fixtures/brand_kits.yml), which a step written without
// one takes.
var acmeStyle = siteapi.MessageStyle{
	BackgroundColor: "#ffffff", TextColor: "#202124", AccentColor: "#1a73e8", ButtonTextColor: "#ffffff",
	HeadingFont: "Arial, sans-serif", BodyFont: "Arial, sans-serif", ButtonRadius: 4,
}

// An email step is its subject, preview text, style and document (ADR 0218): the save renders its
// body from them, and a read gives back what was written with that body. A step written without a
// style takes the Brand kit's; one with nothing written has no body.
func TestSiteAutomationEmailStepsSaveADocumentWithItsStylePreviewTextAndBody(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	doc := `[{"type":"heading","props":{"level":2},"content":[{"type":"text","text":"Hello ","styles":{}},{"type":"variable","props":{"name":"first_name"}}]},` +
		`{"type":"paragraph","content":[{"type":"text","text":"You signed up for ","styles":{}},{"type":"variable","props":{"name":"event.properties.plan"}}]}]`
	authored := docStep(t, "Hi {{ first_name }}", doc)
	authored.PreviewText = siteapi.NewOptPreviewText("Your first lesson is ready")
	styled := docStep(t, "Styled", testhelper.ParagraphBlocks("In spring colors"))
	styled.Style = siteapi.NewOptMessageStyleInput(siteapi.MessageStyleInput(springStyle))

	created, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Authored", Trigger: testhelper.SiteTrigger("authored.signup"),
		Steps: testhelper.SitePathEdit(
			authored,
			siteapi.WaitStepInput{Seconds: 60},
			siteapi.EmailStepInput{Subject: "Unwritten"},
			styled,
		),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	steps := created.Draft.Value.Steps.Steps
	require.Equal(t, []siteapi.AutomationStepSumType{
		siteapi.EmailStepAutomationStepSum, siteapi.WaitStepAutomationStepSum,
		siteapi.EmailStepAutomationStepSum, siteapi.EmailStepAutomationStepSum,
	}, stepTypes(steps))
	first, unwritten, spring := steps[0].OneOf.EmailStep, steps[2].OneOf.EmailStep, steps[3].OneOf.EmailStep

	assert.Equal(t, "Your first lesson is ready", first.PreviewText)
	assert.Equal(t, acmeStyle, first.Style, "a step written without a style takes the Brand kit's")
	assert.Contains(t, first.Body, "Hello {{ first_name }}</h2>")
	assert.Contains(t, first.Body, "{{ event.properties.plan }}")
	assert.Contains(t, first.Body, "Your first lesson is ready", "the preview text is the body's preheader")
	assert.Contains(t, first.Body, "color:#202124")
	written, err := json.Marshal(first.Doc)
	require.NoError(t, err)
	assert.JSONEq(t, doc, string(written))
	assert.Nil(t, unwritten.Doc, "a step with no document has nothing written")
	assert.Empty(t, unwritten.Body)
	assert.Equal(t, springStyle, spring.Style)
	assert.Contains(t, spring.Body, "background-color:#fdf6e3")

	read, err := c.SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{WorkspaceID: workspaceID, AutomationID: created.ID})
	require.NoError(t, err)
	assert.Equal(t, first, read.Draft.Value.Steps.Steps[0].OneOf.EmailStep)

	// Saving another document renders that step's body again.
	updated, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Steps: testhelper.SitePathEdit(docStep(t, "Hi", testhelper.ParagraphBlocks("Second"))),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceID: workspaceID, AutomationID: created.ID})
	require.NoError(t, err)
	again := updated.Draft.Value.Steps.Steps[0].OneOf.EmailStep
	assert.Contains(t, again.Body, "Second")
	assert.NotContains(t, again.Body, "Hello")
}

// An invalid document or style refuses the whole save, naming the Step and every
// reason under its path within the step's place in the request; nothing is stored (ADR 0040).
func TestSiteAutomationInvalidDocumentRefusesTheWholeSaveNamingTheStep(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	for _, tc := range []struct {
		name   string
		step   func(siteapi.EmailStepInput) siteapi.EmailStepInput
		reason string
	}{
		{"a heading of level 4", func(s siteapi.EmailStepInput) siteapi.EmailStepInput {
			s.Doc = testhelper.SiteBlocks(t, `[{"type":"heading","props":{"level":4}}]`)
			return s
		}, ".doc[0].props.level"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			broken := tc.step(docStep(t, "Broken", testhelper.ParagraphBlocks("Broken")))
			broken.ID = siteapi.NewOptStepID(siteapi.StepID(uuid.MustParse("5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1b02")))
			_, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
				Name: "Refused", Trigger: testhelper.SiteTrigger("refused.signup"),
				Steps: testhelper.SitePathEdit(docStep(t, "Fine", testhelper.ParagraphBlocks("Fine")), broken),
			}, siteapi.SiteAutomationsCreateParams{WorkspaceID: workspaceID})

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, testhelper.SiteMessage(refused), "step 5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1b02 (email)")
			assert.Contains(t, map[string]string(refused.Fields), "steps.steps[1]"+tc.reason, "the refusal sits at its path in the step's place in the request")
		})
	}

	_, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{Name: "Probe", Trigger: testhelper.SiteTrigger("probe.signup")}, siteapi.SiteAutomationsCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	stored, err := env.Unscoped.Automation.Query().
		Where(automation.WorkspaceID(fixtures.AcmeID), automation.NameIn("Refused", "Probe")).
		Select(automation.FieldName).Strings(ctx)
	require.NoError(t, err)
	assert.Equal(t, []string{"Probe"}, stored, "the refused saves stored nothing")
}

// A step saved again as it was read is the one the step holds, though jsonb keeps its keys in
// another order (ADR 0169): the save changes nothing and the Automation's revision stays. A step a
// client writes again without its style keeps the one it holds.
func TestSiteAutomationDocumentSavedAgainIsNoChange(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	step := docStep(t, "Hi", testhelper.ParagraphBlocks("Hello {{ first_name }}"))
	step.PreviewText = siteapi.NewOptPreviewText("A gift inside")
	created, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Saved twice", Trigger: testhelper.SiteTrigger("saved.twice"), Steps: testhelper.SitePathEdit(step),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	read := created.Draft.Value.Steps
	readStep := read.Steps[0].OneOf.EmailStep
	step.ID = siteapi.NewOptStepID(readStep.ID)

	for name, again := range map[string]siteapi.EmailStepInput{
		"as read, with its style": func() siteapi.EmailStepInput {
			s := step
			s.Style = siteapi.NewOptMessageStyleInput(siteapi.MessageStyleInput(readStep.Style))
			return s
		}(),
		"without a style": step,
	} {
		t.Run(name, func(t *testing.T) {
			path := testhelper.SitePath(again)
			path.ID = siteapi.NewOptStepID(read.ID)

			saved, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{Steps: siteapi.NewOptAutomationPathInput(path)},
				siteapi.SiteAutomationsUpdateParams{WorkspaceID: workspaceID, AutomationID: created.ID})

			require.NoError(t, err)
			assert.Equal(t, created.Revision, saved.Revision)
		})
	}
}

// The style a step stores is the one it was saved with: a later change of the Brand kit changes no
// step already written (ADR 0218).
func TestSiteAutomationStepKeepsItsStyleWhenTheBrandKitChanges(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	created, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Branded", Trigger: testhelper.SiteTrigger("branded.signup"),
		Steps: testhelper.SitePathEdit(docStep(t, "Hi", testhelper.ParagraphBlocks("Hello"))),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)

	// The Brand kit save is the transition under test: a step already written keeps the style it was saved with.
	read := getBrandKit(t, c, testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
	body := testhelper.Resend[siteapi.SiteSaveBrandKitInput](t, read)
	body.AccentColor = "#00aa00"
	_, err = c.SiteBrandKitSave(ctx, &body, siteapi.SiteBrandKitSaveParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)

	stored := storedEmail(t, testhelper.LatestSteps(ctx, t, env.Unscoped, testhelper.Key(created.ID)), 0)
	assert.Equal(t, &emailblocks.Style{
		BackgroundColor: "#ffffff", TextColor: "#202124", AccentColor: "#1a73e8", ButtonTextColor: "#ffffff",
		HeadingFont: "Arial, sans-serif", BodyFont: "Arial, sans-serif", ButtonRadius: 4,
	}, stored.Style)
}

// A step written again without a style keeps the one it holds, as a Template or a Broadcast does,
// whatever the Brand kit is now; a new step written without one takes the Brand kit's (ADR 0218).
func TestSiteAutomationStepWrittenAgainWithoutAStyleKeepsItsOwn(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	step := docStep(t, "Hi", testhelper.ParagraphBlocks("In spring colors"))
	step.Style = siteapi.NewOptMessageStyleInput(siteapi.MessageStyleInput(springStyle))
	created, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Spring", Trigger: testhelper.SiteTrigger("spring.signup"), Steps: testhelper.SitePathEdit(step),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: workspaceID})
	require.NoError(t, err)
	read := created.Draft.Value.Steps
	again := docStep(t, "Hi", testhelper.ParagraphBlocks("In spring colors"))
	again.ID = siteapi.NewOptStepID(read.Steps[0].OneOf.EmailStep.ID)
	path := testhelper.SitePath(again, docStep(t, "Later", testhelper.ParagraphBlocks("Branded")))
	path.ID = siteapi.NewOptStepID(read.ID)

	saved, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{Steps: siteapi.NewOptAutomationPathInput(path)},
		siteapi.SiteAutomationsUpdateParams{WorkspaceID: workspaceID, AutomationID: created.ID})

	require.NoError(t, err)
	steps := saved.Draft.Value.Steps.Steps
	assert.Equal(t, []siteapi.MessageStyle{springStyle, acmeStyle}, []siteapi.MessageStyle{steps[0].OneOf.EmailStep.Style, steps[1].OneOf.EmailStep.Style})
	assert.Equal(t, created.Draft.Value.Steps.Steps[0].OneOf.EmailStep.Body, steps[0].OneOf.EmailStep.Body)
}
