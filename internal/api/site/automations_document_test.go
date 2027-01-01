package site_test

import (
	"net/http"
	"testing"
	"uuid"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automation"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocks"
)

// acmeStyle is the style of Acme's Brand kit (fixtures/brand_kits.yml), which a step written without
// one takes.
var acmeStyle = siteapi.MessageStyle{
	BackgroundColor: "#ffffff", TextColor: "#202124", AccentColor: "#1a73e8", ButtonTextColor: "#ffffff",
	HeadingFont: "Arial, sans-serif", BodyFont: "Arial, sans-serif", ButtonRadius: 4,
}

// The Win-back Automation of the fixtures is a draft of a wait and an email with a style of its own,
// not the Brand kit's.
var (
	winBackPathID  = siteapi.StepID(uuid.MustParse("53e76805-97bc-5c59-b7b1-58384faf2da4"))
	winBackWaitID  = siteapi.StepID(uuid.MustParse("e4f3b41f-422b-5f18-a945-57c11331bcd9"))
	winBackEmailID = siteapi.StepID(uuid.MustParse("e8082001-6b87-5552-8370-aae0ae62559a"))
	winBackStyle   = siteapi.MessageStyle{
		BackgroundColor: "#ffffff", TextColor: "#111827", AccentColor: "#2563eb", ButtonTextColor: "#ffffff",
		HeadingFont: "Arial, Helvetica, sans-serif", BodyFont: "Arial, Helvetica, sans-serif", ButtonRadius: 4,
	}
)

// storedWinBackEmail is the email step of the Win-back Automation as the fixtures store it, sent back
// without its style.
func storedWinBackEmail() siteapi.EmailStepInput {
	return siteapi.EmailStepInput{
		ID:      siteapi.NewOptStepID(winBackEmailID),
		Subject: "We miss you",
		Doc:     siteapi.NewOptNilEmailBlockArray(testhelper.ParagraphDocument[[]siteapi.EmailBlock]("Your courses are waiting.")),
	}
}

// winBackSteps is the Win-back Automation's path with its wait as the fixtures store it, then steps.
func winBackSteps(steps ...any) siteapi.OptAutomationPathInput {
	wait := siteapi.WaitStepInput{ID: siteapi.NewOptStepID(winBackWaitID), Seconds: 604800}
	path := testhelper.SitePath(append([]any{wait}, steps...)...)
	path.ID = siteapi.NewOptStepID(winBackPathID)
	return siteapi.NewOptAutomationPathInput(path)
}

// An email step is its subject, preview text, style and document (ADR 0218): the save renders its
// body from them and gives back what was written with that body.
func TestSiteAutomationsCreateRendersAnEmailStep(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	email := fakeAutomationEmailStep(gofakeit.New(1))
	email.PreviewText = siteapi.NewOptPreviewText("Your first lesson is ready")
	email.Style = siteapi.NewOptMessageStyleInput(siteapi.MessageStyleInput(springStyle))
	email.Doc = testhelper.SiteBlocks(t, `[{"type":"heading","props":{"level":2},"content":[{"type":"text","text":"Hello ","styles":{}},{"type":"variable","props":{"name":"first_name"}}]},`+
		`{"type":"paragraph","content":[{"type":"text","text":"You signed up for ","styles":{}},{"type":"variable","props":{"name":"event.properties.plan"}}]}]`)
	form := fakeNewAutomationForm(gofakeit.New(1))
	form.Steps = testhelper.SitePathEdit(email)

	created, err := john.SiteAutomationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	require.Equal(t, []siteapi.AutomationStepSumType{siteapi.EmailStepAutomationStepSum}, stepTypes(created.Draft.Value.Steps.Steps))
	step := created.Draft.Value.Steps.Steps[0].OneOf.EmailStep
	assert.Equal(t, email.Subject, step.Subject)
	assert.Equal(t, "Your first lesson is ready", step.PreviewText)
	assert.Equal(t, springStyle, step.Style)
	written, answered := decodedDocument(t, email.Doc.Value), decodedDocument(t, step.Doc)
	assert.Equal(t, written, answered)
	assert.Contains(t, step.Body, "Hello {{ first_name }}</h2>")
	assert.Contains(t, step.Body, "{{ event.properties.plan }}")
	assert.Contains(t, step.Body, "Your first lesson is ready", "the preview text is the body's preheader")
	assert.Contains(t, step.Body, "background-color:#fdf6e3")
}

// A step written without a style takes the Brand kit's.
func TestSiteAutomationsCreateGivesAStepTheBrandKitsStyle(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewAutomationForm(gofakeit.New(1))

	created, err := john.SiteAutomationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	step := created.Draft.Value.Steps.Steps[0].OneOf.EmailStep
	assert.Equal(t, acmeStyle, step.Style)
	assert.Contains(t, step.Body, "color:#202124")
}

