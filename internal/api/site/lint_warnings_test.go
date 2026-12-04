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

// lintBody breaks every warning rule against Acme's saved Brand kit (accent #1a73e8, text
// #202124, Arial) and is valid HTML, so none of it blocks a save.
const lintBody = `<table><tbody><tr><td>` +
	`<img src="https://cdn.example.com/hero.png">` +
	`<p style="color:#cc0000;font-family:Georgia, serif">Sale</p>` +
	`<p style="color:#eeeeee;background-color:#ffffff">Faint print</p>` +
	`<p style="color:#202124">Brand text</p>` +
	`</td></tr></tbody></table>`

const heroImage = `<img src="https://cdn.example.com/hero.png">`

var templateWarnings = map[siteapi.LintCode][]string{
	siteapi.LintCodeMissingAlt:    {heroImage},
	siteapi.LintCodeLowContrast:   {`<p> "Faint print" 1.2:1, needs 4.5:1`},
	siteapi.LintCodeOffBrandColor: {`<p> "Sale" #cc0000`, `<p> "Faint print" #eeeeee`},
	siteapi.LintCodeOffBrandFont:  {`<p> "Sale" Georgia,serif`},
	siteapi.LintCodeReservedHost:  {heroImage + " https://cdn.example.com/hero.png"},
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

	created, err := c.SiteTemplatesCreate(ctx, &siteapi.CreateTemplateInput{
		Name: "Warned", Subject: siteapi.NewOptString("Hi"), Body: siteapi.NewOptString(lintBody),
	}, siteapi.SiteTemplatesCreateParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err)
	res := created

	got := findings(res.Warnings)
	assert.Equal(t, templateWarnings, got)

	// Warnings never block: the template is stored as written.
	row := env.DB.EmailTemplate.GetX(ctx, int64(res.ID))
	assert.Equal(t, lintBody, row.Body)
}

func TestSiteTemplateSaveWithoutABrandKitSkipsBrandWarnings(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)

	created, err := c.SiteTemplatesCreate(t.Context(), &siteapi.CreateTemplateInput{
		Name: "Warned", Subject: siteapi.NewOptString("Hi"), Body: siteapi.NewOptString(lintBody),
	}, siteapi.SiteTemplatesCreateParams{WorkspaceId: fixtures.VandelayID})
	require.NoError(t, err)
	res := created

	got := findings(res.Warnings)
	assert.Equal(t, templateWarnings[siteapi.LintCodeMissingAlt], got[siteapi.LintCodeMissingAlt])
	assert.Equal(t, templateWarnings[siteapi.LintCodeLowContrast], got[siteapi.LintCodeLowContrast])
	assert.Empty(t, got[siteapi.LintCodeOffBrandColor], "no Brand kit saved: nothing to compare to")
	assert.Empty(t, got[siteapi.LintCodeOffBrandFont])
}

// The lint reads the Brand kit the Workspace saved: a save that drew no brand warning before the
// first save of the Brand kit draws them after it.
func TestSiteTemplateSaveWarnsAgainstTheBrandKitOnceItIsSaved(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VandelayOwnerArtEmail)
	create := func() map[siteapi.LintCode][]string {
		t.Helper()
		created, err := c.SiteTemplatesCreate(t.Context(), &siteapi.CreateTemplateInput{
			Name: "Warned", Subject: siteapi.NewOptString("Hi"), Body: siteapi.NewOptString(lintBody),
		}, siteapi.SiteTemplatesCreateParams{WorkspaceId: fixtures.VandelayID})
		require.NoError(t, err)
		return findings(created.Warnings)
	}
	require.Empty(t, create()[siteapi.LintCodeOffBrandColor], "no Brand kit saved yet")

	saveBrandKit(t, c, fixtures.VandelayID, brandKitInput())

	got := create()[siteapi.LintCodeOffBrandColor]
	require.NotEmpty(t, got)
	assert.Contains(t, got[0], "#cc0000", "red is none of the saved kit's colors")
}

func TestSiteTemplateSaveRefusesOnlyWhatCannotRender(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	_, err := c.SiteTemplatesCreate(ctx, &siteapi.CreateTemplateInput{
		Name: "Broken", Body: siteapi.NewOptString("<div><span>unclosed</div>"),
	}, siteapi.SiteTemplatesCreateParams{WorkspaceId: fixtures.AcmeID})
	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)
	_, lookupErr := env.DB.Scoped(fixtures.AcmeID).EmailTemplate().Query().Where(emailtemplate.Name("Broken")).Only(ctx)
	assert.True(t, ent.IsNotFound(lookupErr))
}

