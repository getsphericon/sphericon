package site_test

import (
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationversion"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// hiddenText holds a zero-width space inside a word: the warning a document's text draws (ADR
// 0188), which never blocks a save. The checks of markup (an image, a color, a font, a host) are
// the lint's own tests, in internal/kernel/emailrender.
const hiddenText = "Fr\u200bee gift"

// hiddenWarning is the finding of hiddenText's paragraph, as findings lists it.
var hiddenWarning = []string{`<p> "Fr\u200bee gift" U+200B`}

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

// stepFindings are the findings of each email step, by its id, as findings lists them.
func stepFindings(list []siteapi.AutomationStepWarnings) map[string]map[siteapi.LintCode][]string {
	got := map[string]map[siteapi.LintCode][]string{}
	for _, s := range list {
		got[uuid.UUID(s.StepID).String()] = findings(s.Warnings)
	}
	return got
}

// The document a save sends is linted, and stored with its warnings: they never block.
func TestSiteTemplatesCreateReturnsTheWarningsAndStoresTheContent(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTemplatesCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewTemplateForm(gofakeit.New(1))
	form.Doc = testhelper.SiteBlocks(t, withFooter(testhelper.ParagraphBlocks(hiddenText)))

	created, err := john.SiteTemplatesCreate(t.Context(), form, params)

	require.NoError(t, err)
	warnings := findings(created.Warnings)
	assert.Equal(t, map[siteapi.LintCode][]string{siteapi.LintCodeHiddenCharacters: hiddenWarning}, warnings)
	stored := env.Unscoped.EmailTemplate.GetX(t.Context(), testhelper.Key(created.ID))
	assert.Contains(t, stored.Body, hiddenText)
	assert.Equal(t, int64(fixtures.AcmeID), stored.WorkspaceID)
}

// A marketing Template is warned of the footer tags its document lacks, and one with both is not. A
// transactional Template has no footer, so the lint never warns of a missing tag in it (ADR 0255).
func TestSiteTemplatesCreateWarnsOfTheMissingFooterTags(t *testing.T) {
	bare := testhelper.ParagraphBlocks("Thanks")
	missing := []siteapi.LintCode{siteapi.LintCodeMissingUnsubscribeURL, siteapi.LintCodeMissingPostalAddress}
	for name, tc := range map[string]struct {
		purpose  siteapi.TemplatePurpose
		document string
		want     []siteapi.LintCode
	}{
		"a marketing Template without them": {siteapi.TemplatePurposeMarketing, bare, missing},
		"a marketing Template with both":    {siteapi.TemplatePurposeMarketing, withFooter(bare), []siteapi.LintCode{}},
		"a transactional Template":          {siteapi.TemplatePurposeTransactional, bare, []siteapi.LintCode{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteTemplatesCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewTemplateForm(gofakeit.New(1))
			form.Purpose = tc.purpose
			form.Doc = testhelper.SiteBlocks(t, tc.document)

			created, err := john.SiteTemplatesCreate(t.Context(), form, params)

			require.NoError(t, err)
			codes := lintCodes(created.Warnings)
			assert.ElementsMatch(t, tc.want, codes)
			stored := env.Unscoped.EmailTemplate.GetX(t.Context(), testhelper.Key(created.ID))
			assert.Equal(t, int64(fixtures.AcmeID), stored.WorkspaceID)
			assert.Equal(t, string(tc.purpose), string(stored.Purpose))
			assert.Equal(t, created.Body, stored.Body)
		})
	}
}

// The editor opened later shows what a save would answer.
func TestSiteTemplatesGetReturnsTheWarnings(t *testing.T) {
	env := testhelper.Setup(t)
	quinn := env.SiteActor(t, fixtures.QuillOwnerQuinnEmail)
	params := siteapi.SiteTemplatesGetParams{WorkspaceID: eid(fixtures.QuillID), TemplateID: eid(fixtures.TemplateQuillWarnedID)}

	template, err := quinn.SiteTemplatesGet(t.Context(), params)

	require.NoError(t, err)
	warnings := findings(template.Warnings)
	assert.Equal(t, map[siteapi.LintCode][]string{siteapi.LintCodeHiddenCharacters: hiddenWarning}, warnings)
}

func TestSiteTemplatesGetOfATransactionalTemplateHasNoFooterWarnings(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTemplatesGetParams{WorkspaceID: eid(fixtures.AcmeID), TemplateID: eid(fixtures.TemplateReceiptID)}

	receipt, err := john.SiteTemplatesGet(t.Context(), params)

	require.NoError(t, err)
	assert.Empty(t, receipt.Warnings)
}

func TestSiteBroadcastSaveReturnsWarnings(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewBroadcastForm(gofakeit.New(1))
	form.Variants[0].Doc = testhelper.ParagraphDocument[[]siteapi.EmailBlock](hiddenText)

	created, err := john.SiteEmailBroadcastsCreate(t.Context(), form, params)

	require.NoError(t, err)
	hidden := findings(created.Warnings)[siteapi.LintCodeHiddenCharacters]
	assert.Equal(t, hiddenWarning, hidden)
	stored := env.VariantOf(t.Context(), testhelper.Key(created.ID))
	assert.Equal(t, int64(fixtures.AcmeID), stored.WorkspaceID)
	assert.Contains(t, lo.FromPtr(stored.Body), hiddenText)
}

func TestSiteBroadcastDraftReadReturnsWarnings(t *testing.T) {
	env := testhelper.Setup(t)
	quinn := env.SiteActor(t, fixtures.QuillOwnerQuinnEmail)
	params := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: eid(fixtures.QuillID), BroadcastID: eid(fixtures.BroadcastQuillWarnedID)}

	broadcast, err := quinn.SiteEmailBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	hidden := findings(broadcast.Warnings)[siteapi.LintCodeHiddenCharacters]
	assert.Equal(t, hiddenWarning, hidden)
}

