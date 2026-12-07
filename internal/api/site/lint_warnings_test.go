package site_test

import (
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/emailtemplate"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// hiddenText holds a zero-width space inside a word: the warning a document's text draws (ADR
// 0188), which never blocks a save. The checks of markup (an image, a color, a font, a host) are
// the lint's own tests, in internal/kernel/emailrender.
const hiddenText = "Fr\u200bee gift"

// hiddenWarning is the finding of hiddenText's paragraph, as findings lists it.
var hiddenWarning = []string{`<p> "Fr\u200bee gift" U+200B`}

// hiddenDoc is a document of one paragraph holding hiddenText.
func hiddenDoc() siteapi.EditorDocument { return testhelper.ParagraphDoc(hiddenText) }

// hiddenBlocks is a Template's document of one paragraph holding hiddenText.
func hiddenBlocks(t *testing.T) siteapi.OptNilEmailDocument {
	t.Helper()
	return testhelper.SiteBlocks(t, testhelper.ParagraphBlocks(hiddenText))
}

func findings(list []siteapi.LintFinding) map[siteapi.LintCode][]string {
	got := map[siteapi.LintCode][]string{}
	for _, f := range list {
		got[f.Code] = append(got[f.Code], strings.TrimSpace(f.Element.Value+" "+f.Detail.Value))
	}
	return got
}

func TestSiteTemplateSaveReturnsWarningsAndStoresTheContent(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	created, err := c.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{
		Name: "Warned", Subject: siteapi.NewOptString("Hi"), Doc: hiddenBlocks(t),
	}, siteapi.SiteTemplatesCreateParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err)

	got := findings(created.Warnings)
	assert.Equal(t, hiddenWarning, got[siteapi.LintCodeHiddenCharacters])

	// Warnings never block: the template is stored, its body rendered from the document.
	row := env.DB.EmailTemplate.GetX(ctx, int64(created.ID))
	assert.Contains(t, row.Body, hiddenText)
}

func TestSiteTemplateSaveRefusesOnlyWhatCannotRender(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	_, err := c.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{
		Name: "Broken", Doc: testhelper.SiteBlocks(t, testhelper.ParagraphBlocks("{% if %}")),
	}, siteapi.SiteTemplatesCreateParams{WorkspaceId: fixtures.AcmeID})
	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)
	_, lookupErr := env.DB.Scoped(fixtures.AcmeID).EmailTemplate().Query().Where(emailtemplate.Name("Broken")).Only(ctx)
	assert.True(t, ent.IsNotFound(lookupErr))
}

func TestSiteBroadcastSaveReturnsWarnings(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	created, err := c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{
		Name:      "Warned",
		Content:   testhelper.SiteEmailContent(siteapi.EmailBroadcastContentInput{Subject: siteapi.NewOptString("Hi"), Doc: siteapi.NewOptEditorDocument(hiddenDoc())}),
		SegmentId: siteapi.NewOptEntityId(fixtures.SegmentAllContactsAcmeID),
	}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err)
	res := created
	got := findings(res.Warnings)
	assert.Equal(t, hiddenWarning, got[siteapi.LintCodeHiddenCharacters])

	// A write that changes the subject alone lints what is stored.
	updated, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, int64(res.ID), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Content.Subject = "Hello"
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: res.ID})
	require.NoError(t, err)
	upd := updated
	hidden := findings(upd.Warnings)[siteapi.LintCodeHiddenCharacters]
	assert.Equal(t, hiddenWarning, hidden)
}

func TestSiteTemplateSaveOfACleanMessageHasNoWarnings(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	created, err := c.SiteTemplatesCreate(t.Context(), &siteapi.SiteCreateTemplateInput{
		Name: "Clean", Doc: testhelper.SiteBlocks(t, testhelper.ParagraphBlocks("Hi")),
	}, siteapi.SiteTemplatesCreateParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err)
	res := created
	assert.Empty(t, res.Warnings)
}

func TestSiteTemplateReadReturnsWarnings(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	created, err := c.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{
		Name: "Warned", Subject: siteapi.NewOptString("Hi"), Doc: hiddenBlocks(t),
	}, siteapi.SiteTemplatesCreateParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err)

	// The editor opened later shows what a save would answer.
	got, err := c.SiteTemplatesGet(ctx, siteapi.SiteTemplatesGetParams{WorkspaceId: fixtures.AcmeID, ID: created.ID})
	require.NoError(t, err)
	hidden := findings(got.Warnings)[siteapi.LintCodeHiddenCharacters]
	assert.Equal(t, hiddenWarning, hidden)
}

