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
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// hiddenText holds a zero-width space inside a word: the warning a document's text draws (ADR
// 0188), which never blocks a save. The checks of markup (an image, a color, a font, a host) are
// the lint's own tests, in internal/kernel/emailrender.
const hiddenText = "Fr\u200bee gift"

// hiddenWarning is the finding of hiddenText's paragraph, as findings lists it.
var hiddenWarning = []string{`<p> "Fr\u200bee gift" U+200B`}

// hiddenEmailDocument is a Broadcast's document of one paragraph holding hiddenText.
func hiddenEmailDocument(t *testing.T) []siteapi.EmailBlock {
	t.Helper()
	return testhelper.Blocks[[]siteapi.EmailBlock](t, testhelper.ParagraphBlocks(hiddenText))
}

// hiddenBlocks is a Template's document of one paragraph holding hiddenText.
func hiddenBlocks(t *testing.T) siteapi.OptNilEmailBlockArray {
	t.Helper()
	return testhelper.SiteBlocks(t, testhelper.ParagraphBlocks(hiddenText))
}

// footerParagraph is a paragraph writing both footer tags, so a document holding it draws none of
// their warnings (ADR 0255).
const footerParagraph = `{"type":"paragraph","content":[{"type":"variable","props":{"name":"unsubscribe_url"}},{"type":"text","text":" ","styles":{}},{"type":"variable","props":{"name":"postal_address"}}]}`

// withFooter appends footerParagraph to a document of blocks.
func withFooter(doc string) string {
	return strings.TrimSuffix(doc, "]") + "," + footerParagraph + "]"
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
		Purpose: siteapi.TemplatePurposeMarketing,
		Name:    "Warned", Subject: siteapi.NewOptString("Hi"), Doc: hiddenBlocks(t),
	}, siteapi.SiteTemplatesCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)

	got := findings(created.Warnings)
	assert.Equal(t, hiddenWarning, got[siteapi.LintCodeHiddenCharacters])

	// Warnings never block: the template is stored, its body rendered from the document.
	row := env.Unscoped.EmailTemplate.GetX(ctx, testhelper.Key(created.ID))
	assert.Contains(t, row.Body, hiddenText)
}

func TestSiteTemplateSaveRefusesOnlyWhatCannotRender(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	_, err := c.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{
		Purpose: siteapi.TemplatePurposeMarketing,
		Name:    "Broken", Doc: testhelper.SiteBlocks(t, testhelper.LinkBlocks("https://example.com/{% if %}")),
	}, siteapi.SiteTemplatesCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	_, lookupErr := env.DB.Scoped(fixtures.AcmeID).EmailTemplate().Query().Where(emailtemplate.Name("Broken")).Only(ctx)
	assert.True(t, ent.IsNotFound(lookupErr))
}

func TestSiteBroadcastSaveReturnsWarnings(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	created, err := c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{
		Name:      "Warned",
		Variants:  testhelper.SiteEmailVariants(siteapi.EmailBroadcastVariantInput{Subject: siteapi.NewOptString("Hi"), Doc: hiddenEmailDocument(t)}),
		SegmentID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.SegmentAllContactsAcmeID)),
	}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	res := created
	got := findings(res.Warnings)
	assert.Equal(t, hiddenWarning, got[siteapi.LintCodeHiddenCharacters])

	// A write that changes the subject alone lints what is stored.
	updated, err := c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, testhelper.Key(res.ID), func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Variants[0].Subject = "Hello"
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: res.ID})
	require.NoError(t, err)
	upd := updated
	hidden := findings(upd.Warnings)[siteapi.LintCodeHiddenCharacters]
	assert.Equal(t, hiddenWarning, hidden)
}

func TestSiteTemplateSaveOfACleanMessageHasNoWarnings(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	created, err := c.SiteTemplatesCreate(t.Context(), &siteapi.SiteCreateTemplateInput{
		Purpose: siteapi.TemplatePurposeMarketing,
		Name:    "Clean", Doc: testhelper.SiteBlocks(t, withFooter(testhelper.ParagraphBlocks("Hi"))),
	}, siteapi.SiteTemplatesCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	res := created
	assert.Empty(t, res.Warnings)
}

func TestSiteTemplateReadReturnsWarnings(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	created, err := c.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{
		Purpose: siteapi.TemplatePurposeMarketing,
		Name:    "Warned", Subject: siteapi.NewOptString("Hi"), Doc: hiddenBlocks(t),
	}, siteapi.SiteTemplatesCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)

	// The editor opened later shows what a save would answer.
	got, err := c.SiteTemplatesGet(ctx, siteapi.SiteTemplatesGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), TemplateID: created.ID})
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
		Variants:  testhelper.SiteEmailVariants(siteapi.EmailBroadcastVariantInput{Subject: siteapi.NewOptString("Hi"), Doc: hiddenEmailDocument(t)}),
		SegmentID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.SegmentAllContactsAcmeID)),
	}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)

	got, err := c.SiteEmailBroadcastsGet(ctx, siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: created.ID})
	require.NoError(t, err)
	hidden := findings(got.Warnings)[siteapi.LintCodeHiddenCharacters]
	assert.Equal(t, hiddenWarning, hidden)

	// Warnings never block a Schedule.
	scheduled, err := c.SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{
		Revision: siteapi.Revision(env.BroadcastRevision(ctx, t, testhelper.Key(created.ID))),
		Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour)),
	}, siteapi.SiteBroadcastsScheduleParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: created.ID})
	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateScheduled, scheduled.SendState)
}