// A write over a stored Broadcast answers the warnings of what it leaves there.
func TestSiteBroadcastUpdateReturnsWarnings(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}
	form := storedDraftForm(gofakeit.New(1))
	form.Variants[0].Doc = siteapi.NewOptNilEmailBlockArray(testhelper.ParagraphDocument[[]siteapi.EmailBlock](hiddenText))

	updated, err := john.SiteEmailBroadcastsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	hidden := findings(updated.Warnings)[siteapi.LintCodeHiddenCharacters]
	assert.Equal(t, hiddenWarning, hidden)
	stored := env.VariantOf(t.Context(), fixtures.BroadcastDraftID)
	assert.Contains(t, lo.FromPtr(stored.Body), hiddenText)
}

// Warnings never block a Schedule.
func TestSiteBroadcastWithWarningsSchedules(t *testing.T) {
	env := testhelper.Setup(t)
	quinn := env.SiteActor(t, fixtures.QuillOwnerQuinnEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.QuillID), BroadcastID: eid(fixtures.BroadcastQuillWarnedID)}
	at := time.Now().Add(time.Hour).UTC().Truncate(time.Minute)
	form := &siteapi.SiteScheduleBroadcastInput{Revision: 1, Schedule: testhelper.SiteMoment(at)}

	scheduled, err := quinn.SiteBroadcastsSchedule(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSendStateScheduled, scheduled.SendState)
	stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastQuillWarnedID)
	assert.Equal(t, sendstate.Scheduled, stored.SendState)
	scheduledAt := lo.FromPtr(stored.ScheduledAt).UTC()
	assert.Equal(t, at, scheduledAt)
}

// The email steps of Quill's Automations with a hidden character, one of them in a Split's path; the
// step between them is clean and is not listed.
const quillWarnedStep, quillNestedStep = "6f1c1f6e-8d0a-4c2e-9a54-1d3b2f6a7c01", "6f1c1f6e-8d0a-4c2e-9a54-1d3b2f6a7c03"

var quillStepWarnings = map[string]map[siteapi.LintCode][]string{
	quillWarnedStep: {siteapi.LintCodeHiddenCharacters: hiddenWarning},
	quillNestedStep: {siteapi.LintCodeHiddenCharacters: {`<p> "Gi\u2060ft" U+2060`}},
}

