package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/emailtemplate"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestSiteAutomationsErrorBranches(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	acme, foreign := testhelper.EID[siteapi.EntityId](fixtures.AcmeID), testhelper.EID[siteapi.EntityId](fixtures.GlobexID)
	known := idStr(fixtures.AutomationWelcomeSeriesID)
	missing := idStr(99999)

	t.Run("create", func(t *testing.T) {
		in := &siteapi.CreateAutomationInput{Name: "x", Trigger: testhelper.SiteTrigger(systemevent.ContactCreated)}
		_, err := c.SiteAutomationsCreate(ctx, in, siteapi.SiteAutomationsCreateParams{WorkspaceId: foreign})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)

		bad := &siteapi.CreateAutomationInput{Name: "x", Trigger: testhelper.SiteTrigger(systemevent.ContactCreated), Steps: testhelper.SitePathEdit(siteapi.ApplyTagStepInput{Tag: "  "})}
		_, err = c.SiteAutomationsCreate(ctx, bad, siteapi.SiteAutomationsCreateParams{WorkspaceId: acme})
		testhelper.SiteRefusal(t, err, http.StatusBadRequest, "a tag step without a tag is invalid")
		stored, err := env.Unscoped.Automation.Query().Where(automation.WorkspaceID(fixtures.AcmeID), automation.Name("x")).IDs(ctx)
		require.NoError(t, err)
		assert.Empty(t, stored, "a refused create stores nothing")

		// Steps are optional: no steps creates an empty draft.
		_, err = c.SiteAutomationsCreate(ctx, in, siteapi.SiteAutomationsCreateParams{WorkspaceId: acme})
		require.NoError(t, err)
	})

	t.Run("get", func(t *testing.T) {
		_, err := c.SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{WorkspaceId: foreign, AutomationId: known})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		_, err = c.SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{WorkspaceId: acme, AutomationId: missing})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		r4, err := c.SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{WorkspaceId: acme, AutomationId: known})
		require.NoError(t, err)
		got := r4
		assert.Equal(t, fixtures.AutomationWelcomeSeriesName, got.Name)
	})

	t.Run("update", func(t *testing.T) {
		rename := &siteapi.SiteUpdateAutomationInput{Name: siteapi.NewOptName("Renamed")}
		_, err := c.SiteAutomationsUpdate(ctx, rename, siteapi.SiteAutomationsUpdateParams{WorkspaceId: foreign, AutomationId: known})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		_, err = c.SiteAutomationsUpdate(ctx, rename, siteapi.SiteAutomationsUpdateParams{WorkspaceId: acme, AutomationId: missing})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		_, err = c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{Steps: testhelper.SitePathEdit(siteapi.RemoveTagStepInput{Tag: "  "})}, siteapi.SiteAutomationsUpdateParams{WorkspaceId: acme, AutomationId: known})
		testhelper.SiteRefusal(t, err, http.StatusBadRequest)

		// Valid step edit round-trips.
		r5, err := c.SiteAutomationsUpdate(ctx, &siteapi.SiteUpdateAutomationInput{
			Name:  siteapi.NewOptName("Renamed"),
			Steps: testhelper.SitePathEdit(siteapi.WaitStepInput{Seconds: 60}),
		}, siteapi.SiteAutomationsUpdateParams{WorkspaceId: acme, AutomationId: known})
		require.NoError(t, err)
		upd := r5
		assert.Equal(t, "Renamed", upd.Name)
		types := stepTypes(upd.Draft.Value.Steps.Steps)
		require.Equal(t, []siteapi.AutomationStepSumType{siteapi.WaitStepAutomationStepSum}, types)
		stored, err := env.Unscoped.Automation.Get(ctx, fixtures.AutomationWelcomeSeriesID)
		require.NoError(t, err)
		assert.Equal(t, "Renamed", stored.Name)
	})

	t.Run("activate and deactivate", func(t *testing.T) {
		_, err := c.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.AutomationRevision(ctx, t, testhelper.Key(known)))}, siteapi.SiteAutomationsPublishParams{WorkspaceId: foreign, AutomationId: known})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		_, err = c.SiteAutomationsPublish(ctx, &siteapi.RevisionInput{Revision: siteapi.Revision(env.AutomationRevision(ctx, t, testhelper.Key(missing)))}, siteapi.SiteAutomationsPublishParams{WorkspaceId: acme, AutomationId: missing})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)

		_, err = c.SiteAutomationsDeactivate(ctx, siteapi.SiteAutomationsDeactivateParams{WorkspaceId: foreign, AutomationId: known})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		_, err = c.SiteAutomationsDeactivate(ctx, siteapi.SiteAutomationsDeactivateParams{WorkspaceId: acme, AutomationId: missing})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
	})

	t.Run("archive", func(t *testing.T) {
		_, err := c.SiteAutomationsArchive(ctx, siteapi.SiteAutomationsArchiveParams{WorkspaceId: foreign, AutomationId: known})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		_, err = c.SiteAutomationsArchive(ctx, siteapi.SiteAutomationsArchiveParams{WorkspaceId: acme, AutomationId: missing})
		testhelper.SiteRefusal(t, err, http.StatusNotFound)
	})
}

