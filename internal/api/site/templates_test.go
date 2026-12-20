package site_test

import (
	"net/http"
	"testing"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteTemplatesCRUD(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)

	res, err := c.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{
		Purpose: siteapi.TemplatePurposeMarketing,
		Name:    "Welcome",
		Subject: siteapi.NewOptString("Welcome {{ first_name }}"),
		Doc:     testhelper.SiteBlocks(t, testhelper.ParagraphBlocks("Hi")),
	}, siteapi.SiteTemplatesCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	assert.Equal(t, "Welcome", res.Name)

	gotRes, err := c.SiteTemplatesGet(ctx, siteapi.SiteTemplatesGetParams{WorkspaceId: workspaceID, TemplateId: res.ID})
	require.NoError(t, err)
	assert.Equal(t, res.ID, gotRes.ID)

	updRes, err := c.SiteTemplatesUpdate(ctx, &siteapi.SiteUpdateTemplateInput{
		Name: siteapi.NewOptName("Welcome v2"),
	}, siteapi.SiteTemplatesUpdateParams{WorkspaceId: workspaceID, TemplateId: res.ID})
	require.NoError(t, err)
	assert.Equal(t, "Welcome v2", updRes.Name)

	err = c.SiteTemplatesDelete(ctx, siteapi.SiteTemplatesDeleteParams{WorkspaceId: workspaceID, TemplateId: res.ID})
	require.NoError(t, err)

	_, err = c.SiteTemplatesGet(ctx, siteapi.SiteTemplatesGetParams{WorkspaceId: workspaceID, TemplateId: res.ID})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// A test-send that is held (here: a suspended Workspace) is rejected with 400.
func TestSiteBroadcastsTestSendHeldIs400(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.FrozenOwnerEmail)
	ctx := t.Context()

	_, err := c.SiteEmailBroadcastsTestSend(ctx, &siteapi.SiteTestSendEmailBroadcastInput{
		Email: "qa@test.dev",
	}, siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.FrozenID), BroadcastId: idStr(fixtures.BroadcastFrozenDraftID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// Mapping only: the blank-name rule itself is tested at the templates module.
func TestSiteTemplatesMapABlankNameTo400(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	_, err := c.SiteTemplatesUpdate(ctx, &siteapi.SiteUpdateTemplateInput{Name: siteapi.NewOptName("")},
		siteapi.SiteTemplatesUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), TemplateId: idStr(fixtures.TemplateWelcomeID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, fixtures.TemplateWelcomeName, env.Unscoped.EmailTemplate.GetX(ctx, fixtures.TemplateWelcomeID).Name)
}

func TestSiteTemplatesCreateMapsABlankNameTo400(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteTemplatesCreate(t.Context(), &siteapi.SiteCreateTemplateInput{Purpose: siteapi.TemplatePurposeMarketing, Name: ""},
		siteapi.SiteTemplatesCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// The purpose has no default: one that is neither marketing nor transactional is a 400 on the purpose
// field, and nothing is made.
func TestSiteTemplatesCreateRefusesAnUnknownPurposeOnItsField(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteTemplatesCreate(t.Context(), &siteapi.SiteCreateTemplateInput{Purpose: siteapi.TemplatePurpose("newsletter"), Name: "A newsletter"},
		siteapi.SiteTemplatesCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/purpose")
}

// A Template is made with a purpose, keeps it through an update, and the list filters by it (ADR 0255).
func TestSiteTemplatesKeepTheirPurposeAndListByIt(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)

	marketing, err := c.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{
		Name: "A campaign", Purpose: siteapi.TemplatePurposeMarketing,
	}, siteapi.SiteTemplatesCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	assert.Equal(t, siteapi.TemplatePurposeMarketing, marketing.Purpose)

	receipt, err := c.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{
		Name: "A receipt", Purpose: siteapi.TemplatePurposeTransactional,
	}, siteapi.SiteTemplatesCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	assert.Equal(t, siteapi.TemplatePurposeTransactional, receipt.Purpose)

	updated, err := c.SiteTemplatesUpdate(ctx, &siteapi.SiteUpdateTemplateInput{
		Name: siteapi.NewOptName("A receipt v2"), Purpose: jx.Raw(`"marketing"`),
	}, siteapi.SiteTemplatesUpdateParams{WorkspaceId: workspaceID, TemplateId: receipt.ID})
	require.NoError(t, err)
	assert.Equal(t, siteapi.TemplatePurposeTransactional, updated.Purpose, "the purpose cannot be changed")

	list, err := c.SiteTemplatesList(ctx, siteapi.SiteTemplatesListParams{
		WorkspaceId: workspaceID,
		Purpose:     []siteapi.TemplatePurpose{siteapi.TemplatePurposeTransactional},
		PageSize:    siteapi.NewOptInt32(100),
	})
	require.NoError(t, err)
	ids := lo.Map(list.Items, func(it siteapi.SiteEmailTemplateResource, _ int) siteapi.EntityId { return it.ID })
	assert.Contains(t, ids, receipt.ID)
	assert.NotContains(t, ids, marketing.ID)
	for _, it := range list.Items {
		assert.Equal(t, siteapi.TemplatePurposeTransactional, it.Purpose)
	}
}

// A transactional Template has no Sending source and no footer, so a footer tag in it is refused on
// the field that holds it, and a marketing Template accepts both (ADR 0255).
func TestSiteTransactionalTemplateRefusesTheFootersTagsOnTheirField(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteTemplatesCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)}

	for _, tag := range []string{"{{ unsubscribe_url }}", "{{ postal_address }}"} {
		_, err := c.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{
			Purpose: siteapi.TemplatePurposeTransactional, Name: siteapi.Name("Receipt " + tag),
			Doc: testhelper.SiteBlocks(t, testhelper.ParagraphBlocks("Thanks "+tag)),
		}, params)
		refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest, tag)
		assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/doc", tag)

		_, err = c.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{
			Purpose: siteapi.TemplatePurposeTransactional, Name: siteapi.Name("Receipt subject " + tag),
			Subject: siteapi.NewOptString("Receipt " + tag),
		}, params)
		refused = testhelper.SiteRefusal(t, err, http.StatusBadRequest, tag)
		assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/subject", tag)

		_, err = c.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{
			Purpose: siteapi.TemplatePurposeMarketing, Name: siteapi.Name("Campaign " + tag),
			Subject: siteapi.NewOptString("News " + tag),
			Doc:     testhelper.SiteBlocks(t, testhelper.ParagraphBlocks("Hi "+tag)),
		}, params)
		require.NoError(t, err, tag)
	}
}

// The same refusal holds on a save of a Template that exists.
func TestSiteTransactionalTemplateUpdateRefusesTheFootersTags(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	receipt := idStr(fixtures.TemplateWithVariablesID)

	_, err := c.SiteTemplatesUpdate(ctx, &siteapi.SiteUpdateTemplateInput{
		Doc: testhelper.SiteBlocks(t, testhelper.ParagraphBlocks("Thanks {{ postal_address }}")),
	}, siteapi.SiteTemplatesUpdateParams{WorkspaceId: workspaceID, TemplateId: receipt})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/doc")
	stored, err := c.SiteTemplatesGet(ctx, siteapi.SiteTemplatesGetParams{WorkspaceId: workspaceID, TemplateId: receipt})
	require.NoError(t, err)
	assert.NotContains(t, stored.Body, "postal_address", "nothing was written")
}