func TestSiteAutomationsCreateReturnsTheWarningsOfEachEmailStep(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewAutomationForm(gofakeit.New(1))
	form.Steps = testhelper.SitePathEdit(
		siteapi.EmailStepInput{
			ID: siteapi.NewOptStepID(siteapi.StepID(uuid.MustParse(quillWarnedStep))), Subject: "Hi",
			Doc: testhelper.SiteBlocks(t, withFooter(testhelper.ParagraphBlocks(hiddenText))),
		},
		siteapi.EmailStepInput{Subject: "Again", Doc: testhelper.SiteBlocks(t, withFooter(testhelper.ParagraphBlocks("Hi")))},
		siteapi.SplitStepInput{Paths: []siteapi.SplitPathInput{
			{Weight: 50, Steps: []siteapi.SplitPathStepInput{{OneOf: siteapi.NewEmailStepInputSplitPathStepInputSum(siteapi.EmailStepInput{
				ID: siteapi.NewOptStepID(siteapi.StepID(uuid.MustParse(quillNestedStep))), Subject: "A",
				Doc: testhelper.SiteBlocks(t, withFooter(`[{"type":"paragraph","content":[{"type":"text","text":"Gi\u2060ft","styles":{}}]}]`)),
			})}}},
			{Weight: 50, Steps: []siteapi.SplitPathStepInput{}},
		}},
	)

	created, err := john.SiteAutomationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	warnings := stepFindings(created.Warnings)
	assert.Equal(t, quillStepWarnings, warnings)
	id := testhelper.Key(created.ID)
	version := env.Unscoped.AutomationVersion.Query().Where(automationversion.AutomationID(id)).OnlyX(t.Context())
	assert.Equal(t, int64(fixtures.AcmeID), version.WorkspaceID)
	first, second := storedEmail(t, version.Steps, 0), storedEmail(t, version.Steps, 1)
	assert.Equal(t, []string{"Hi", "Again"}, []string{first.Subject, second.Subject})
}

// A rename lints what the draft holds.
func TestSiteAutomationsUpdateOfTheNameReturnsTheWarningsOfTheDraft(t *testing.T) {
	env := testhelper.Setup(t)
	quinn := env.SiteActor(t, fixtures.QuillOwnerQuinnEmail)
	params := siteapi.SiteAutomationsUpdateParams{WorkspaceID: eid(fixtures.QuillID), AutomationID: eid(fixtures.AutomationQuillWarnedDraftID)}
	form := &siteapi.SiteUpdateAutomationInput{Name: siteapi.NewOptName("Renamed")}

	renamed, err := quinn.SiteAutomationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	warnings := stepFindings(renamed.Warnings)
	assert.Equal(t, quillStepWarnings, warnings)
	stored := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationQuillWarnedDraftID)
	assert.Equal(t, "Renamed", stored.Name)
}

// A read lints the draft, and the live version when there is no draft.
func TestSiteAutomationsGetReturnsTheWarningsOfEachEmailStep(t *testing.T) {
	for name, automationID := range map[string]int64{
		"of a draft":          fixtures.AutomationQuillWarnedDraftID,
		"of the live version": fixtures.AutomationQuillWarnedLiveID,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			quinn := env.SiteActor(t, fixtures.QuillOwnerQuinnEmail)
			params := siteapi.SiteAutomationsGetParams{WorkspaceID: eid(fixtures.QuillID), AutomationID: eid(automationID)}

			automation, err := quinn.SiteAutomationsGet(t.Context(), params)

			require.NoError(t, err)
			warnings := stepFindings(automation.Warnings)
			assert.Equal(t, quillStepWarnings, warnings)
		})
	}
}

// Warnings never block a Publish.
func TestSiteAutomationWithWarningsPublishes(t *testing.T) {
	env := testhelper.Setup(t)
	quinn := env.SiteActor(t, fixtures.QuillOwnerQuinnEmail)
	params := siteapi.SiteAutomationsPublishParams{WorkspaceID: eid(fixtures.QuillID), AutomationID: eid(fixtures.AutomationQuillWarnedDraftID)}
	form := &siteapi.RevisionInput{Revision: 1}

	published, err := quinn.SiteAutomationsPublish(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.AutomationActivityStateActive, published.ActivityState)
	stored := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationQuillWarnedDraftID)
	assert.Equal(t, definitionstate.ActivityStateActive, stored.ActivityState)
}