func TestSiteSegmentsErrorBranches(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	acme, foreign := testhelper.EID[siteapi.EntityId](fixtures.AcmeID), testhelper.EID[siteapi.EntityId](fixtures.GlobexID)
	known := idStr(fixtures.SegmentProPlanID)
	missing := idStr(99999)

	_, err := c.SiteSegmentsCreate(ctx, &siteapi.CreateSegmentInput{Name: "x", Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[]}`)}, siteapi.SiteSegmentsCreateParams{WorkspaceId: foreign})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = c.SiteSegmentsCreate(ctx, &siteapi.CreateSegmentInput{Name: "x", Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"nope","test":{"kind":"text","operator":"eq","value":"x"}}]}`)}, siteapi.SiteSegmentsCreateParams{WorkspaceId: acme})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	_, err = c.SiteSegmentsGet(ctx, siteapi.SiteSegmentsGetParams{WorkspaceId: foreign, SegmentId: known})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = c.SiteSegmentsGet(ctx, siteapi.SiteSegmentsGetParams{WorkspaceId: acme, SegmentId: idStr(fixtures.SegmentGlobexID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound, "another workspace's segment is invisible")
	g4, err := c.SiteSegmentsGet(ctx, siteapi.SiteSegmentsGetParams{WorkspaceId: acme, SegmentId: known})
	require.NoError(t, err)
	got := g4
	assert.Equal(t, fixtures.SegmentProPlanName, got.Name)

	rename := &siteapi.SiteUpdateSegmentInput{Name: siteapi.NewOptName("Renamed")}
	_, err = c.SiteSegmentsUpdate(ctx, rename, siteapi.SiteSegmentsUpdateParams{WorkspaceId: foreign, SegmentId: known})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = c.SiteSegmentsUpdate(ctx, rename, siteapi.SiteSegmentsUpdateParams{WorkspaceId: acme, SegmentId: missing})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = c.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"nope","test":{"kind":"text","operator":"eq","value":"x"}}]}`))}, siteapi.SiteSegmentsUpdateParams{WorkspaceId: acme, SegmentId: known})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	_, err = c.SiteSegmentsUpdate(ctx, rename, siteapi.SiteSegmentsUpdateParams{WorkspaceId: acme, SegmentId: known})
	require.NoError(t, err)

	stored, err := env.Unscoped.Segment.Get(ctx, fixtures.SegmentProPlanID)
	require.NoError(t, err)
	assert.Equal(t, "Renamed", stored.Name)

	_, err = c.SiteSegmentsArchive(ctx, siteapi.SiteSegmentsArchiveParams{WorkspaceId: foreign, SegmentId: known})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = c.SiteSegmentsArchive(ctx, siteapi.SiteSegmentsArchiveParams{WorkspaceId: acme, SegmentId: missing})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = c.SiteSegmentsArchive(ctx, siteapi.SiteSegmentsArchiveParams{WorkspaceId: acme, SegmentId: idStr(fixtures.SegmentBlackFridayID)})
	require.NoError(t, err)

	archived, err := env.Unscoped.Segment.Get(ctx, fixtures.SegmentBlackFridayID)
	require.NoError(t, err)
	assert.NotNil(t, archived.ArchivedAt)
}

func TestSiteTemplatesErrorBranches(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	acme, foreign := testhelper.EID[siteapi.EntityId](fixtures.AcmeID), testhelper.EID[siteapi.EntityId](fixtures.GlobexID)
	known := idStr(fixtures.TemplateWelcomeID)
	missing := idStr(99999)

	_, err := c.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{Purpose: siteapi.TemplatePurposeMarketing, Name: "x"}, siteapi.SiteTemplatesCreateParams{WorkspaceId: foreign})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	r2, err := c.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{
		Purpose: siteapi.TemplatePurposeMarketing,
		Name:    "Fresh", Subject: siteapi.NewOptString("S"), Doc: testhelper.SiteBlocks(t, testhelper.ParagraphBlocks("Hi")),
	}, siteapi.SiteTemplatesCreateParams{WorkspaceId: acme})
	require.NoError(t, err)
	created := r2
	stored, err := env.Unscoped.EmailTemplate.Get(ctx, testhelper.Key(created.ID))
	require.NoError(t, err)
	assert.Equal(t, "S", stored.Subject)

	_, err = c.SiteTemplatesGet(ctx, siteapi.SiteTemplatesGetParams{WorkspaceId: foreign, TemplateId: known})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = c.SiteTemplatesGet(ctx, siteapi.SiteTemplatesGetParams{WorkspaceId: acme, TemplateId: idStr(fixtures.TemplateGlobexID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	g4, err := c.SiteTemplatesGet(ctx, siteapi.SiteTemplatesGetParams{WorkspaceId: acme, TemplateId: known})
	require.NoError(t, err)
	got := g4
	assert.Equal(t, fixtures.TemplateWelcomeName, got.Name)

	rename := &siteapi.SiteUpdateTemplateInput{Name: siteapi.NewOptName("Renamed")}
	_, err = c.SiteTemplatesUpdate(ctx, rename, siteapi.SiteTemplatesUpdateParams{WorkspaceId: foreign, TemplateId: known})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = c.SiteTemplatesUpdate(ctx, rename, siteapi.SiteTemplatesUpdateParams{WorkspaceId: acme, TemplateId: missing})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = c.SiteTemplatesUpdate(ctx, rename, siteapi.SiteTemplatesUpdateParams{WorkspaceId: acme, TemplateId: idStr(fixtures.TemplateGlobexID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = c.SiteTemplatesUpdate(ctx, rename, siteapi.SiteTemplatesUpdateParams{WorkspaceId: acme, TemplateId: known})
	require.NoError(t, err)

	tpl, err := env.Unscoped.EmailTemplate.Get(ctx, fixtures.TemplateWelcomeID)
	require.NoError(t, err)
	assert.Equal(t, "Renamed", tpl.Name)
	other, err := env.Unscoped.EmailTemplate.Get(ctx, fixtures.TemplateGlobexID)
	require.NoError(t, err)
	assert.Equal(t, fixtures.TemplateGlobexName, other.Name)

	err = c.SiteTemplatesDelete(ctx, siteapi.SiteTemplatesDeleteParams{WorkspaceId: foreign, TemplateId: known})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	err = c.SiteTemplatesDelete(ctx, siteapi.SiteTemplatesDeleteParams{WorkspaceId: acme, TemplateId: missing})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	err = c.SiteTemplatesDelete(ctx, siteapi.SiteTemplatesDeleteParams{WorkspaceId: acme, TemplateId: known})
	require.NoError(t, err)
	exists, err := env.Unscoped.EmailTemplate.Query().Where(emailtemplate.ID(fixtures.TemplateWelcomeID)).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, exists)
}

func TestSiteWebhooksErrorBranches(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	acme, foreign := testhelper.EID[siteapi.EntityId](fixtures.AcmeID), testhelper.EID[siteapi.EntityId](fixtures.GlobexID)
	known := idStr(fixtures.WebhookCodebasicsID)
	missing := idStr(99999)
	events := []siteapi.WebhookEventSelectionInput{testhelper.SiteSystemWebhook(systemevent.ContactCreated)}

	_, err := c.SiteWebhooksCreate(ctx, &siteapi.CreateWebhookInput{URL: "https://x.test/h", EventTypes: events}, siteapi.SiteWebhooksCreateParams{WorkspaceId: foreign})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = c.SiteWebhooksCreate(ctx, &siteapi.CreateWebhookInput{URL: "not a url", EventTypes: events}, siteapi.SiteWebhooksCreateParams{WorkspaceId: acme})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	r3, err := c.SiteWebhooksCreate(ctx, &siteapi.CreateWebhookInput{URL: "https://x.test/h", EventTypes: events, Enabled: siteapi.NewOptBool(false)}, siteapi.SiteWebhooksCreateParams{WorkspaceId: acme})
	require.NoError(t, err)
	created := r3
	stored, err := env.Unscoped.WebhookEndpoint.Get(ctx, testhelper.Key(created.ID))
	require.NoError(t, err)
	assert.NotNil(t, stored.DisabledAt)
	assert.NotEmpty(t, stored.SecretEncrypted)

	_, err = c.SiteWebhooksGet(ctx, siteapi.SiteWebhooksGetParams{WorkspaceId: foreign, WebhookId: known})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = c.SiteWebhooksGet(ctx, siteapi.SiteWebhooksGetParams{WorkspaceId: acme, WebhookId: idStr(fixtures.WebhookGlobexID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	g4, err := c.SiteWebhooksGet(ctx, siteapi.SiteWebhooksGetParams{WorkspaceId: acme, WebhookId: known})
	require.NoError(t, err)
	got := g4
	assert.Equal(t, fixtures.WebhookCodebasicsURL, got.URL)

	off := &siteapi.SiteUpdateWebhookInput{Enabled: siteapi.NewOptBool(false)}
	_, err = c.SiteWebhooksUpdate(ctx, off, siteapi.SiteWebhooksUpdateParams{WorkspaceId: foreign, WebhookId: known})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = c.SiteWebhooksUpdate(ctx, off, siteapi.SiteWebhooksUpdateParams{WorkspaceId: acme, WebhookId: missing})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = c.SiteWebhooksUpdate(ctx, &siteapi.SiteUpdateWebhookInput{URL: siteapi.NewOptString("nope")}, siteapi.SiteWebhooksUpdateParams{WorkspaceId: acme, WebhookId: known})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	_, err = c.SiteWebhooksUpdate(ctx, &siteapi.SiteUpdateWebhookInput{
		URL: siteapi.NewOptString("https://new.test/h"), Enabled: siteapi.NewOptBool(false), EventTypes: events,
	}, siteapi.SiteWebhooksUpdateParams{WorkspaceId: acme, WebhookId: known})
	require.NoError(t, err)

	hook, err := env.Unscoped.WebhookEndpoint.Get(ctx, fixtures.WebhookCodebasicsID)
	require.NoError(t, err)
	assert.Equal(t, "https://new.test/h", hook.URL)
	assert.NotNil(t, hook.DisabledAt)
	assert.Equal(t, []string{systemevent.ContactCreated}, hook.EventTypes)

	err = c.SiteWebhooksDelete(ctx, siteapi.SiteWebhooksDeleteParams{WorkspaceId: foreign, WebhookId: known})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	err = c.SiteWebhooksDelete(ctx, siteapi.SiteWebhooksDeleteParams{WorkspaceId: acme, WebhookId: missing})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	err = c.SiteWebhooksDelete(ctx, siteapi.SiteWebhooksDeleteParams{WorkspaceId: acme, WebhookId: known})
	require.NoError(t, err)
	exists, err := env.Unscoped.WebhookEndpoint.Query().Where(webhookendpoint.ID(fixtures.WebhookCodebasicsID)).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, exists)
}