func TestSiteBroadcastSaveReturnsWarnings(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	created, err := c.SiteBroadcastsCreate(ctx, &siteapi.CreateBroadcastInput{
		Name:      "Warned",
		Content:   testhelper.SiteEmail(siteapi.EmailBroadcastContentInput{Subject: siteapi.NewOptString("Hi"), Body: siteapi.NewOptString(lintBody)}),
		SegmentId: siteapi.NewOptEntityId(fixtures.SegmentAllContactsAcmeID),
	}, siteapi.SiteBroadcastsCreateParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err)
	res := created
	got := findings(res.Warnings)
	assert.Equal(t, templateWarnings[siteapi.LintCodeMissingAlt], got[siteapi.LintCodeMissingAlt])
	assert.Equal(t, templateWarnings[siteapi.LintCodeOffBrandFont], got[siteapi.LintCodeOffBrandFont])
	assert.Equal(t, templateWarnings[siteapi.LintCodeReservedHost], got[siteapi.LintCodeReservedHost])

	// A write that changes the subject alone lints what is stored.
	updated, err := c.SiteBroadcastsUpdate(ctx, testhelper.SiteEdit(ctx, t, c, fixtures.AcmeID, int64(res.ID), func(in *siteapi.SiteUpdateBroadcastInput) {
		testhelper.SiteEmailIn(in).Subject = "Hello"
	}), siteapi.SiteBroadcastsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: res.ID})
	require.NoError(t, err)
	upd := updated
	altWarnings := findings(upd.Warnings)[siteapi.LintCodeMissingAlt]
	assert.Equal(t, []string{heroImage}, altWarnings)
}

func TestSiteTemplateSaveOfACleanMessageHasNoWarnings(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	created, err := c.SiteTemplatesCreate(t.Context(), &siteapi.CreateTemplateInput{
		Name: "Clean", Body: siteapi.NewOptString(
			`<p style="color:#202124;font-family:Arial, sans-serif">Hi</p><img src="https://cdn.acme.co/a.png" alt="A">`),
	}, siteapi.SiteTemplatesCreateParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err)
	res := created
	assert.Empty(t, res.Warnings)
}

func TestSiteTemplateReadReturnsWarnings(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	created, err := c.SiteTemplatesCreate(ctx, &siteapi.CreateTemplateInput{
		Name: "Warned", Subject: siteapi.NewOptString("Hi"), Body: siteapi.NewOptString(lintBody),
	}, siteapi.SiteTemplatesCreateParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err)

	// The editor opened later shows what a save would answer.
	got, err := c.SiteTemplatesGet(ctx, siteapi.SiteTemplatesGetParams{WorkspaceId: fixtures.AcmeID, ID: created.ID})
	require.NoError(t, err)
	altWarnings := findings(got.Warnings)[siteapi.LintCodeMissingAlt]
	assert.Equal(t, []string{heroImage}, altWarnings)
}

func TestSiteBroadcastDraftReadReturnsWarningsAndSchedules(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	created, err := c.SiteBroadcastsCreate(ctx, &siteapi.CreateBroadcastInput{
		Name:      "Warned",
		Content:   testhelper.SiteEmail(siteapi.EmailBroadcastContentInput{Subject: siteapi.NewOptString("Hi"), Body: siteapi.NewOptString(lintBody)}),
		SegmentId: siteapi.NewOptEntityId(fixtures.SegmentAllContactsAcmeID),
	}, siteapi.SiteBroadcastsCreateParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err)

	got, err := c.SiteBroadcastsGet(ctx, siteapi.SiteBroadcastsGetParams{WorkspaceId: fixtures.AcmeID, ID: created.ID})
	require.NoError(t, err)
	altWarnings := findings(got.Warnings)[siteapi.LintCodeMissingAlt]
	assert.Equal(t, []string{heroImage}, altWarnings)

	// Warnings never block a Schedule.
	scheduled, err := c.SiteBroadcastsSchedule(ctx, &siteapi.ScheduleBroadcastInput{
		Revision:    siteapi.Revision(env.BroadcastRevision(ctx, t, int64(created.ID))),
		ScheduledAt: siteapi.Timestamp(time.Now().Add(time.Hour)),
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
			siteapi.EmailStepInput{ID: siteapi.NewOptStepId(siteapi.StepId(uuid.MustParse(warned))), Subject: "Hi", Body: siteapi.NewOptString(lintBody)},
			siteapi.WaitStepInput{Seconds: 3600},
			siteapi.EmailStepInput{ID: siteapi.NewOptStepId(siteapi.StepId(uuid.MustParse(clean))), Subject: "Again", Body: siteapi.NewOptString(
				`<p style="color:#202124;font-family:Arial, sans-serif">Hi</p>`)},
			testhelper.SiteSplit(t, `{"type":"split","paths":[`+
				`{"weight":50,"steps":[{"type":"email","id":"`+nested+`","subject":"A","body":"<img src=\"https://cdn.example.com/a.png\">"}]},`+
				`{"weight":50,"steps":[]}]}`),
		),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceId: ws})
	require.NoError(t, err)

	byStep := stepFindings(created.Warnings)
	steps := slices.Sorted(maps.Keys(byStep))
	assert.ElementsMatch(t, []string{warned, nested}, steps)
	assert.Equal(t, []string{heroImage}, byStep[warned][siteapi.LintCodeMissingAlt])
	assert.Equal(t, []string{`<img src="https://cdn.example.com/a.png">`}, byStep[nested][siteapi.LintCodeMissingAlt])

	// A rename lints what the draft holds, and so does a read.
	updated, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
		Revision: siteapi.NewOptRevision(siteapi.Revision(env.AutomationRevision(ctx, t, int64(created.ID)))), Name: siteapi.NewOptName("Renamed"),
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
		Steps:   testhelper.SitePathEdit(siteapi.EmailStepInput{Subject: "Hi", Body: siteapi.NewOptString("<div><span>unclosed</div>")}),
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