func TestSiteAutomationSaveReturnsTheWarningsOfEachEmailStep(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	ws := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	const warned, clean, nested = "6f1c1f6e-8d0a-4c2e-9a54-1d3b2f6a7c01", "6f1c1f6e-8d0a-4c2e-9a54-1d3b2f6a7c02", "6f1c1f6e-8d0a-4c2e-9a54-1d3b2f6a7c03"

	created, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		PublicName: siteapi.NewOptName("Welcome messages"),
		Name:       "Warned",
		Trigger:    testhelper.SiteTrigger(systemevent.ContactCreated),
		Steps: testhelper.SitePathEdit(
			siteapi.EmailStepInput{ID: siteapi.NewOptStepID(siteapi.StepID(uuid.MustParse(warned))), Subject: "Hi", Doc: testhelper.SiteBlocks(t, withFooter(testhelper.ParagraphBlocks(hiddenText)))},
			siteapi.WaitStepInput{Seconds: 3600},
			siteapi.EmailStepInput{ID: siteapi.NewOptStepID(siteapi.StepID(uuid.MustParse(clean))), Subject: "Again", Doc: testhelper.SiteBlocks(t, withFooter(testhelper.ParagraphBlocks("Hi")))},
			siteapi.SplitStepInput{Paths: []siteapi.SplitPathInput{
				{Weight: 50, Steps: []siteapi.SplitPathStepInput{{OneOf: siteapi.NewEmailStepInputSplitPathStepInputSum(siteapi.EmailStepInput{
					ID: siteapi.NewOptStepID(siteapi.StepID(uuid.MustParse(nested))), Subject: "A",
					Doc: testhelper.SiteBlocks(t, withFooter(`[{"type":"paragraph","content":[{"type":"text","text":"Gi\u2060ft","styles":{}}]}]`)),
				})}}},
				{Weight: 50, Steps: []siteapi.SplitPathStepInput{}},
			}},
		),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: ws})
	require.NoError(t, err)

	byStep := stepFindings(created.Warnings)
	steps := slices.Sorted(maps.Keys(byStep))
	assert.ElementsMatch(t, []string{warned, nested}, steps)
	assert.Equal(t, hiddenWarning, byStep[warned][siteapi.LintCodeHiddenCharacters])
	assert.Equal(t, []string{`<p> "Gi\u2060ft" U+2060`}, byStep[nested][siteapi.LintCodeHiddenCharacters])

	// A rename lints what the draft holds, and so does a read.
	updated, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Name: siteapi.NewOptName("Renamed"),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceID: ws, AutomationID: created.ID})
	require.NoError(t, err)
	afterRename := stepFindings(updated.Warnings)
	assert.Equal(t, byStep, afterRename)
	got, err := c.SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{WorkspaceID: ws, AutomationID: created.ID})
	require.NoError(t, err)
	readWarnings := stepFindings(got.Warnings)
	assert.Equal(t, byStep, readWarnings)

	// Warnings never block a Publish; the live version is linted once there is no draft.
	published, err := c.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.AutomationRevision(ctx, t, testhelper.Key(created.ID)))},
		siteapi.SiteAutomationsPublishParams{WorkspaceID: ws, AutomationID: created.ID})
	require.NoError(t, err)
	assert.Equal(t, siteapi.AutomationActivityStateActive, published.ActivityState)
	got, err = c.SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{WorkspaceID: ws, AutomationID: created.ID})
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
		Steps:   testhelper.SitePathEdit(siteapi.EmailStepInput{Subject: "Hi", Doc: testhelper.SiteBlocks(t, testhelper.LinkBlocks("https://example.com/{% if %}"))}),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// stepFindings are the findings of each email step, by its id, as findings lists them.
func stepFindings(list []siteapi.AutomationStepWarnings) map[string]map[siteapi.LintCode][]string {
	got := map[string]map[siteapi.LintCode][]string{}
	for _, s := range list {
		got[uuid.UUID(s.StepID).String()] = findings(s.Warnings)
	}
	return got
}

// A transactional Template has no footer, so the lint never warns of a missing footer tag in it
// (ADR 0255); the marketing one with the same content is warned.
func TestSiteTransactionalTemplateHasNoFooterWarnings(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTemplatesCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}

	receipt, err := c.SiteTemplatesCreate(t.Context(), &siteapi.SiteCreateTemplateInput{
		Purpose: siteapi.TemplatePurposeTransactional, Name: "Receipt", Doc: testhelper.SiteBlocks(t, testhelper.ParagraphBlocks("Thanks")),
	}, params)
	require.NoError(t, err)
	campaign, err := c.SiteTemplatesCreate(t.Context(), &siteapi.SiteCreateTemplateInput{
		Purpose: siteapi.TemplatePurposeMarketing, Name: "Campaign", Doc: testhelper.SiteBlocks(t, testhelper.ParagraphBlocks("Thanks")),
	}, params)
	require.NoError(t, err)

	assert.Empty(t, receipt.Warnings)
	assert.NotEmpty(t, findings(campaign.Warnings)[siteapi.LintCodeMissingUnsubscribeURL])
	read, err := c.SiteTemplatesGet(t.Context(), siteapi.SiteTemplatesGetParams{WorkspaceID: params.WorkspaceID, TemplateID: receipt.ID})
	require.NoError(t, err)
	assert.Empty(t, read.Warnings)
}