// A step with no document has nothing written, so it has no body.
func TestSiteAutomationsCreateKeepsAnUnwrittenEmailStep(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewAutomationForm(gofakeit.New(1))
	form.Steps = testhelper.SitePathEdit(siteapi.EmailStepInput{Subject: "Unwritten"})

	created, err := john.SiteAutomationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	step := created.Draft.Value.Steps.Steps[0].OneOf.EmailStep
	assert.Equal(t, "Unwritten", step.Subject)
	assert.Empty(t, step.Doc)
	assert.Empty(t, step.Body)
}

// Saving another document renders the step's body again.
func TestSiteAutomationsUpdateRendersAnEditedDocument(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationWinBackID)}
	email := storedWinBackEmail()
	email.Doc = testhelper.SiteBlocks(t, testhelper.ParagraphBlocks("Second"))
	form := fakeAutomationForm(gofakeit.New(1))
	form.Steps = winBackSteps(email)

	updated, err := john.SiteAutomationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	step := updated.Draft.Value.Steps.Steps[1].OneOf.EmailStep
	assert.Contains(t, step.Body, "Second")
	assert.NotContains(t, step.Body, "Your courses are waiting.")
}

// An invalid document refuses the whole save, naming the Step and the reason under its path within the
// step's place in the request; nothing is stored (ADR 0040).
func TestSiteAutomationsCreateRefusesAnInvalidDocumentNamingTheStep(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	faker := gofakeit.New(1)
	broken := fakeAutomationEmailStep(faker)
	broken.ID = siteapi.NewOptStepID(siteapi.StepID(uuid.MustParse("5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1b02")))
	broken.Doc = testhelper.SiteBlocks(t, `[{"type":"heading","props":{"level":4}}]`)
	form := fakeNewAutomationForm(faker)
	form.Name = "Refused"
	form.Steps = testhelper.SitePathEdit(fakeAutomationEmailStep(faker), broken)

	_, err := john.SiteAutomationsCreate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refused), "step 5b0c6a52-4f0e-4f65-9a70-0d4a1c0e1b02 (email)")
	assert.Contains(t, map[string]string(refused.Fields), "steps.steps[1].doc[0].props.level")
	stored := env.Unscoped.Automation.Query().Where(automation.Name("Refused")).IDsX(t.Context())
	assert.Empty(t, stored)
}

// A step sent back as it was read is the one the Automation holds, though jsonb keeps its keys in
// another order (ADR 0169): the save changes nothing and the revision stays. One sent back without its
// style keeps the one it holds, not the Brand kit's (ADR 0218).
func TestSiteAutomationsUpdateWithTheStoredDocumentIsNoChange(t *testing.T) {
	for name, style := range map[string]siteapi.OptMessageStyleInput{
		"with its style":  siteapi.NewOptMessageStyleInput(siteapi.MessageStyleInput(winBackStyle)),
		"without a style": {},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationWinBackID)}
			email := storedWinBackEmail()
			email.Style = style
			form := &siteapi.SiteUpdateAutomationInput{Steps: winBackSteps(email)}

			saved, err := john.SiteAutomationsUpdate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.Revision(1), saved.Revision)
			assert.Equal(t, winBackStyle, saved.Draft.Value.Steps.Steps[1].OneOf.EmailStep.Style)
		})
	}
}

// A step added without a style takes the Brand kit's, while the one beside it keeps its own.
func TestSiteAutomationsUpdateGivesOnlyAnAddedStepTheBrandKitsStyle(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), AutomationID: eid(fixtures.AutomationWinBackID)}
	faker := gofakeit.New(1)
	form := fakeAutomationForm(faker)
	form.Steps = winBackSteps(storedWinBackEmail(), fakeAutomationEmailStep(faker))

	saved, err := john.SiteAutomationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	steps := saved.Draft.Value.Steps.Steps
	assert.Equal(t, winBackStyle, steps[1].OneOf.EmailStep.Style)
	assert.Equal(t, acmeStyle, steps[2].OneOf.EmailStep.Style)
}

// The style a step stores is the one it was saved with: a later change of the Brand kit changes no
// step already written (ADR 0218).
func TestSiteAutomationStepKeepsItsStyleWhenTheBrandKitChanges(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBrandKitSaveParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeAutomationBrandKitForm()
	form.AccentColor = "#00aa00"

	_, err := john.SiteBrandKitSave(t.Context(), form, params)

	require.NoError(t, err)
	steps := testhelper.LatestSteps(t.Context(), t, env.Unscoped, fixtures.AutomationWinBackID)
	email := storedEmail(t, steps, 1)
	assert.Equal(t, &emailblocks.Style{
		BackgroundColor: "#ffffff", TextColor: "#111827", AccentColor: "#2563eb", ButtonTextColor: "#ffffff",
		HeadingFont: "Arial, Helvetica, sans-serif", BodyFont: "Arial, Helvetica, sans-serif", ButtonRadius: 4,
	}, email.Style)
}