func TestSiteBroadcastDraftReadReturnsWarningsAndSchedules(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	created, err := c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{
		Name:      "Warned",
		Content:   testhelper.SiteEmailContent(siteapi.EmailBroadcastContentInput{Subject: siteapi.NewOptString("Hi"), Doc: siteapi.NewOptEditorDocument(hiddenDoc())}),
		SegmentId: siteapi.NewOptEntityId(fixtures.SegmentAllContactsAcmeID),
	}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err)

	got, err := c.SiteEmailBroadcastsGet(ctx, siteapi.SiteEmailBroadcastsGetParams{WorkspaceId: fixtures.AcmeID, ID: created.ID})
	require.NoError(t, err)
	hidden := findings(got.Warnings)[siteapi.LintCodeHiddenCharacters]
	assert.Equal(t, hiddenWarning, hidden)

	// Warnings never block a Schedule.
	scheduled, err := c.SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{
		Revision:    siteapi.Revision(env.BroadcastRevision(ctx, t, int64(created.ID))),
		ScheduledAt: testhelper.SiteLocal(time.Now().Add(time.Hour)),
	}, siteapi.SiteBroadcastsScheduleParams{WorkspaceId: fixtures.AcmeID, ID: created.ID})
	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastStatusScheduled, scheduled.Status)
}

func TestSiteAutomationSaveReturnsTheWarningsOfEachEmailStep(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	ws := siteapi.EntityId(fixtures.AcmeID)
	const warned, clean, nested = "6f1c1f6e-8d0a-4c2e-9a54-1d3b2f6a7c01", "6f1c1f6e-8d0a-4c2e-9a54-1d3b2f6a7c02", "6f1c1f6e-8d0a-4c2e-9a54-1d3b2f6a7c03"

	created, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name:    "Warned",
		Trigger: testhelper.SiteTrigger(systemevent.ContactCreated),
		Steps: testhelper.SitePathEdit(
			siteapi.EmailStepInput{ID: siteapi.NewOptStepId(siteapi.StepId(uuid.MustParse(warned))), Subject: "Hi", Doc: siteapi.NewOptNilEditorDocument(hiddenDoc())},
			siteapi.WaitStepInput{Seconds: 3600},
			siteapi.EmailStepInput{ID: siteapi.NewOptStepId(siteapi.StepId(uuid.MustParse(clean))), Subject: "Again", Doc: siteapi.NewOptNilEditorDocument(testhelper.ParagraphDoc("Hi"))},
			testhelper.SiteSplit(t, `{"type":"split","paths":[`+
				`{"weight":50,"steps":[{"type":"email","id":"`+nested+`","subject":"A","doc":`+
				`{"type":"doc","content":[{"type":"container","content":[{"type":"paragraph","content":[{"type":"text","text":"Gi\u2060ft"}]}]}]}}]},`+
				`{"weight":50,"steps":[]}]}`),
		),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceId: ws})
	require.NoError(t, err)

	byStep := stepFindings(created.Warnings)
	steps := slices.Sorted(maps.Keys(byStep))
	assert.ElementsMatch(t, []string{warned, nested}, steps)
	assert.Equal(t, hiddenWarning, byStep[warned][siteapi.LintCodeHiddenCharacters])
	assert.Equal(t, []string{`<p> "Gi\u2060ft" U+2060`}, byStep[nested][siteapi.LintCodeHiddenCharacters])

	// A rename lints what the draft holds, and so does a read.
	updated, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Name: siteapi.NewOptName("Renamed"),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceId: ws, ID: created.ID})
	require.NoError(t, err)
	afterRename := stepFindings(updated.Warnings)
	assert.Equal(t, byStep, afterRename)
	got, err := c.SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{WorkspaceId: ws, ID: created.ID})
	require.NoError(t, err)
	readWarnings := stepFindings(got.Warnings)
	assert.Equal(t, byStep, readWarnings)

	// Warnings never block a Publish; the live version is linted once there is no draft.
	published, err := c.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.AutomationRevision(ctx, t, int64(created.ID)))},
		siteapi.SiteAutomationsPublishParams{WorkspaceId: ws, ID: created.ID})
	require.NoError(t, err)
	assert.Equal(t, siteapi.AutomationStatusActive, published.Status)
	got, err = c.SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{WorkspaceId: ws, ID: created.ID})
	require.NoError(t, err)
	liveWarnings := stepFindings(got.Warnings)
	assert.Equal(t, byStep, liveWarnings)
}

func TestSiteAutomationSaveRefusesAnEmailStepThatCannotRender(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteAutomationsCreate(t.Context(), &siteapi.CreateAutomationInput{
		Name:    "Broken",
		Trigger: testhelper.SiteTrigger(systemevent.ContactCreated),
		Steps:   testhelper.SitePathEdit(siteapi.EmailStepInput{Subject: "Hi", Doc: siteapi.NewOptNilEditorDocument(testhelper.ParagraphDoc("{% if %}"))}),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceId: fixtures.AcmeID})
	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)
}

// stepFindings are the findings of each email step, by its id, as findings lists them.
func stepFindings(list []siteapi.AutomationStepWarnings) map[string]map[siteapi.LintCode][]string {
	got := map[string]map[siteapi.LintCode][]string{}
	for _, s := range list {
		got[uuid.UUID(s.StepId).String()] = findings(s.Warnings)
	}
	return got
}
