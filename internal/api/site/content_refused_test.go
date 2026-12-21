package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Content that cannot render is refused where it is saved, with the reason (ADR 0040): a document
// whose text holds a broken Liquid tag renders to a body that cannot (ADR 0216).
func TestSiteRefusesContentThatCannotRender(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	_, err := c.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{
		Purpose: siteapi.TemplatePurposeMarketing,
		Name:    "Broken", Doc: testhelper.SiteBlocks(t, testhelper.ParagraphBlocks("{% if %}")),
	}, siteapi.SiteTemplatesCreateParams{WorkspaceID: workspaceID})
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refused), "render body")

	_, err = c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{
		Name:      "Broken",
		Content:   testhelper.SiteEmailContent(siteapi.EmailBroadcastContentInput{Doc: testhelper.Blocks[[]siteapi.EmailBlock](t, testhelper.ParagraphBlocks("{% if %}"))}),
		SegmentID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.SegmentAllContactsAcmeID)),
	}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: workspaceID})
	refusedBroadcast := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refusedBroadcast), "render body")

	_, err = c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastDraftID, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Content.Subject = "{% if %}"
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: workspaceID, BroadcastID: testhelper.EID[siteapi.EntityID](fixtures.BroadcastDraftID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	_, err = c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Broken", Trigger: testhelper.SiteTrigger(systemevent.ContactCreated),
		Steps: testhelper.SitePathEdit(siteapi.EmailStepInput{Subject: "Hi", Doc: testhelper.SiteBlocks(t, testhelper.ParagraphBlocks("{% if %}"))}),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: workspaceID})
	refusedAutomation := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refusedAutomation), "render body")
}
