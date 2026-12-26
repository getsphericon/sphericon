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
// whose link holds a broken Liquid tag renders to a body that cannot (ADR 0216).
func TestSiteRefusesContentThatCannotRender(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

	_, err := c.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{
		Purpose: siteapi.TemplatePurposeMarketing,
		Name:    "Broken", Doc: testhelper.SiteBlocks(t, testhelper.LinkBlocks("https://example.com/{% if %}")),
	}, siteapi.SiteTemplatesCreateParams{WorkspaceID: workspaceID})
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refused), "render body")

	_, err = c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{
		Name:      "Broken",
		Variants:  testhelper.SiteEmailVariants(siteapi.EmailBroadcastVariantInput{Doc: testhelper.Blocks[[]siteapi.EmailBlock](t, testhelper.LinkBlocks("https://example.com/{% if %}"))}),
		SegmentID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.SegmentAllContactsAcmeID)),
	}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: workspaceID})
	refusedBroadcast := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refusedBroadcast), "render body")

	_, err = c.SiteEmailBroadcastsUpdate(ctx, testhelper.SiteEmailEdit(ctx, t, c, fixtures.AcmeID, fixtures.BroadcastDraftID, func(in *siteapi.SiteUpdateEmailBroadcastInput) {
		in.Variants[0].Subject = "{% if %}"
	}), siteapi.SiteEmailBroadcastsUpdateParams{WorkspaceID: workspaceID, BroadcastID: testhelper.EID[siteapi.EntityID](fixtures.BroadcastDraftID)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	_, err = c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Broken", Trigger: testhelper.SiteTrigger(systemevent.ContactCreated),
		Steps: testhelper.SitePathEdit(siteapi.EmailStepInput{Subject: "Hi", Doc: testhelper.SiteBlocks(t, testhelper.LinkBlocks("https://example.com/{% if %}"))}),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: workspaceID})
	refusedAutomation := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refusedAutomation), "render body")
}

// Liquid typed into a text is refused on its path wherever a document is written: what differs per
// recipient is a variable (ADR 0391).
func TestSiteRefusesLiquidTypedIntoAText(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	typed := testhelper.ParagraphBlocks("Hi {{ first_name }}")
	const at, reason = "doc[0].content[0].text", "insert a variable instead"

	_, err := c.SiteTemplatesCreate(ctx, &siteapi.SiteCreateTemplateInput{
		Purpose: siteapi.TemplatePurposeMarketing, Name: "Typed", Doc: testhelper.SiteBlocks(t, typed),
	}, siteapi.SiteTemplatesCreateParams{WorkspaceID: workspaceID})
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Fields[at], reason)

	_, err = c.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{
		Name:      "Typed",
		Variants:  testhelper.SiteEmailVariants(siteapi.EmailBroadcastVariantInput{Doc: testhelper.Blocks[[]siteapi.EmailBlock](t, typed)}),
		SegmentID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.SegmentAllContactsAcmeID)),
	}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: workspaceID})
	refusedBroadcast := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refusedBroadcast), reason)

	_, err = c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Typed", Trigger: testhelper.SiteTrigger(systemevent.ContactCreated),
		Steps: testhelper.SitePathEdit(siteapi.EmailStepInput{Subject: "Hi", Doc: testhelper.SiteBlocks(t, typed)}),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceID: workspaceID})
	refusedAutomation := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refusedAutomation), reason)

	kit := brandKitInput()
	kit.Footer = testhelper.Blocks[[]siteapi.EmailBlock](t, typed)
	_, err = c.SiteBrandKitSave(ctx, kit, siteapi.SiteBrandKitSaveParams{WorkspaceID: workspaceID})
	refusedKit := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.SiteMessage(refusedKit), reason)
}
